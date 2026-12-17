package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/panyam/agni/datasheet/folder"

	skmw "github.com/panyam/servicekit/middleware"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/datasheet/candidate"
	"github.com/panyam/agni/datasheet/corpus"
	"github.com/panyam/agni/datasheet/corpusdb"
	"github.com/panyam/agni/datasheet/derive"
	"github.com/panyam/agni/datasheet/doccache"
	"github.com/panyam/agni/datasheet/dsserver"
	"github.com/panyam/agni/datasheet/dsservice"
	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
	"github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi/dsapiconnect"
	"github.com/panyam/agni/datasheet/prepare"
	"github.com/panyam/agni/datasheet/upload"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/grants"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	goal "github.com/panyam/goapplib"
	"github.com/panyam/goapplib/storage/connections"
	"github.com/panyam/goapplib/storage/mounts"
	skhttp "github.com/panyam/servicekit/http"
)

// serveCmd serves the extraction workbench's page, the raw PDFs it renders, and DatasheetService.
// DatasheetService holds the workbench's whole API, including its folder tree, so agnids can be
// hosted apart from the engine's `agni serve` (agni issue 744).
func serveCmd() *cobra.Command {
	var addr, webDir, pdf2doc, viewerURL, mountRoot, corpusDir, storeURL, uploadsURL, uploadsCache, answersStore string
	var s3Endpoint, gcsEndpoint, azblobEndpoint string
	var auth, tlsCert, tlsKey, recipesDir, patchesDir, documentsMount, importCorpus string
	var otelOn bool
	var docCacheBytes int64
	var role string
	var prepareEvery time.Duration
	var trustedProxy, grantFlags []string
	var grantsFile string
	var access tableAccess
	var specs []string
	c := &cobra.Command{
		Use:   "serve",
		Short: "Serve the datasheets workbench and its API over HTTP",
		Long: "serve hosts the extraction workbench at /datasheets/, the source PDFs it renders, and the\n" +
			"DatasheetService API on one listener. Pass --mount name=path (repeatable) for the folders\n" +
			"holding datasheets, and --web-dir for the built workbench assets.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			access.auth = auth != ""
			if access.connectionsKey != "" && (!access.auth || storeURL == "" || uploadsURL == "") {
				return fmt.Errorf("--connections-key checks each caller's own connections, so it needs --auth %s, --store and --uploads", authgate.Tokens)
			}
			var err error
			if access.grants, err = readGrants(grantFlags, grantsFile); err != nil {
				return err
			}
			if len(access.grants) > 0 && !access.checks() {
				return fmt.Errorf("--grant opens a private source to people who sign in, and agnids checks a caller only through agni serve's connections, so it needs --auth %s and --connections-key", authgate.Tokens)
			}
			st, uploadsDir, err := storeurl.Open(storeURL, uploadsURL, storeurl.WithUploadsCache(uploadsCache), storeurl.ReadOnly(),
				storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint))
			if err != nil {
				return err
			}
			defer st.Close()
			table, err := serveTable(specs, mountRoot, st, uploadsDir, access)
			if err != nil {
				return err
			}
			proxies, err := authgate.ParseProxies(trustedProxy)
			if err != nil {
				return err
			}
			if err := authgate.CheckFlags(auth, storeURL, tlsCert, tlsKey, addr, proxies); err != nil {
				return err
			}
			var tokens authgate.Keys
			if auth != "" {
				if tokens, err = st.Tokens(); err != nil {
					return err
				}
			}
			// With NO web dir named and no default one present, serve the API alone, as `agni serve`
			// does (agni 735). A deployment that only publishes a corpus for agni --datasheets has no
			// workbench to show. A named dir, or a default one that exists, must hold a built
			// workbench. A broken one is then a mistake the operator needs to hear about.
			if !cmd.Flags().Changed("web-dir") {
				if _, err := os.Stat(webDir); errors.Is(err, os.ErrNotExist) {
					fmt.Fprintf(cmd.ErrOrStderr(), "note: no web dir was named and %s is absent, so this serves the API without the workbench\n", webDir)
					webDir = ""
				}
			}
			if webDir != "" {
				if err := checkWorkbenchAssets(webDir); err != nil {
					return err
				}
			}
			datasheets, closeParts, err := openDatasheetStore(cmd.Context(), st, answersStore, auth != "", storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint))
			if err != nil {
				return err
			}
			defer closeParts()
			if err := checkRole(role, pdf2doc, datasheets); err != nil {
				return err
			}
			// A datasheet's preparing is an operation where agni keeps its own, so either server
			// answers for it (agni issue 2577).
			ops, err := openOperations(st, role != roleServe)
			if err != nil {
				return err
			}
			prep := &prepare.Preparer{Store: datasheets, Ops: ops, Extract: upload.Pdf2Doc{Cmd: strings.Fields(pdf2doc)}}
			if role != roleServe {
				lease, err := openLease(st)
				if err != nil {
					return err
				}
				ctx, cancel := context.WithCancel(cmd.Context())
				defer cancel()
				go runPreparer(ctx, prep, lease, prepareEvery, cmd.ErrOrStderr())
			}
			if role == rolePrepare {
				fmt.Fprintf(cmd.ErrOrStderr(), "reading uploaded datasheets into pages every %s, with /healthz at %s (Ctrl-C to stop)\n", prepareEvery, displayAddr(addr))
				return listen(&http.Server{Addr: addr, Handler: healthzMux(), ReadHeaderTimeout: 10 * time.Second}, tlsCert, tlsKey)
			}
			if datasheets != nil {
				datasheets.WithPrepareQueue(func(ctx context.Context, name string) (string, error) {
					op, err := prep.Queue(ctx, name)
					return op.GetName(), err
				})
			}
			// One cache of parsed doc-IRs serves every request and every path to a document, mounted or
			// pushed, so editors of one datasheet share one parse (agni issue 2617).
			caches := docCaches{docs: doccache.New(docCacheBytes), pdfs: newPDFHashes()}
			if datasheets != nil {
				datasheets.WithDocCache(caches.docs)
			}
			var store param.Fetcher
			var corpusAt *storeurl.Corpus
			var kept *corpusdb.Corpus
			var listing param.Listing
			if importCorpus != "" && (storeURL == "" || corpusDir != "") {
				return fmt.Errorf("--import-corpus loads a folder into --store's corpus, so it needs --store and no --corpus")
			}
			// --corpus names the corpus when it is given. A workbench whose --store it can only read,
			// such as agni's volume mounted read-only, keeps its corpus in a folder that way.
			if storeURL != "" && corpusDir == "" {
				// --store holds the corpus beside agni serve's tokens and accounts (agni issue 2537).
				if kept, err = corpusdb.Open(cmd.Context(), st.Sub(corpusdb.Kind)); err != nil {
					return fmt.Errorf("--store's corpus: %w", err)
				}
				// A doc-IR goes in --answers-store as a part, beside pushed datasheets' pages, and never in
				// the records store.
				if datasheets != nil {
					kept.WithParts(datasheets.Parts(), service.BlobRefsIn(storeurl.ServiceRecords{Store: st.Sub(service.BlobRefsKind)}))
				}
				if importCorpus != "" {
					if err := importOnce(cmd.Context(), kept, importCorpus, cmd.ErrOrStderr(), storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint)); err != nil {
						return fmt.Errorf("--import-corpus %q: %w", importCorpus, err)
					}
				}
				store, listing = kept, documentsListing{kept, documentsMount}
			}
			if corpusDir != "" {
				if corpusAt, err = openCorpusURL(cmd.Context(), corpusDir, false, storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint)); err != nil {
					return err
				}
				if store, err = openCorpusStore(cmd.Context(), corpusAt, cmd.ErrOrStderr()); err != nil {
					return fmt.Errorf("--corpus %q: %w", corpusDir, err)
				}
				if listing, err = corpusListing(cmd.Context(), corpusAt, documentsMount); err != nil {
					return err
				}
			}
			// With --connections-key a caller sees a private mount when their own connection reads its
			// repo, as on agni serve (agni issue 1778).
			wa := workbenchAccess{hideRoots: access.auth}
			if access.checks() {
				wa.guard = service.NewAccessGuard(table, "")
			}
			if corpusAt != nil || kept != nil {
				// PartSpecService resolves what a run asks for and the corpus has not published, from
				// the part's doc-IR (agni issue 1207).
				if store, err = derivingStore(store, derived{mounts: table, guard: wa.guard, corpus: corpusAt, kept: kept, datasheets: datasheets, docs: caches.docs, pdfs: caches.pdfs}, listing, recipesDir, patchesDir); err != nil {
					return err
				}
			}
			mux := newWorkbenchMuxFor(table, wa, webDir, strings.Fields(pdf2doc), strings.TrimSuffix(viewerURL, "/"), corpusAt, kept, store, listing, datasheets, caches)
			handleOperations(mux, ops)
			scheme := "http"
			if tlsCert != "" {
				scheme = "https"
			}
			if webDir == "" {
				fmt.Fprintf(cmd.ErrOrStderr(), "serving the datasheet API at %s://%s/ with %d mount(s) (Ctrl-C to stop)\n", scheme, displayAddr(addr), len(table.List()))
			} else {
				fmt.Fprintf(cmd.ErrOrStderr(), "serving the datasheets workbench from %s at %s://%s/datasheets/ with %d mount(s) (Ctrl-C to stop)\n", webDir, scheme, displayAddr(addr), len(table.List()))
			}
			// The span wraps the guard, so a refused sign-in is a span too.
			h, stopOTel, err := startOTel(cmd.Context(), "agnids-serve", otelOn, guard(mux, tokens, proxies), cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			defer stopOTel()
			return listen(&http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second}, tlsCert, tlsKey)
		},
	}
	c.Flags().StringVar(&addr, "addr", ":8090", "address to listen on")
	c.Flags().BoolVar(&otelOn, "otel", false, otelFlagHelp)
	c.Flags().StringVar(&role, "role", roleServe, "what this process does (agni issue 2577): serve answers the workbench and its API; prepare reads each PDF uploaded alone, such as one attached in the browser, into page parts with --pdf2doc, as an operation `agni operations list` shows, and answers only /healthz; both does the two, for one machine. A preparing role needs --pdf2doc, --store, --uploads and --answers-store, and preparers sharing a store take turns under a lease. pdf2doc is heavy, so a cluster runs it apart from the workbench")
	c.Flags().DurationVar(&prepareEvery, "prepare-every", 10*time.Second, "how often a preparing --role looks for datasheets whose PDF is stored and whose pages are missing")
	c.Flags().Int64Var(&docCacheBytes, "cache-doc-bytes", doccache.DefaultBytes, "how many bytes of parsed datasheet doc-IRs the workbench keeps in memory, so every editor of one datasheet reads one parse (agni issue 2617). The least recently read goes first. 0 parses on every request")
	c.Flags().StringArrayVar(&specs, "mount", nil, "expose a folder of datasheets as name=path (repeatable)")
	c.Flags().StringVar(&mountRoot, "mount-root", "", "expose every subdirectory of this path as a mount named after it, so folders can be bind-mounted in without a --mount flag each; an explicit --mount of the same name wins, and a missing root yields no mounts rather than an error")
	c.Flags().StringVar(&webDir, "web-dir", "datasheet/web", "directory holding the workbench's built assets (templates/DatasheetsPage.html, static/datasheets.js, static/pdf.worker.js); the default is where a repo checkout keeps them, after `make ui`")
	c.Flags().StringVar(&viewerURL, "viewer-url", "", "where the viewer (`agni serve`) is served, e.g. http://host:8080; the workbench's heading links home there, and is plain text when this is empty")
	c.Flags().StringVar(&recipesDir, "recipes", "", "a folder of derive recipes (*.textproto). With --corpus, a run that asks for a value no published spec states gets it derived from the part's doc-IR through these, when the corpus's index.yaml lists the part's datasheet in a mount. A derived value a rule cannot compare unattended waits for a person. Empty derives nothing, and such a value always waits for a person")
	c.Flags().StringVar(&documentsMount, "documents-mount", "", "the mount that holds the PDFs the corpus's index.yaml lists, at their pdf paths, so a part's datasheet is read and derived from there. Empty names each row's source_url, and nothing is derived")
	c.Flags().StringVar(&patchesDir, "patches", "", "a folder of derive patches (*.textproto) applied with --recipes")
	c.Flags().StringVar(&corpusDir, "corpus", "", "the corpus store: published PartSpecs with their corpus.index.json, served over PartSpecService for `agni serve --datasheets`, and the workbench's drafts under drafts/. A folder, or a bucket prefix such as s3://<bucket>/<prefix>, gs://<bucket>/<prefix> or azblob://<account>/<container>/<prefix>, which read servers (agnids params serve) share (agni issue 2481). It is indexed at start when the index is missing or stale. It names the corpus even with --store, for a workbench that can only read the store. Empty with --store keeps the corpus in the store, and empty with no --store serves none, so the workbench cannot save")
	c.Flags().StringVar(&importCorpus, "import-corpus", "", "a corpus folder or bucket prefix to load into --store's corpus at start, when the store holds none yet, as `agnids corpus import` does. A later start finds the store's corpus and leaves it. Needs --store and no --corpus, and suits one workbench, since two starting at once would both import (agni issue 2537)")
	c.Flags().StringVar(&s3Endpoint, "s3-endpoint", "", "the S3 API an s3:// --corpus or --uploads reads, for an S3-compatible store such as MinIO. Empty is AWS")
	c.Flags().StringVar(&gcsEndpoint, "gcs-endpoint", "", "the Cloud Storage API a gs:// --corpus or --uploads reads. Empty is Google's")
	c.Flags().StringVar(&azblobEndpoint, "azblob-endpoint", "", "the Blob service an azblob:// --corpus or --uploads reads, with {account} for the storage account. Empty is https://{account}.blob.core.windows.net")
	c.Flags().StringVar(&storeURL, "store", "", "agni serve's --store, as a URL such as file:///srv/agni/meta, sqlite:///srv/agni.db, postgres://agni@db/agni or datastore://project?namespace=agni; with --uploads, the workbench also serves the mounts agni serve made at runtime, such as a GitHub snapshot, and sees a new one within a second. It only reads them. It also holds the datasheet corpus, the published specs, drafts, listing and derived files, unless --corpus names a folder (agni issue 2537)")
	c.Flags().StringVar(&uploadsCache, "uploads-cache", "", "agni serve's --uploads-cache, the local folder in front of an s3:// or gs:// --uploads, where the views are. It only reads them (agni issue 1730)")
	c.Flags().StringVar(&answersStore, "answers-store", "", "agni serve's --answers-store, such as file:///srv/agni/answers or a bucket prefix. A pushed datasheet's pages go in its parts store, beside a design's parts, and agni serve's sweep keeps them (agni issue 2577). With --store, and --uploads for the PDFs, agnids push writes here. Empty keeps no pushed datasheets")
	c.Flags().StringVar(&uploadsURL, "uploads", "", "agni serve's --uploads, as a URL such as file:///srv/agni/files, where the runtime mounts' files are. Needs --store")
	c.Flags().StringVar(&auth, "auth", "", "ask every caller who they are: \""+authgate.Tokens+"\" accepts the tokens `agni token create` keeps in --store, the same ones agni serve accepts, and refuses a call without one (agni issue 1765). A browser signs in at /signin. Needs --store, and --tls-cert and --tls-key unless --addr is on localhost or --trusted-proxy names the proxy that ends TLS")
	c.Flags().StringVar(&access.connectionsKey, "connections-key", "", "agni serve's --connections-key, as env:NAME or file:/abs/path (agni issue 1778). With --auth, a caller sees a private mount when their own connection in --store reads its repo. agnids reads people's tokens and never refreshes or writes one, so a signed-in token that has expired reads as no until agni serve refreshes it. Without it, --auth hides every private mount. Needs --auth, --store and --uploads")
	c.Flags().StringArrayVar(&grantFlags, "grant", nil, "agni serve's --grant: let people read a private source with no GitHub connection of their own, as source=pattern,pattern, such as github://acme/board=local:* (agni issue 1895); repeatable. Give agnids the grants agni serve has, or a person sees a mount there that the workbench refuses. Needs --auth tokens and --connections-key")
	c.Flags().StringVar(&grantsFile, "grants-file", "", "agni serve's --grants-file: read --grant from a YAML file holding only access: [{source, allow: [pattern]}] (agni issue 1895). An empty list grants nothing. Not with --grant")
	c.Flags().StringVar(&access.githubAPI, "github-api", "", "the GitHub REST API a caller's access is checked through, agni serve's --github-api, such as https://github.example.com/api/v3 for a GitHub Enterprise Server (agni issue 1802). Empty is api.github.com")
	c.Flags().StringVar(&tlsCert, "tls-cert", "", "a PEM certificate file to serve HTTPS with; with --tls-key")
	c.Flags().StringVar(&tlsKey, "tls-key", "", "the PEM private key file for --tls-cert")
	c.Flags().StringSliceVar(&trustedProxy, "trusted-proxy", nil, "the proxy that ends TLS in front of agnids, as an address or a CIDR range such as 10.0.0.0/8, comma-separated or repeated, as agni serve takes it (agni issue 1810). With it, --auth serves plain HTTP on any address, and a request from one of these that says X-Forwarded-Proto: https gets Secure cookies")
	c.Flags().StringVar(&pdf2doc, "pdf2doc", "", "command that derives a datasheet's doc-IR, e.g. \"python3 datasheet/tools/pdf2doc/pdf2doc.py\"; empty disables the workbench's Extract (first pass) action")
	return c
}

// newWorkbenchMux is newWorkbenchMuxFor over a corpus folder, which also holds what the workbench
// derives, as a test holds one.
func newWorkbenchMux(ms *mountset.Table, access workbenchAccess, webDir string, pdf2doc []string, viewerURL string, corpusDir string, corpusStore param.Fetcher) *http.ServeMux {
	var c *storeurl.Corpus
	var listing param.Listing
	if corpusDir != "" {
		var err error
		if c, err = openCorpusURL(context.Background(), corpusDir, false); err != nil {
			panic(err)
		}
		if listing, err = corpusListing(context.Background(), c, ""); err != nil {
			panic(err)
		}
	}
	return newWorkbenchMuxFor(ms, access, webDir, pdf2doc, viewerURL, c, nil, corpusStore, listing, nil, docCaches{})
}

// docCaches are what the workbench keeps in memory across requests: parsed doc-IRs and PDF hashes.
// The zero value keeps nothing.
type docCaches struct {
	docs *doccache.Cache
	pdfs *pdfHashes
}

// newWorkbenchMuxFor routes everything agnids serves: the DatasheetService API, the raw PDFs the
// workbench renders, its static bundle, the page itself, and a liveness probe. It is separate from
// serveCmd so a test can drive the real routes without a listener. c is the corpus folder, which
// holds the published specs, the drafts and what the workbench derives from a PDF, and listing its
// index.yaml. kept, when set, is the corpus in --store, and holds them in place of c.
func newWorkbenchMuxFor(ms *mountset.Table, access workbenchAccess, webDir string, pdf2doc []string, viewerURL string, c *storeurl.Corpus, kept *corpusdb.Corpus, corpusStore param.Fetcher, listing param.Listing, datasheets *dsservice.DatasheetStore, caches docCaches) *http.ServeMux {
	mux := http.NewServeMux()
	// api holds the Connect services. Each answers at its root path, for agnids hosted alone and for
	// agni serve's --datasheets, and again under APIPrefix, where the page calls them. On the viewer's
	// own host an ingress sends only /datasheets/ here, and the viewer answers WorkspaceService at the
	// root itself (agni issue 2528).
	api := http.NewServeMux()
	// Drafts live in the published corpus's store, so a server with no --corpus has none, and the
	// draft rpcs say to start it with one.
	var drafts dsservice.DraftStore
	switch {
	case kept != nil:
		drafts = kept
	case c != nil:
		drafts = newDraftStore(c)
	}
	// A datasheet's doc-IR and annotations live in the corpus, keyed by the PDF's hash, so the mounts
	// are only read (agni issue 1734), and a bucket corpus keeps them across a restart (agni issue
	// 2516).
	guard := access.guard
	d := derived{mounts: ms, guard: guard, corpus: c, kept: kept, datasheets: datasheets, docs: caches.docs, pdfs: caches.pdfs}
	svc := dsservice.NewDatasheetService(&osDocLoader{derived: d}, drafts,
		&osDocExtractor{derived: d, cmd: pdf2doc}, &osAnnotationStore{derived: d})
	// A corpus that derives also proposes, from the same recipes, and retrieval points a person at the
	// passages that mention the symbol (agni issue 261).
	var sources []candidate.Source
	if src, ok := corpusStore.(candidate.Source); ok {
		sources = append(sources, src)
	}
	svc.WithCandidates(append(sources, candidate.RetrievalSource{})...)
	// The same corpus runs its recipes for the workbench's gap list (agni issue 1212).
	if dv, ok := corpusStore.(dsservice.Deriver); ok {
		svc.WithDeriver(dv)
	}
	path, handler := dsapiconnect.NewDatasheetServiceHandler(svc, dsserver.CodedErrors())
	api.Handle(path, handler)
	// The workbench lists its folders through the engine's own WorkspaceService, over these mounts.
	workspace := service.NewWorkspaceService(mountset.NewWorkspace(ms)).WithGuard(guard)
	if access.hideRoots {
		// A caller on another machine has no business with the server's folder layout, as on agni
		// serve (agni issue 1627).
		workspace.WithHiddenRoots()
	}
	wpath, whandler := webapiconnect.NewWorkspaceServiceHandler(workspace, server.CodedErrors())
	api.Handle(wpath, whandler)
	// The published corpus's read side, for `agni serve --datasheets`. Registered with no corpus too,
	// so a caller is told to start agnids with --corpus rather than getting a 404.
	ppath, phandler := paramconnect.NewPartSpecServiceHandler(dsservice.NewPartSpecService(corpusStore), dsserver.CodedErrors())
	api.Handle(ppath, phandler)
	// Which document covers a part, from the corpus's index.yaml, as agnids params serve answers it
	// (agni issue 2516).
	if listing != nil {
		api.Handle(paramconnect.NewDatasheetListingServiceHandler(service.NewDatasheetListingService(listing), server.CodedErrors()))
	}
	// Pushed datasheets, kept as a design is kept (agni issue 2577). Registered with no store too, so a
	// caller is told what to start agnids with.
	api.Handle(dsapiconnect.NewDatasheetStoreServiceHandler(datasheets, dsserver.CodedErrors()))
	// The workbench's page, which a pushed datasheet's URL answers too (agni issue 2578). An empty
	// webDir serves the API alone, with no page.
	var page http.Handler
	if webDir != "" {
		app := goal.NewApp(&dsApp{viewerURL: viewerURL}, goal.SetupTemplates(filepath.Join(webDir, "templates")))
		page = goal.Register[*DatasheetsPage](app, http.NewServeMux(), "/datasheets/")
	}
	if datasheets != nil {
		handlePushed(mux, datasheets, page)
	}
	mux.Handle("/", api)
	mux.Handle(APIPrefix+"/", http.StripPrefix(APIPrefix, api))
	// The workbench renders the source PDF with pdf.js, so its raw bytes are served from the mounts.
	// The prefix is more specific than the page's, so ServeMux routes it here.
	mux.Handle("/datasheets/raw/", http.StripPrefix("/datasheets/raw/", rawDatasheetHandler(ms, guard)))
	// A workbench link from when datasheets lived under /datasheets/files/ redirects to the same path
	// under /datasheets/mounts/, query and all (agni issue 1734).
	mux.HandleFunc("/datasheets/files/", func(w http.ResponseWriter, r *http.Request) {
		target := "/datasheets/mounts/" + strings.TrimPrefix(r.URL.Path, "/datasheets/files/")
		if r.URL.RawQuery != "" {
			target += "?" + r.URL.RawQuery
		}
		http.Redirect(w, r, target, http.StatusMovedPermanently) // #nosec G710 -- target always starts /datasheets/mounts/, so the redirect stays on this site
	})
	// An empty webDir serves the API alone, with no page, no bundle, and no redirect to a missing
	// page.
	if webDir != "" {
		static := http.FileServer(http.Dir(filepath.Join(webDir, "static")))
		mux.Handle("/static/", http.StripPrefix("/static/", static))
		mux.Handle(StaticPrefix+"/", http.StripPrefix(StaticPrefix+"/", static))
		mux.Handle("/datasheets/", page)
		mux.Handle("GET /{$}", http.RedirectHandler("/datasheets/", http.StatusFound))
	}
	handleHealthz(mux)
	return mux
}

// handleHealthz answers the liveness probe at /healthz, and under /datasheets/ too, where an ingress
// on the viewer's host reaches it (agni issue 2528).
func handleHealthz(mux *http.ServeMux) {
	healthz := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "ok")
	}
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /datasheets/healthz", healthz)
}

// healthzMux answers the probe alone, for --role prepare.
func healthzMux() *http.ServeMux {
	mux := http.NewServeMux()
	handleHealthz(mux)
	return mux
}

// openCorpus opens the published corpus at dir for PartSpecService. It refreshes the index first,
// and writes it when it is missing or no longer matches the files. The index is derived and can
// always be rebuilt. So a fresh corpus, such as a new volume or a new directory, needs no separate
// step, and start picks up a hand edit made while the server was down. A corpus that does not
// validate fails here, by name. While the server runs, a file edited behind the index is refused
// rather than re-indexed. Those errors are classified as dsservice.ErrCorpusNotReady, so a caller is
// told what to run rather than given a bad request.
func openCorpus(dir string, notes io.Writer) (param.Fetcher, error) {
	if fi, err := os.Stat(dir); err != nil || !fi.IsDir() {
		return nil, fmt.Errorf("not a directory")
	}
	c, err := openCorpusURL(context.Background(), dir, true)
	if err != nil {
		return nil, err
	}
	return openCorpusStore(context.Background(), c, notes)
}

// openCorpusStore is openCorpus over a corpus a folder or a bucket prefix holds (agni issue 2481).
func openCorpusStore(ctx context.Context, c *storeurl.Corpus, notes io.Writer) (param.Fetcher, error) {
	fsys, err := c.FS(ctx)
	if err != nil {
		return nil, err
	}
	version, err := versionOrNone(ctx, c, corpus.IndexFile)
	if err != nil {
		return nil, err
	}
	prev, err := readIndex(fsys)
	if err != nil {
		return nil, err
	}
	next, changed, err := corpus.Refresh(fsys, prev)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := writeIndex(ctx, c, next, version); err != nil {
			return nil, err
		}
		fmt.Fprintf(notes, "note: indexed the corpus at start: %d specs, generation %d\n", len(next.Entries), next.Generation)
	}
	r, err := corpus.NewReader(fsys)
	if err != nil {
		return nil, err
	}
	return corpusStore{r}, nil
}

// derivingStore wraps the published corpus so it resolves from each part's doc-IR, reading the
// recipes and patches once at start so a broken one fails the start by file.
func derivingStore(published param.Fetcher, d derived, listing param.Listing, recipesDir, patchesDir string) (*dsservice.DerivingStore, error) {
	var recipes []*derivepb.Recipe
	var patches []*derivepb.Patch
	var err error
	if recipesDir != "" {
		if recipes, err = derive.LoadRecipes(os.DirFS(recipesDir)); err != nil {
			return nil, fmt.Errorf("--recipes %q: %w", recipesDir, err)
		}
	}
	if patchesDir != "" {
		if patches, err = derive.LoadPatches(os.DirFS(patchesDir)); err != nil {
			return nil, fmt.Errorf("--patches %q: %w", patchesDir, err)
		}
	}
	return dsservice.NewDerivingStore(published, &osDocLoader{derived: d}, listing, recipes, patches), nil
}

// corpusListing is the listing in c's index.yaml, whose PDFs are under mount, or nowhere when mount
// is empty.
func corpusListing(ctx context.Context, c *storeurl.Corpus, mount string) (param.Listing, error) {
	fsys, err := c.FS(ctx)
	if err != nil {
		return nil, fmt.Errorf("--corpus %q: %w", c, err)
	}
	return folder.NewIndexListing(fsys, mount), nil
}

// documentsListing is a Listing whose rows name their document as folder.IndexListing names it: the
// PDF in mount, or the row's source_url when mount is empty.
type documentsListing struct {
	param.Listing
	mount string
}

func (l documentsListing) Datasheets(ctx context.Context) ([]*parampb.Datasheet, error) {
	rows, err := l.Listing.Datasheets(ctx)
	for _, d := range rows {
		d.Document = folder.DocumentOf(d, l.mount)
	}
	return rows, err
}

// corpusStore classifies a corpus.Reader's errors for the service.
type corpusStore struct{ r *corpus.Reader }

func (c corpusStore) BatchGet(ctx context.Context, mpns []string) ([]*parampb.PartSpec, uint64, error) {
	specs, gen, err := c.r.BatchGet(ctx, mpns)
	return specs, gen, classifyCorpusErr(err)
}

func (c corpusStore) List(ctx context.Context) ([]*parampb.PartSpec, uint64, error) {
	specs, gen, err := c.r.List(ctx)
	return specs, gen, classifyCorpusErr(err)
}

func (c corpusStore) Generation(ctx context.Context) (uint64, error) {
	gen, err := c.r.Generation(ctx)
	return gen, classifyCorpusErr(err)
}

func classifyCorpusErr(err error) error {
	if errors.Is(err, corpus.ErrStale) || errors.Is(err, corpus.ErrNoIndex) {
		return fmt.Errorf("%w: %w", dsservice.ErrCorpusNotReady, err)
	}
	return err
}

// serveMounts composes the mount table from --mount and --mount-root. The root is the image's
// zero-flag path, as on `agni serve`. Every subdirectory becomes a mount named after itself, so
// `-v ~/datasheets/ti:/datasheets/ti` needs no flag. An explicit --mount of the same name wins.
func serveMounts(specs []string, root string) ([]mounts.Mount, error) {
	explicit, err := mountset.Parse(specs)
	if err != nil {
		return nil, err
	}
	var discovered []mounts.Mount
	if root != "" {
		if discovered, err = mountset.Discover(root); err != nil {
			return nil, err
		}
	}
	return mountset.Merge(discovered, explicit), nil
}

// serveTable is the workbench's live mount table: the folders from --mount and --mount-root, and,
// with agni serve's --store and --uploads, the mounts agni serve made at runtime, read from their
// records (agni issue 1735). agnids only reads the records, and sees a new one within a second.
//
// Under --auth with no --connections-key it serves no mount that reads a private repo through a
// connection, since it can't tell who may read one (agni issue 1728). With --connections-key it
// opens agni serve's connections and people's sealed tokens for reading, and the caller's own
// connection decides (agni issue 1778).
func serveTable(specs []string, root string, st *storeurl.Store, uploadsDir string, access tableAccess) (*mountset.Table, error) {
	ms, err := serveMounts(specs, root)
	if err != nil {
		return nil, err
	}
	cfg := mountset.Config{Fixed: ms, ReadOnly: true, HidePrivate: access.auth && !access.checks(), GitHubAPI: access.githubAPI, Grants: access.grants}
	if st != nil && uploadsDir != "" {
		cfg.Uploads = uploadsDir
		// A sqlite store keeps the mounts, connections and tokens in its database (agni issue 1733).
		stores, err := st.TableStores()
		if err != nil {
			return nil, err
		}
		if stores != nil && !access.checks() {
			stores.Connections, stores.UserTokens = nil, nil
		}
		cfg.Stores = stores
		if st.Dir != "" {
			cfg.Records = filepath.Join(st.Dir, mountset.RecordsDir)
			if access.checks() {
				cfg.Connections, cfg.UserTokens = filepath.Join(st.Dir, mountset.ConnectionsDir), filepath.Join(st.Dir, mountset.UserTokensDir)
			}
		}
		if access.checks() {
			cfg.ConnectionsKey = access.connectionsKey
		}
	}
	return mountset.Open(cfg)
}

// workbenchAccess is what newWorkbenchMux checks for each caller. guard refuses a private mount the
// caller's own connections can't read, and is nil when the server doesn't check (agni issue 1778).
// hideRoots leaves each mount's folder out of ListMounts, for a server under --auth.
type workbenchAccess struct {
	guard     *service.AccessGuard
	hideRoots bool
}

// tableAccess is how serveTable decides who sees a private mount: auth is --auth, connectionsKey
// is --connections-key, githubAPI is the hidden --github-api, and grants are --grant or
// --grants-file (agni issue 1895).
type tableAccess struct {
	auth                      bool
	connectionsKey, githubAPI string
	grants                    []connections.SourceGrant
}

// readGrants reads --grant and --grants-file, and refuses both at once.
func readGrants(flags []string, file string) ([]connections.SourceGrant, error) {
	if file == "" {
		return grants.ParseAll(flags)
	}
	if len(flags) > 0 {
		return nil, errors.New("--grants-file and --grant both set grants; keep one")
	}
	// agnids never writes into a mount, so it keeps the read grants alone.
	reads, _, err := grants.ReadFile(file)
	return reads, err
}

// checks reports whether the server checks each caller's own connections, rather than hiding every
// private mount from everyone.
func (a tableAccess) checks() bool { return a.auth && a.connectionsKey != "" }

// displayAddr turns a listen address into one a browser can open, since ":8090" listens on every
// interface and is not a host.
func displayAddr(addr string) string {
	if strings.HasPrefix(addr, ":") {
		return "localhost" + addr
	}
	return addr
}

// checkWorkbenchAssets verifies --web-dir holds the workbench before the listener opens: its page,
// its bundle, and the standalone pdf.js worker the page loads. A missing one fails at startup with
// the file named, rather than as a broken page on the first request.
func checkWorkbenchAssets(dir string) error {
	for _, f := range []string{"templates/DatasheetsPage.html", "static/datasheets.js", "static/pdf.worker.js"} {
		if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(f))); err != nil {
			return fmt.Errorf("%q has no %s, so the datasheets workbench cannot be served: build it with `cd %s && pnpm build`, or point --web-dir at a built one", dir, f, dir)
		}
	}
	return nil
}

// dsApp is the goapplib application context for the workbench page. It holds the viewer's location
// for the heading's link home, since the workbench is hosted apart from the viewer.
type dsApp struct {
	viewerURL string
}

// APIPrefix is where the workbench page calls agnids' Connect services, and StaticPrefix is where it
// loads its bundle. Both sit under /datasheets/, so one ingress path reaches every route the page
// uses (agni issue 2528).
const (
	APIPrefix    = "/datasheets/api"
	StaticPrefix = "/datasheets/static"
)

// DatasheetsPage is the server-rendered shell of the extraction workbench (WS13-006). Its template
// (DatasheetsPage.html) renders a datasheet-tree sidebar and the region viewer hole, and its own
// bundle (static/datasheets.js) loads pdf.js. goapplib maps this type to DatasheetsPage.html by name.
type DatasheetsPage struct {
	Title string
	// ViewerURL is the viewer's base URL (--viewer-url). The heading links home there, and is plain
	// text without it, since "/" on agnids is the workbench itself.
	ViewerURL string
}

// Load populates the workbench page before render. The shell is static, since a datasheet's doc-IR
// and source PDF arrive over the Connect API and the raw endpoint.
func (p *DatasheetsPage) Load(r *http.Request, w http.ResponseWriter, app *goal.App[*dsApp]) (error, bool) {
	p.Title = "Agni datasheets"
	p.ViewerURL = app.Context.viewerURL
	return nil, false
}

// guard puts the token check in front of h, checking tokens against tokens (agni issue 1765). Nil
// tokens, for a server without --auth, checks nothing. proxies are the proxies that end TLS in front
// of agnids (agni issue 1810).
func guard(h http.Handler, tokens authgate.Keys, proxies skmw.TrustedProxies) http.Handler {
	if tokens == nil {
		return h
	}
	gated := authgate.New(tokens, proxies).Wrap(h)
	// The gate opens /healthz alone. An ingress on the viewer's host reaches agnids only under
	// /datasheets/, so the probe there passes around it too (agni issue 2528).
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet && r.URL.Path == "/datasheets/healthz" {
			h.ServeHTTP(w, r)
			return
		}
		gated.ServeHTTP(w, r)
	})
}

// listen serves srv until a signal, over TLS when certFile names a certificate.
func listen(srv *http.Server, certFile, keyFile string) error {
	if certFile == "" {
		return skhttp.ListenAndServeGraceful(srv)
	}
	return skhttp.ListenAndServeGraceful(srv, skhttp.WithTLS(certFile, keyFile))
}
