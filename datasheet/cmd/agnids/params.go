package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/panyam/agni/datasheet/corpusdb"
	"github.com/panyam/agni/datasheet/folder"

	skhttp "github.com/panyam/servicekit/http"
	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// paramsCmd groups the datasheet service's read side and its corpus tooling. agni reads datasheet
// facts only as a client of this service, so serving a corpus belongs here and not in agni.
func paramsCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "params",
		Short: "Serve a corpus read-only, and prepare what the workbench writes into one",
	}
	c.AddCommand(paramsServeCmd(), paramsListingCmd())
	return c
}

// paramsServeCmd serves a corpus of PartSpecs as PartSpecService (agni issues 2474, 2481). It is the
// read side of the datasheet service: `agni --datasheets` reads it, and the workbench writes
// the corpus it reads. It holds no state, so a chart runs as many as its serve pods need.
func paramsServeCmd() *cobra.Command {
	var addr, storeURL, s3Endpoint, gcsEndpoint, azblobEndpoint string
	var exitWithStdin, otelOn bool
	c := &cobra.Command{
		Use:   "serve [<corpus>]",
		Short: "Serve a corpus of PartSpec textprotos as a PartSpecService, for agni --datasheets",
		Long: `Serve every PartSpec in a corpus over the contract's PartSpecService, which agni serve
--datasheets reads, and the corpus's index.yaml over DatasheetListingService.

A part with no published spec that index.yaml lists by ordering code resolves NEEDS_PERSON, naming the
row's source_url, so a run says which datasheet to read. These servers derive nothing.

The corpus is a folder, a path or file:///path, or a bucket prefix, s3://<bucket>/<prefix>,
gs://<bucket>/<prefix> or azblob://<account>/<container>/<prefix>, which agnids serve --corpus
writes. A bucket signs in with the server's own credentials, as agni serve's --uploads does.

A corpus with a corpus.index.json answers at the index's generation, and reloads its specs when that
generation moves, so a spec the workbench publishes reaches the next fetch. One without an index
answers at generation 1. The corpus loads all or nothing, so a spec that does not
parse stops the server at start.

With --store in place of a corpus folder, it serves the corpus agnids serve keeps in agni serve's
--store, and answers at the store's generation (agni issue 2537).

It has no sign-in, so it listens on localhost unless --addr says otherwise.

  agnids params serve examples/properties-project/params
  agnids params serve s3://datasheets/corpus --addr :8090
  agnids params serve --store postgres://agni@db/agni --addr :8090
  agni serve --datasheets http://127.0.0.1:8090`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var mux http.Handler
			var dir string
			switch {
			case len(args) == 1 && storeURL != "":
				return fmt.Errorf("name a corpus folder or --store, not both")
			case storeURL != "":
				h, closeStore, err := storePartSpecHandler(cmd.Context(), storeURL)
				if err != nil {
					return err
				}
				defer closeStore()
				mux, dir = h, "--store"
			case len(args) == 1:
				var err error
				if mux, dir, err = partSpecHandler(cmd.Context(), args[0], storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint)); err != nil {
					return err
				}
			default:
				return fmt.Errorf("name a corpus folder, or --store for the corpus agnids serve keeps there")
			}
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "serving the PartSpecs in %s at http://%s/ for agni --datasheets (Ctrl-C to stop)\n", dir, ln.Addr())
			ctx := cmd.Context()
			if ctx == nil {
				ctx = context.Background()
			}
			if exitWithStdin {
				// agni starts this as a child and holds its stdin open, so the child stops when agni
				// does, even when agni is killed (agni issue 2523).
				var cancel context.CancelFunc
				ctx, cancel = context.WithCancel(ctx)
				defer cancel()
				go func() {
					_, _ = io.Copy(io.Discard, cmd.InOrStdin())
					cancel()
				}()
			}
			h, stopOTel, err := startOTel(ctx, "agnids-params", otelOn, mux, cmd.ErrOrStderr())
			if err != nil {
				return err
			}
			defer stopOTel()
			srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
			return skhttp.ListenAndServeGraceful(srv, skhttp.WithListener(ln), skhttp.WithContext(ctx))
		},
	}
	c.Flags().StringVar(&addr, "addr", "127.0.0.1:8090", "address to listen on")
	c.Flags().BoolVar(&otelOn, "otel", false, otelFlagHelp)
	c.Flags().StringVar(&storeURL, "store", "", "agni serve's --store, such as postgres://agni@db/agni, whose corpus to serve in place of a folder")
	c.Flags().BoolVar(&exitWithStdin, "exit-with-stdin", false, "stop when stdin closes, as agni starts a local datasheet service")
	_ = c.Flags().MarkHidden("exit-with-stdin")
	c.Flags().StringVar(&s3Endpoint, "s3-endpoint", "", "the S3 API an s3:// corpus reads, for an S3-compatible store such as MinIO. Empty is AWS")
	c.Flags().StringVar(&gcsEndpoint, "gcs-endpoint", "", "the Cloud Storage API a gs:// corpus reads. Empty is Google's")
	c.Flags().StringVar(&azblobEndpoint, "azblob-endpoint", "", "the Blob service an azblob:// corpus reads, with {account} for the storage account. Empty is https://{account}.blob.core.windows.net")
	return c
}

// partSpecHandler serves the PartSpecs in the corpus source names, a folder or a bucket prefix, as
// PartSpecService, and returns where it read them. The corpus loads before anything listens.
func partSpecHandler(ctx context.Context, source string, opts ...storeurl.Option) (http.Handler, string, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// A bare path, or a file:// URL with a relative path, is a folder on this machine, as the command
	// has always taken it.
	if dir, isFile := strings.CutPrefix(source, "file://"); isFile || !strings.Contains(source, "://") {
		if !isFile {
			dir = source
		}
		abs, err := filepath.Abs(fileurl.Path(dir))
		if err != nil {
			return nil, "", err
		}
		source = fileurl.FromPath(abs)
	}
	corpus, err := storeurl.OpenCorpus(ctx, "corpus", source, opts...)
	if err != nil {
		return nil, "", err
	}
	fsys, err := corpus.FS(ctx)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", source, err)
	}
	dir := corpus.Dir()
	if dir == "" {
		dir = corpus.String()
	}
	store, err := folder.NewDirFetcher(fsys)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", dir, err)
	}
	// The corpus's index.yaml names each part's datasheet, so a part with no spec resolves NEEDS_PERSON
	// with the sheet to open rather than UNRESOLVED (agni issue 2516). The read pods mount no PDFs, so
	// a row's document is where it was downloaded from.
	return partSpecMux(store, folder.NewIndexListing(fsys, "")), dir, nil
}

// storePartSpecHandler serves the corpus agnids serve keeps in the store at storeURL (agni issue
// 2537). close releases the store.
func storePartSpecHandler(ctx context.Context, storeURL string) (http.Handler, func() error, error) {
	st, _, err := storeurl.Open(storeURL, "", storeurl.ReadOnly())
	if err != nil {
		return nil, nil, err
	}
	kept, err := corpusdb.Open(ctx, st.Sub(corpusdb.Kind))
	if err != nil {
		_ = st.Close()
		return nil, nil, fmt.Errorf("--store's corpus: %w", err)
	}
	return partSpecMux(kept, documentsListing{kept, ""}), st.Close, nil
}

// partSpecMux serves store and listing over PartSpecService and DatasheetListingService, with a
// probe that fails when the corpus stops answering.
func partSpecMux(store param.Fetcher, listing param.Listing) http.Handler {
	mux := http.NewServeMux()
	mux.Handle(paramconnect.NewPartSpecServiceHandler(service.NewPartSpecService(param.Listed{Fetcher: store, Listing: listing}), server.CodedErrors()))
	mux.Handle(paramconnect.NewDatasheetListingServiceHandler(service.NewDatasheetListingService(listing), server.CodedErrors()))
	// A chart's probes ask here, and a corpus that stopped answering fails them.
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if _, err := store.Generation(r.Context()); err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		fmt.Fprintln(w, "ok")
	})
	return mux
}

// paramsListingCmd prints the rows of a corpus listing file as the contract's Datasheet messages
// (agni issue 2516). A listing reaches a corpus through the workbench's PutListing, which takes rows,
// so a script that holds the corpus tooling's index.yaml turns it into rows with this.
func paramsListingCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "listing <index.yaml>",
		Short: "Print a corpus listing file's rows as JSON, the rows the workbench's PutListing takes",
		Long: `Read a corpus listing in the corpus tooling's index.yaml shape, one row per document, and
print its rows as JSON, {"datasheets": [...]}, the rows agnids's PutListing takes. A row with no pdf,
or two rows with one pdf, is an error, as PutListing refuses them.

  agnids params listing team/corpus/index.yaml`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			rows, err := folder.ParseIndex(data)
			if err != nil {
				return fmt.Errorf("%s: %w", args[0], err)
			}
			if err := folder.CheckListing(rows); err != nil {
				return fmt.Errorf("%s: %w", args[0], err)
			}
			out, err := protojson.MarshalOptions{Multiline: true, Indent: "  "}.Marshal(&parampb.ListDatasheetsResponse{Datasheets: rows})
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), string(out))
			return err
		},
	}
}
