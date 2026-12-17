package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	skmw "github.com/panyam/servicekit/middleware"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/internal/archivefs"
	"github.com/panyam/agni/internal/authgate"
	"github.com/panyam/agni/internal/grants"
	"github.com/panyam/agni/internal/mcpauth"
	"github.com/panyam/agni/internal/otelexport"
	"github.com/panyam/agni/internal/wasmengine"
	"github.com/panyam/goapplib/compress"
	"github.com/panyam/goapplib/immutable"
	"github.com/panyam/goapplib/storage/connections"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/goapplib/telemetry"
	"golang.org/x/oauth2"

	"connectrpc.com/connect"
	skhttp "github.com/panyam/servicekit/http"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/attribute"

	"github.com/panyam/agni"
	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/check/naming"
	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/fshost"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/agni/internal/mcpserver"
	"github.com/panyam/agni/internal/native"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/internal/version"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/readers/formats"
	"github.com/panyam/agni/service"
	"github.com/panyam/agni/stdlib/profiles"
	"github.com/panyam/agni/stdlib/relations"
	"github.com/panyam/agni/stdlib/rules/builtin"
	datalogrules "github.com/panyam/agni/stdlib/rules/datalog"
	"github.com/panyam/agni/stdlib/rules/intent"
)

// serveCmd hosts the web viewer over HTTP for local development. One listener serves the
// server-rendered pages (goapplib/templar) at `/`, the esbuild bundle under `/static/`, and the
// WS9 web API as Connect handlers under their proto service paths. The browser tooling is still
// npm, and only the serving runs in the Go binary.
//
// Routing is server-owned (CONSTRAINTS C11) and the API is proto-defined over Connect (C2), so
// one contract drives the Go server and the TS client.
// defaultQueryBudgetWarn is ten times the costliest query agni ships as an example, measured on the
// largest public sample board (1,123 parts): about one million work units for a three-relation
// connector join. Nothing shipped comes near it, and a runaway query passes it early.
const defaultQueryBudgetWarn = 10_000_000

// paramsMaxAge is how long a datasheet service's generation is trusted before it is asked again, so
// a spec published there reaches a request within this long and the service is not asked on every
// request.
const paramsMaxAge = 5 * time.Second

func serveCmd() *cobra.Command {
	var addr string
	var mountRoot string
	var nativeTools []string
	var datasheetsURL string
	var theme string
	var sheets []string
	var profilePath, conventions string
	var githubAPI, githubRaw string
	var storeURL, uploadsURL, answersURL string
	var webDir string
	var queryBudget, queryBudgetWarn int64
	var slowRequest time.Duration
	var pprofAddr string
	var diagPath, diagKeyFile string
	var otelFlag bool
	var telemetryAddr string
	var diagEvery time.Duration
	warmSeedsFlag := true
	var partsFlag bool
	var role string
	var ingestURL string
	var readyWait time.Duration
	// apiOnlyFlag and answersVersionFlag are hidden, for agni trial --profile --roles, which runs
	// agni serve as separate processes with no viewer and a build that may name no version (agni
	// issue 2265).
	var apiOnlyFlag bool
	var answersVersionFlag string
	var compressWorkers, partCopyLevel int
	var prepareWait time.Duration
	var engine string
	var wasmMaxBytes int64
	var embedOrigins []string
	var designCache, coldOpens int
	var boardShare, sheetsShare float64
	var designCacheBytesFlag int64
	var designFilesMaxBytes int64
	var brandName, brandLogo, brandNote string
	var uploadMaxBytes int64
	var importMaxFiles int
	var importMaxBytes int64
	var mcp bool
	var mcpAuth string
	var trustedNetworks []string
	var viewerRooms bool
	var boardLayers string
	var auth, tlsCert, tlsKey, connectionsKey string
	var webhookSecretRef, graphStateRef, uploadsCache, partsCache string
	var uploadsCacheMax int64
	var s3Endpoint, gcsEndpoint, graphAPI, azblobEndpoint, azureClientID string
	var azureEventRef string
	var mountMaxBytes int64
	var mountMaxFiles int
	var githubClientID, githubSecretRef, publicURL string
	var githubAllow, trustedProxy []string
	var oidcIssuer, oidcClientID, oidcSecretRef, oidcLabel string
	var oidcAllow []string
	var oidcAllowUnverified bool
	var localAccounts bool
	var grantFlags []string
	var grantWriteFlags []string
	var grantsFile string
	var pollEvery time.Duration
	var ingestMounts []string
	var defaultLibraries []string
	var bootstrapPath, configPath string
	var checkOnly, checkStrict bool
	c := &cobra.Command{
		Use:   "serve",
		Short: "Serve the web viewer (static assets + Connect API) over HTTP for local development",
		Long: "serve hosts the server-rendered viewer shell, the esbuild bundle under /static/,\n" +
			"and the Connect web API on one listener. Build the bundle first (pnpm build in web/).\n" +
			"Pass --mount name=path (repeatable) to expose design folders to the file browser.\n" +
			"The viewer's own assets come from --web-dir, defaulting to ./web. With no web dir named\n" +
			"anywhere and no ./web, it serves the API alone, which is what an installed binary has.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			plan, skipped, err := applyServeConfig(cmd, configPath)
			if err != nil {
				return err
			}
			if err := useAzureClientID(azureClientID); err != nil {
				return err
			}
			if bootstrapPath != "" {
				// A plan here with --bootstrap set holds only the azure: section's mounts, since a
				// typed --bootstrap wins over one written inline.
				file, err := readBootstrap(bootstrapPath)
				if err != nil {
					return err
				}
				if plan != nil {
					if file, err = withMounts(file, plan.Mounts); err != nil {
						return fmt.Errorf("--bootstrap %s: %w", bootstrapPath, err)
					}
				}
				plan = file
			}
			if checkOnly {
				var mounts []service.BootstrapMount
				if plan != nil {
					mounts = plan.Mounts
				}
				return serveCheck{
					store: storeURL, uploads: uploadsURL, answers: answersURL, mounts: mounts, issuer: oidcIssuer,
					warnings: configWarnings(cmd, skipped), strict: checkStrict,
					opts: []storeurl.Option{storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint), storeurl.WithUploadsCache(uploadsCache), storeurl.WithUploadsCacheMax(uploadsCacheMax)},
				}.run(cmd.Context(), cmd.OutOrStdout())
			}
			if err := checkEmbedOrigins(embedOrigins); err != nil {
				return err
			}
			mcpMode := ""
			if mcp {
				mcpMode = mcpHTTP
			}
			if boardLayers != "side" && boardLayers != "all" {
				return fmt.Errorf("--board-layers takes side or all, not %q", boardLayers)
			}
			if viewerRooms && !mcp {
				return fmt.Errorf("--viewer-rooms needs --mcp, since agents reach the viewer's tabs through /mcp")
			}
			store, uploadsDir, err := storeurl.Open(storeURL, uploadsURL, storeurl.WithUploadsCache(uploadsCache), storeurl.WithUploadsCacheMax(uploadsCacheMax), storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint))
			if err != nil {
				return err
			}
			defer store.Close()
			answers, err := storeurl.OpenAnswers(cmd.Context(), answersURL, storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint))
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
			var mcpNets []netip.Prefix
			if mcp {
				if mcpAuth, mcpNets, err = checkMCPAuth(mcpAuth, auth, addr, trustedNetworks); err != nil {
					return err
				}
			} else if mcpAuth != "" || len(trustedNetworks) > 0 {
				return fmt.Errorf("--mcp-auth and --trusted-network decide who may call /mcp, so they need --mcp")
			}
			if connectionsKey != "" && (store == nil || uploadsDir == "") {
				return fmt.Errorf("--connections-key seals people's tokens in --store, so it needs --store and --uploads")
			}
			if (webhookSecretRef != "" || graphStateRef != "" || pollEvery != 0) && (store == nil || uploadsDir == "") {
				return fmt.Errorf("--github-webhook-secret and --poll move linked designs, so they need --store and --uploads")
			}
			if plan != nil || bootstrapPath != "" {
				if store == nil || uploadsDir == "" {
					return fmt.Errorf("--bootstrap makes designs, packs and mounts in the store, so it needs --store and --uploads")
				}
			}
			for name, f := range map[string]float64{"--cache-design-board-share": boardShare, "--cache-design-sheets-share": sheetsShare} {
				if f <= 0 || f > 1 {
					return fmt.Errorf("%s %g: want a part of --cache-design-bytes, above 0 and at most 1", name, f)
				}
			}
			if pollEvery < 0 {
				return fmt.Errorf("--poll %s: want a positive duration, such as 5m", pollEvery)
			}
			if partCopyLevel < 0 || partCopyLevel > 11 {
				return fmt.Errorf("--part-copy-level %d: want a brotli quality from 0 to 11", partCopyLevel)
			}
			if err := checkRole(role, store != nil, answersURL != "", partsFlag, len(ingestMounts) > 0 || pollEvery > 0 || bootstrapPath != "" || webhookSecretRef != "" || graphStateRef != "" || azureEventRef != ""); err != nil {
				return err
			}
			if len(ingestMounts) > 0 && (store == nil || uploadsDir == "") {
				return fmt.Errorf("--ingest-mount makes stored designs from a mount's folders, so it needs --store and --uploads")
			}
			hookSecret, graphState, azureSecret, err := hookSecrets(webhookSecretRef, graphStateRef, azureEventRef)
			if err != nil {
				return err
			}
			var signIn *githubSignIn
			if githubClientID != "" || githubSecretRef != "" || len(githubAllow) > 0 {
				// With --github-allow, people sign in with GitHub. Without it, the App only connects
				// GitHub for an import, and sign-in stays as the other flags set it (agni issue 2036).
				if githubClientID == "" || githubSecretRef == "" {
					return fmt.Errorf("a GitHub App needs both --github-client-id and --github-client-secret, its OAuth client")
				}
				if connectionsKey == "" {
					return fmt.Errorf("connecting GitHub keeps the person's GitHub token, so it needs --connections-key")
				}
				if len(githubAllow) > 0 && auth != authgate.Tokens {
					return fmt.Errorf("signing in with GitHub mints a token, so --github-allow needs --auth %s", authgate.Tokens)
				}
				if len(proxies) > 0 && publicURL == "" {
					return fmt.Errorf("a GitHub App behind --trusted-proxy needs --public-url, the URL a browser reaches the proxy at, since GitHub sends the browser back there and not to the address the server listens on")
				}
				secret, err := secretFlag("--github-client-secret", githubSecretRef)
				if err != nil {
					return err
				}
				signIn = &githubSignIn{clientID: githubClientID, clientSecret: string(secret), allow: githubAllow}
			}
			var oidcIn *oidcSignIn
			if oidcIssuer != "" || oidcClientID != "" || oidcSecretRef != "" || len(oidcAllow) > 0 || oidcAllowUnverified {
				if oidcIssuer == "" || oidcClientID == "" {
					return fmt.Errorf("signing in through OIDC needs both --oidc-issuer and --oidc-client-id")
				}
				if auth != authgate.Tokens {
					return fmt.Errorf("signing in through OIDC mints a token, so it needs --auth %s", authgate.Tokens)
				}
				if _, err := authgate.ParseOIDCAllow(oidcAllow); err != nil {
					return err
				}
				if len(proxies) > 0 && publicURL == "" {
					return fmt.Errorf("signing in through OIDC behind --trusted-proxy needs --public-url, the URL a browser reaches the proxy at, since the provider sends the browser back there")
				}
				oidcIn = &oidcSignIn{issuer: oidcIssuer, clientID: oidcClientID, allow: oidcAllow, label: oidcLabel, allowUnverifiedEmail: oidcAllowUnverified}
				if oidcSecretRef != "" {
					secret, err := secretFlag("--oidc-client-secret", oidcSecretRef)
					if err != nil {
						return err
					}
					oidcIn.clientSecret = string(secret)
				}
			}
			if localAccounts && auth != authgate.Tokens {
				return fmt.Errorf("--local-accounts mints a token when someone signs in, so it needs --auth %s", authgate.Tokens)
			}
			granted, err := grants.ParseAll(grantFlags)
			if err != nil {
				return err
			}
			writable, err := grants.ParseAllWrite(grantWriteFlags)
			if err != nil {
				return err
			}
			if grantsFile != "" {
				if len(grantFlags) > 0 || len(grantWriteFlags) > 0 {
					return errors.New("--grants-file and --grant, or a serve.yaml's access:, both set grants; keep one")
				}
				if granted, writable, err = grants.ReadFile(grantsFile); err != nil {
					return err
				}
			}
			if len(writable) > 0 && auth == "" {
				return fmt.Errorf("--grant-write lets people publish into a source through agni, so it needs --auth %s to know who they are", authgate.Tokens)
			}
			if len(granted) > 0 && auth == "" {
				return fmt.Errorf("--grant opens a private source to people who sign in, so it needs --auth %s; without --auth every caller reads everything", authgate.Tokens)
			}
			if pprofAddr != "" {
				if err := checkPprofAddr(pprofAddr); err != nil {
					return err
				}
			}
			diag, err := diagnosticsOpts(diagPath, diagEvery, diagKeyFile)
			if err != nil {
				return err
			}
			if (otelFlag || telemetryAddr != "") && diagEvery < time.Second {
				return fmt.Errorf("--diagnostics-interval %s: --otel and --telemetry want a second or more", diagEvery)
			}
			if mountMaxBytes < 0 || mountMaxFiles < 0 {
				return fmt.Errorf("--mount-max-bytes and --mount-max-files take 0 or more, got %d and %d", mountMaxBytes, mountMaxFiles)
			}
			b, err := loadBrand(brandName, brandLogo, brandNote)
			if err != nil {
				return err
			}
			// The cache's share comes from the whole limit, so it is read before the collector's
			// limit is set below it.
			designBytes := designCacheBytes(designCacheBytesFlag)
			if lim := setGCLimit(); lim > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "note: the Go collector aims to stay under %d MiB, below the container's memory limit\n", lim>>20)
			}
			return runViewer(cmd, viewerOpts{
				localAccounts: localAccounts,
				grants:        granted,
				writeGrants:   writable,
				auth:          auth, tlsCert: tlsCert, tlsKey: tlsKey, trustedProxies: proxies, connectionsKey: connectionsKey, oidcSignIn: oidcIn,
				webhookSecret: hookSecret, graphState: graphState, azureEventSecret: azureSecret, s3Endpoint: s3Endpoint, gcsEndpoint: gcsEndpoint, graphAPI: graphAPI, azblobEndpoint: azblobEndpoint, mountLimits: mounts.Limits{MaxBytes: mountMaxBytes, MaxFiles: mountMaxFiles}, poll: pollEvery, ingest: ingestMounts, defaultLibraries: defaultLibraries, bootstrap: plan, githubSignIn: signIn, publicURL: publicURL,
				addr: addr, webDir: webDir, mountRoot: mountRoot, nativeTools: nativeTools,
				datasheetsURL: datasheetsURL, theme: theme, datasheets: sheets,
				profilePath: profilePath, conventions: conventions,
				store:           store,
				uploadsDir:      uploadsDir,
				answers:         answers,
				answersVersion:  cmp.Or(answersVersionFlag, answersVersion()),
				apiOnly:         apiOnlyFlag,
				partsURL:        answersURL,
				partsCache:      partsCache,
				githubAPI:       githubAPI,
				githubRaw:       githubRaw,
				budget:          server.Budget{Enforce: queryBudget, Warn: queryBudgetWarn},
				slowRequest:     slowRequest,
				pprof:           pprofAddr,
				diagnostics:     diag,
				otel:            otelFlag,
				telemetry:       telemetryAddr,
				noWarmSeeds:     !warmSeedsFlag,
				parts:           partsFlag,
				role:            role,
				ingestURL:       ingestURL,
				readyWait:       readyWait,
				prepareWait:     prepareWait,
				compressWorkers: compressWorkers,
				partCopyLevel:   partCopyLevel,
				engine:          engine,
				wasmMaxBytes:    wasmMaxBytes,
				embedOrigins:    embedOrigins,
				designCache:     designCache,
				coldOpens:       coldOpens,
				designBytes:     designBytes,
				pinShares:       map[string]float64{service.BoardPinKind: boardShare, service.SheetsPinKind: sheetsShare},
				designFilesMax:  designFilesMaxBytes,
				brand:           b,
				uploadMaxBytes:  uploadMaxBytes,
				importMaxFiles:  importMaxFiles,
				importMaxBytes:  importMaxBytes,
				mcp:             mcpMode,
				mcpAuth:         mcpAuth,
				mcpNets:         mcpNets,
				viewerRooms:     viewerRooms,
				boardLayers:     boardLayers,
			})
		},
	}
	c.Flags().StringVar(&addr, "addr", ":8080", "address to listen on. Port 0 takes a free port, and the banner names the port it got")
	c.Flags().StringVar(&mcpAuth, "mcp-auth", "", "how /mcp checks its callers (agni issue 2273): \""+mcpAuthOAuth+"\" signs each MCP client in through this server, which signs the person in as the viewer does, and is the default with --auth; \""+mcpAuthNone+"\" serves /mcp with no sign-in, and is the default without --auth. With --auth and none, every call acts as "+openMCPCaller+", which a --grant names to open a source to it. none on an address other than localhost needs --trusted-network")
	c.Flags().StringArrayVar(&trustedNetworks, "trusted-network", nil, "with --mcp-auth none, a network that may call /mcp, as a CIDR such as 10.0.0.0/8; a call from elsewhere gets 403. It repeats. The caller's address is read through --trusted-proxy. 0.0.0.0/0 and ::/0 admit every address")
	c.Flags().BoolVar(&mcp, "mcp", false, "also serve the analysis over the Model Context Protocol at /mcp (streamable HTTP), for an LLM client such as Claude Code: queries, checks, traces, diffs and reviews as tools, each answer with its rows, citations and a viewer link. agni mcp serves the same tools over stdio. /mcp refuses a request whose Origin is not localhost")
	c.Flags().BoolVar(&viewerRooms, "viewer-rooms", false, "with --mcp, let an agent drive the viewer tabs open on this server (agni issue 1154): each tab offers viewer_show_sheet, viewer_locate_verdict and the rest of ViewerPageService as tools, through a relay served at /relay/, and takes calls only once its reader turns on \"Let agents drive this tab\". Off by default")
	c.Flags().StringVar(&boardLayers, "board-layers", "side", "the layers a board opens with in the viewer when its reader has chosen none (agni issue 2185): side shows the side in view, its outer copper, silkscreen, edge and drills, and fetches each other layer when it is shown; all shows every layer but the fab and documentation rows, as boards opened before")
	c.Flags().StringVar(&engine, "engine", engineServer, "which engine the viewer analyses a design on: "+engineServer+", or "+engineWasm+" to run it in the visitor's browser over the design's files (needs make wasm); a page's ?engine= overrides it")
	c.Flags().Int64Var(&wasmMaxBytes, "wasm-max-bytes", defaultWasmMaxBytes, "on the wasm engine, the largest design (its ListDesignFiles total, in bytes) the page analyses in the browser; a bigger one goes to the server engine and the page says so. A page's ?wasm-max-bytes= overrides it")
	c.Flags().StringArrayVar(&embedOrigins, "embed-origin", nil, "an origin (scheme://host[:port]) whose pages may drive an embedded viewer over postMessage (ViewerPageService, agni issue 1152); repeatable. The viewer's own origin always may")
	c.Flags().StringVar(&webDir, "web-dir", "",
		"directory holding the viewer's OWN assets (templates/ and the built static/*.js), not a folder "+
			"of designs to browse: mount those with --mount name=path. Defaults to "+defaultWebDir+
			", which is where a repo checkout keeps them, then to web_dir in the nearest agni.yaml, then to "+
			envWebDir+". An installed binary run from a design directory has no relative answer, which is "+
			"what the last two are for")
	c.Flags().StringVar(&mountRoot, "mount-root", "", "expose every subdirectory of this path as a mount named after it, so folders can be bind-mounted in without a --mount flag each; an explicit --mount of the same name wins, and a missing root yields no mounts rather than an error")
	c.Flags().Int64Var(&queryBudget, "query-budget", 0, "cap each query's work, in the units a fact base counts (comparisons, generator rows and the connections a circuit walk examines), for queries and query-backed rules alike; a request may ask for less but never more. 0 enforces nothing, so a deployment can watch what its queries cost first (see --query-budget-warn)")
	c.Flags().Int64Var(&uploadMaxBytes, "upload-max-bytes", 1<<30, "how much of the designs clients send as files (agni query --remote and the like) the server keeps, the least recently used dropped past it; a client sends a file again when it is asked for. 0 takes no files from clients")
	c.Flags().IntVar(&importMaxFiles, "import-max-files", service.DefaultImportMaxFiles, "how many files one upload of a design's folder may hold, from the designs page or agni designs push; past it the server refuses the folder before any file goes up, as a pick that holds build output or a node_modules is refused (agni issue 2204). 0 takes any number")
	c.Flags().Int64Var(&importMaxBytes, "import-max-bytes", service.DefaultImportMaxBytes, "how many bytes one upload of a design's folder may hold, by the sizes its files list, refused as --import-max-files is (agni issue 2204). 0 takes any size")
	c.Flags().IntVar(&designCache, "cache-design-entries", defaultDesignCache, "how many reads to keep between requests when --cache-design-bytes bounds nothing: a parse, a derived design, each sheet's drawing, a board, each packed board layer or a built model each count once, so a large board's open holds about 25. With a byte budget the budget alone decides. Each is checked against its files on every use and read again when one changed. 0 keeps none")
	c.Flags().IntVar(&designCache, "design-cache", defaultDesignCache, "the old name of --cache-design-entries")
	_ = c.Flags().MarkDeprecated("design-cache", "use --cache-design-entries")
	c.Flags().StringVar(&brandName, "brand-name", "", "what the web pages, the sign-in page and the reports call this server, in place of Agni, as a deployment names its own (agni issue 1986). The binary and the CLI keep agni's name")
	c.Flags().StringVar(&brandLogo, "brand-logo", "", "a logo shown with --brand-name on the landing page, the viewer and the sign-in page: an https:// URL, or an image file of up to 1 MB, which the server serves at /brand/logo")
	c.Flags().StringVar(&brandNote, "brand-note", "", "one line of text under the sign-in page's heading, such as whose server this is")
	c.Flags().Int64Var(&designFilesMaxBytes, "design-files-max-bytes", service.DesignFilesMaxBytes, "the most a design's files may add up to, an archive's members counted unpacked (agni issue 1998). A design over it opens on the server engine, since the browser would fetch every file, and check --remote cannot send it. 0 takes the default")
	c.Flags().Int64Var(&designCacheBytesFlag, "cache-design-bytes", -1, "how many bytes the kept reads may hold, by estimate. Past it the least recently used go first, and a read that cannot fit is refused with resource_exhausted rather than run. The board parts a check, query or review holds may take half of it. The default, -1, is half of GOMEMLIMIT, or of the container's cgroup memory limit, and bounds nothing when neither is set. 0 bounds nothing")
	c.Flags().Int64Var(&designCacheBytesFlag, "design-cache-bytes", -1, "the old name of --cache-design-bytes")
	_ = c.Flags().MarkDeprecated("design-cache-bytes", "use --cache-design-bytes")
	c.Flags().Float64Var(&boardShare, "cache-design-board-share", service.DefaultPinShare(service.BoardPinKind), "the part of --cache-design-bytes the board parts one check, query or review holds may take, from above 0 to 1 (agni issue 2302). A run that would hold more is refused with resource_exhausted rather than evict every other read. A serve.yaml gives it as cache: {design: {board_share: 0.5}}")
	c.Flags().Float64Var(&sheetsShare, "cache-design-sheets-share", service.DefaultPinShare(service.SheetsPinKind), "the part of --cache-design-bytes the schematic sheet parts one request holds may take, from above 0 to 1 (agni issue 2334). A request holds one sheet at a time, so a quarter is far more than one sheet needs. Each share is checked on its own")
	c.Flags().Int64Var(&queryBudgetWarn, "query-budget-warn", defaultQueryBudgetWarn, "log each query whose work passes this, with a suggested --query-budget; 0 logs nothing")
	c.Flags().BoolVar(&partsFlag, "parts", true, "keep a design's board layers and schematic sheets as parts, the pieces GetParts lists, and answer them from the parts rather than from reads the cache keeps (agni issues 2237 and 2240). The parts sit on disk beside --answers-store, or in a temp folder, and a design written to --store is made into parts when it arrives, with a manifest GetPartsManifest answers. Once they are written the server drops the packed board and the drawing. --parts=false keeps both in memory and answers from them, as before, for measuring the two paths in one build. --board-parts is its old, deprecated name")
	c.Flags().BoolVar(&partsFlag, "board-parts", true, "the old name of --parts")
	c.Flags().DurationVar(&readyWait, "ready-wait", 10*time.Minute, "with --role serve, how long /readyz answers 503 while stored designs aren't yet prepared for this build, so a rolling upgrade keeps the old pods serving while ingest prepares them (agni issue 2373). After it, /readyz passes and a note says how many designs were left. A design with no files, or whose preparation failed, doesn't hold it. 0 is ready at once")
	c.Flags().StringVar(&ingestURL, "ingest-url", "", "with --role serve, pass each write and webhook on to the ingest role at this address, such as http://agni-ingest:80, instead of refusing it, so a route that sends every path to the serve pods still lands writes (agni issue 2372). The body streams through without being held. One address, of whatever balances across the ingest replicas. Other roles ignore it, so one serve.yaml can name it for every pod")
	c.Flags().StringVar(&role, "role", "both", "which half of the server this process runs, over stores another process shares (agni issue 2331). ingest takes the writes, follows sources and prepares designs into parts. serve answers reads from the parts ingest made: it refuses writes with FAILED_PRECONDITION, builds no parts, and answers a design not yet prepared with FAILED_PRECONDITION. both, the default, runs the two in one process. ingest and serve need --store and --answers-store, so the two read and write the same stores, and serve takes none of --ingest-mount, --poll, --bootstrap or the webhook secrets. Given in --config, serve skips them with a note, so one file starts every role (agni issue 2374)")
	_ = c.Flags().MarkDeprecated("board-parts", "use --parts")
	c.Flags().DurationVar(&prepareWait, "prepare-wait", time.Minute, "how long a write that sets wait_prepared, such as agni designs replace, waits for the design's parts before it answers anyway (agni issue 2240). 0 waits as long as the preparing takes")
	c.Flags().IntVar(&compressWorkers, "compress-workers", 1, "how many brotli copies the server writes at once, of parts and of cached answers (agni issue 2258). Each worker reuses one encoder, about 14 MB for a 4 MB part, and drops it after a second with no copy to write, so the copies' memory stays under this many encoders. More workers write a large board's copies sooner")
	c.Flags().IntVar(&partCopyLevel, "part-copy-level", service.DefaultPartCopyLevel, "the brotli quality, 0 to 11, of each part's copy, the bytes a browser fetches (agni issue 2279). A server that prepares designs in the background pays a slow level once, and a browser decodes any level as fast. Over the 256 KiB window with 4 workers, on the pour board's 51 MB of parts level 5 writes 6.1 MB in 0.4 s, level 9 the same 6.0 MB in 1.3 s, and level 11 3.5 MB in 23 s with five times the encoder memory. On Jetson's 15 MB, 5 writes 3.8 MB in 0.1 s and 11 writes 3.2 MB in 9 s. So 11 is the slow-ingest choice and 9 gains nothing. The answer cache keeps its copies at 5 on the same stage, and a worker swaps encoders when the two alternate")
	c.Flags().BoolVar(&warmSeedsFlag, "warm-seeds", true, "build a design's browser-engine seed in the background whenever a request names the design, so a page analysing it in the browser finds the seed built (agni issues 1572, 2122). A seed borrows the board the server parsed, and reading and packing the rest added about 90 MiB to Jetson's first open (agni issue 2129). false builds a seed only when a browser-engine page asks for it, as a server whose viewers use the server engine wants")
	c.Flags().StringVar(&diagPath, "diagnostics", "", "append a JSON line to this file at every --diagnostics-interval: one for the server's memory and design cache, and one for each design a request touched, with its shape, what the server keeps of it and what its requests cost (agni issue 2123). Every field is a number or a word from a fixed list, so the file names no design and can be sent on. - writes to standard output. Empty writes none")
	c.Flags().DurationVar(&diagEvery, "diagnostics-interval", time.Minute, "how often --diagnostics writes its lines, and how often --otel's metrics change")
	c.Flags().StringVar(&telemetryAddr, "telemetry", "", "serve an OpenTelemetry tap at /otel/tap on this address, such as localhost:9464, on a listener of its own (agni issue 2352). agni telemetry tap connects to it and relays each metric export and span batch into a local collector, so a collector the server cannot reach still gets them. Metrics go every --diagnostics-interval. Nothing streamed names a design, so the address need not be loopback; reach it on a pod with kubectl port-forward. With no client connected the server encodes nothing for it. Empty serves none")
	c.Flags().BoolVar(&otelFlag, "otel", false, "export what --diagnostics lines hold as OpenTelemetry metrics, and each request as a trace, over OTLP/HTTP to where the standard OTEL_EXPORTER_OTLP_ENDPOINT variable says, localhost:4318 by default (agni issue 2145). OTEL_TRACES_SAMPLER and the other standard variables apply. Nothing exported names a design. It works with or without --diagnostics")
	c.Flags().StringVar(&diagKeyFile, "diagnostics-key-file", "", "a file whose bytes key the number --diagnostics gives each design, which is also the routing key the server issues for it (agni issue 1827). Replicas given one key number a design alike, so their lines join and a router sends a design's requests to one of them; nobody without the key can tell which design a number is. It also signs the part tokens GetParts hands out, so replicas accept each other's (agni issue 2247). It works without --diagnostics. Empty draws a key for this process alone")
	c.Flags().IntVar(&coldOpens, "cold-opens", 1, "how many designs the server reads at once when they are not in its design cache (agni issue 1827). A read past that waits, so a burst of first opens doesn't parse every design in memory at once. Viewers of one design share its read. 0 reads any number at once")
	c.Flags().StringVar(&pprofAddr, "pprof", "", "serve Go's runtime profiles at /debug/pprof/ on this loopback address, such as localhost:6060, on a listener of its own (agni issue 1966). go tool pprof http://localhost:6060/debug/pprof/heap shows where a live server's memory goes. A profile names the designs the server holds and the endpoint asks nobody who they are, so an address off loopback is refused; reach it on a pod with kubectl port-forward. Empty serves none")
	c.Flags().DurationVar(&slowRequest, "slow-request", 0, "log each request that takes longer than this (e.g. 2s), with the stage that took the most, which cache tier answered each read, its slowest rules, the routing key it carried, and its query plan when evaluating was the slowest stage; 0 logs nothing. A client can ask for any request's breakdown with an Agni-Timing header")
	c.Flags().StringArrayVar(&nativeTools, "enable-native", nil, "allow a native golden renderer by tool name, e.g. kicad-cli (repeatable; off by default)")
	c.Flags().StringVar(&datasheetsURL, "workbench-url", "", "where the datasheet workbench is served, e.g. http://host:8090 for a running agnids serve; the landing page links its Datasheets card and datasheet recents there, and hides both when this is empty")
	// --datasheets-url is --workbench-url's old name, which sat one suffix from --datasheets, the service
	// agni reads facts from (agni issue 2536). It sets the same link.
	c.Flags().StringVar(&datasheetsURL, "datasheets-url", "", "the old name of --workbench-url")
	_ = c.Flags().MarkDeprecated("datasheets-url", "use --workbench-url")
	c.Flags().StringVar(&theme, "theme", "default", "render palette: "+strings.Join(themeNames(), " | ")+" (applies to SVG and WebGL)")
	c.Flags().StringArrayVar(&sheets, "datasheets", nil, datasheetsFlagHelp+", such as http://host:8090 for agnids params serve. Each service is asked once at start, so a wrong URL or a folder that does not load stops the server. Each request fetches its design's parts in one batch, and a spec published there reaches the next request")
	c.Flags().StringVar(&conventions, "conventions", "", "an operator naming-convention config (YAML) used as this server's DEFAULT: its rules join the catalog every rule-running surface uses, and its lexicon becomes the default naming vocabulary. A request may carry its own, which REPLACES this one for that request (both halves); reusing this config's name is fine and is the natural way to refine it")
	c.Flags().StringVar(&profilePath, "profile-path", "", "directory of YAML interface-profile declarations composed into the catalog every rule-running surface uses")
	c.Flags().StringVar(&storeURL, "store", "", "where this server keeps its records, as a URL: file:///srv/agni/meta keeps them as files in that folder, created if absent (agni issue 1732); sqlite:///srv/agni/agni.db in one sqlite file; postgres://agni@db/agni in postgres, with the password in PGPASSWORD; datastore://project?namespace=agni in Cloud Datastore (agni issue 1733). The records are designs, each artifact's manifest of paths and hashes, projects, packs, each design's reports, snapshot definitions and review runs; they hold no file bytes. Without it, snapshots live in memory, review runs are not kept, and no design can be created. In a container, mount a volume here")
	c.Flags().StringVar(&uploadsURL, "uploads", "", "where this server keeps the files of designs its users upload, as a URL: file:///srv/agni/files, created if absent (agni issue 1739), or a bucket, s3://<bucket>/<prefix>, gs://<bucket>/<prefix> or azblob://<account>/<container>/<prefix>, with a local copy in --cache-uploads-dir (agni issues 1730, 1910). An azblob:// one signs with AZURE_STORAGE_KEY, or as the workload or managed identity the server runs as. It keeps each file once, by hash, and never changes one, and serves each design's files as the mount \""+uploadsMount+"\". Needs --store. Without it, a design's files cannot be written")
	c.Flags().StringVar(&answersURL, "answers-store", "", "where this server keeps the answers it prepares for a design, as a URL: file:///srv/agni/answers, created if absent, or a bucket, s3://<bucket>/<prefix>, gs://<bucket>/<prefix> or azblob://<account>/<container>/<prefix>, signed in as --uploads is (agni issue 2045). The answers are a design's parse, drawings, board, packed board layers and their keys, and its board's catalog of parts, each keyed by the files it read and by this build, and the board's parts sit under parts/, so a restart or a second replica over the same store restores them rather than building them, and a new release builds its own. With it, a design written to --store is prepared in the background, so its first open restores. Empty keeps them in a temp folder that a stop removes with --parts, so the server can drop a parsed board it can restore, and in memory alone with --parts=false")
	c.Flags().StringVar(&partsCache, "cache-parts-dir", "", "the local folder in front of a bucket --answers-store's parts, as a path or file:// URL (agni issue 2277). It keeps a copy of each part the server wrote or fetched, past a restart, so a part it held before goes out from disk with no bucket read. Point it at a persistent volume. A lost or partial copy is fetched again and checked against its hash, and the parts sweep removes a copy no manifest names. Empty keeps the copies in a temp folder that a stop removes. A file:// --answers-store refuses it, since its parts are on disk already")
	c.Flags().StringVar(&partsCache, "parts-cache", "", "the old name of --cache-parts-dir")
	_ = c.Flags().MarkDeprecated("parts-cache", "use --cache-parts-dir")
	c.Flags().Int64Var(&uploadsCacheMax, "cache-uploads-max-bytes", -1, "the most bytes --cache-uploads-dir's copies may hold (agni issue 2305). Past it, the hourly sweep drops the copies read longest ago. While the views still link too many, it drops the views of designs no one has read for an hour, then drops copies again. A dropped copy refills from the bucket when read. A copy a view still links stays. -1, the default, is half the space the cache can use at start: what its copies hold plus the volume's free space. 0 bounds nothing")
	c.Flags().Int64Var(&uploadsCacheMax, "uploads-cache-max-bytes", -1, "the old name of --cache-uploads-max-bytes")
	_ = c.Flags().MarkDeprecated("uploads-cache-max-bytes", "use --cache-uploads-max-bytes")
	c.Flags().StringVar(&uploadsCache, "cache-uploads-dir", "", "the local folder in front of an s3:// or gs:// --uploads, as a path or file:// URL. It keeps a copy of each file the server reads and every design's view, and refills from the bucket when lost. Empty takes a folder named for the bucket under the user's cache folder (agni issue 1730)")
	c.Flags().StringVar(&uploadsCache, "uploads-cache", "", "the old name of --cache-uploads-dir")
	_ = c.Flags().MarkDeprecated("uploads-cache", "use --cache-uploads-dir")
	c.Flags().StringVar(&githubAPI, "github-api", "", "the GitHub REST API the server reads github:// mounts through, signs people in with, and checks access against, such as https://github.example.com/api/v3 for a GitHub Enterprise Server (agni issue 1802). Sign-in goes through the same host. Empty is api.github.com")
	c.Flags().StringVar(&githubRaw, "github-raw", "", "the host a linked github:// artifact's files are downloaded from; a test names its own")
	_ = c.Flags().MarkHidden("github-raw")
	c.Flags().BoolVar(&apiOnlyFlag, "api-only", false, "serve the API alone, with no viewer and no --web-dir, as agni trial --profile --roles runs a server")
	c.Flags().StringVar(&answersVersionFlag, "answers-version", "", "the version --answers-store keeps entries under, for a build that names none, as agni trial --profile --roles runs one")
	_ = c.Flags().MarkHidden("api-only")
	_ = c.Flags().MarkHidden("answers-version")
	c.Flags().StringVar(&auth, "auth", "", "ask every caller who they are: \""+authgate.Tokens+"\" accepts the tokens agni token create makes in --store, and refuses a call without one (agni issue 1627). A browser signs in at /signin. Needs --store, and --tls-cert and --tls-key unless --addr is on localhost or --trusted-proxy names the proxy that ends TLS. Empty asks nobody")
	c.Flags().StringVar(&connectionsKey, "connections-key", "", "where the key that seals people's own GitHub tokens is, as env:NAME or file:/abs/path holding 64 hex characters (agni issue 1728). With it, a caller keeps their own connection with agni connections add --mine, and a design linked from a private repo opens for them when their token can read the repo. Needs --store and --uploads")
	c.Flags().StringVar(&webhookSecretRef, "github-webhook-secret", "", "where the secret GitHub signs push webhooks with is, as env:NAME or file:/abs/path (agni issue 1726). With it, the server takes deliveries at "+githubHookPath+", and a push to a branch a linked design follows syncs the design, or marks it when the design is set to mark. Give every repo's webhook this one secret. It proves a delivery came from GitHub and grants no access to any repo. Needs --store and --uploads")
	c.Flags().StringVar(&githubClientID, "github-client-id", "", "the client id of the GitHub App people sign in through (agni issue 1772). With --github-client-secret and --github-allow, /signin offers Sign in with GitHub and agni login signs in from a terminal. Either one keeps the person's GitHub token as their own connection. Needs --auth tokens and --connections-key")
	c.Flags().StringVar(&githubSecretRef, "github-client-secret", "", "where the GitHub App's client secret is, as env:NAME or file:/abs/path; with --github-client-id")
	c.Flags().StringSliceVar(&githubAllow, "github-allow", nil, "who may sign in with GitHub, as org:<org> for an org's members or user:<login>, comma-separated or repeated; with --github-client-id")
	c.Flags().StringVar(&oidcIssuer, "oidc-issuer", "", "the issuer URL of an OpenID Connect provider people sign in through, such as https://login.microsoftonline.com/<tenant>/v2.0 for Entra ID (agni issue 1811). With --oidc-client-id and --oidc-allow, /signin offers it beside any GitHub sign-in, and agni login --with oidc signs in from a terminal through its device flow. A person signs in as oidc:<sub> and keeps no connection. Needs --auth tokens")
	c.Flags().StringVar(&grantsFile, "grants-file", "", "read --grant from a YAML file holding only access: [{source, allow: [pattern]}], a serve.yaml's shape, so agnids can read the same file (agni issue 1895). An empty list grants nothing. Not with --grant or a serve.yaml's access:")
	c.Flags().StringVar(&oidcClientID, "oidc-client-id", "", "the client id registered with the --oidc-issuer provider, whose redirect URI is <public-url>/signin/oidc/callback/")
	c.Flags().StringVar(&oidcSecretRef, "oidc-client-secret", "", "where that client's secret is, as env:NAME or file:/abs/path; empty for a public client")
	c.Flags().StringSliceVar(&oidcAllow, "oidc-allow", nil, "who may sign in through --oidc-issuer, as domain:<domain> for a verified email in it, group:<id> for a value in the groups claim, sub:<sub> for one person, or hd:<domain> for a Google Workspace domain, comma-separated or repeated")
	c.Flags().BoolVar(&oidcAllowUnverified, "oidc-allow-unverified-email", false, "let an --oidc-allow domain: rule admit an email the provider didn't verify, as Entra ID work accounts are unless the app registration adds the xms_edov optional claim (agni issue 1992). Safe only with a single-tenant issuer, where the tenant controls every address in its domains")
	c.Flags().StringVar(&oidcLabel, "oidc-label", "", "the provider's name on the sign-in button, such as Okta. Empty is \"single sign-on\"")
	c.Flags().BoolVar(&localAccounts, "local-accounts", false, "let people sign in at /signin with a username and password an operator made with agni users add (agni issue 1815). A person signs in as local:<username> and gets the same kind of token a GitHub or OIDC sign-in mints. Nobody can sign themselves up, and the form allows 5 tries per username and 20 per address before it asks them to wait. Needs --auth tokens")
	c.Flags().StringArrayVar(&grantWriteFlags, "grant-write", nil, "let people publish into a source through agni, as --grant names readers: source=pattern,pattern, such as azblob://acct/designs=github:org:hw-team (agni issue 1910); repeatable. agni writes with the mount's own connection, so the people it lets in need no role on the storage. Each write is checked against these, recorded with who made it, and moves the designs that follow the folder. The source is a mount's source, spelt as agni mounts ls shows it. A serve.yaml gives the same as write: [pattern] in an access: entry. Needs --auth tokens")
	c.Flags().StringArrayVar(&grantFlags, "grant", nil, "let people read a private source with no GitHub connection of their own, as source=pattern,pattern, such as github://acme/board=local:* (agni issue 1889); repeatable. A pattern is * for anyone signed in, a prefix and a final * such as local:*, oidc:* or github:*, one subject such as local:alice, oidc:group:<id> for a value of the OIDC groups claim, or github:org:<org> for a GitHub org's members, each as the person's sign-in saw it (agni issue 1896). The source is a mount's github:// source, spelt as agni mounts ls shows it. A serve.yaml gives the same as access: [{source, allow: [pattern]}]. Needs --auth tokens")
	c.Flags().StringVar(&publicURL, "public-url", "", "the server's URL as a browser reaches it, such as https://agni.example.com. GitHub sends a signed-in browser back to <public-url>/signin/github/callback/, which the GitHub App must list. Empty takes the address the server listens on, which works on localhost only")
	c.Flags().StringVar(&graphStateRef, "msgraph-client-state", "", "where the secret Microsoft Graph echoes in each change notification is, as env:NAME or file:/abs/path (agni issue 1729). With it, the server takes notifications at "+graphHookPath+", agni mounts webhook subscribes a SharePoint mount's drive there, and the server renews each subscription before Graph ends it. A change in the drive syncs or marks the designs that follow a folder in it. Graph sends notifications only to a public https address. Needs --store and --uploads")
	c.Flags().StringVar(&azureEventRef, "azure-event-secret", "", "where the secret an Event Grid subscription's endpoint carries as ?key= is, as env:NAME or file:/abs/path (agni issue 1910). With it, the server takes a storage account's BlobCreated and BlobDeleted events at "+azureHookPath+"?key=<secret>, answers the subscription's validation, and syncs or marks the designs that follow a prefix above each blob. Event Grid can't sign a delivery, so the secret proves it. Needs --store and --uploads")
	c.Flags().StringVar(&s3Endpoint, "s3-endpoint", "", "the S3 API an s3:// mount reads, for an S3-compatible store such as MinIO. Empty is AWS (agni issue 1730)")
	c.Flags().StringVar(&gcsEndpoint, "gcs-endpoint", "", "the Cloud Storage API a gs:// mount reads. Empty is Google's (agni issue 1730)")
	c.Flags().StringVar(&azureClientID, "azure-client-id", "", "the client id of the managed identity the server signs in to Azure as, for Blob Storage and an azure_auth=entra --store (agni issue 2267). It sets AZURE_CLIENT_ID, which a user-assigned managed identity needs. AKS workload identity sets that variable itself, and a different value here stops the server. A serve.yaml sets it as the key azure.identity.client_id. Empty leaves the environment alone")
	c.Flags().StringVar(&azblobEndpoint, "azblob-endpoint", "", "the Blob service an azblob:// mount or --uploads reads, with {account} for the storage account, such as http://127.0.0.1:10000/{account} for Azurite or https://{account}.blob.core.chinacloudapi.cn for a national cloud. Empty is https://{account}.blob.core.windows.net (agni issue 1910)")
	c.Flags().StringVar(&graphAPI, "graph-api", "", "the Microsoft Graph API a msgraph:// mount reads, for a national cloud. Empty is https://graph.microsoft.com/v1.0 (agni issue 1729)")
	c.Flags().Int64Var(&mountMaxBytes, "mount-max-bytes", mounts.DefaultLimits.MaxBytes, "the most one read from a github://, s3://, gs:// or msgraph:// mount may download, in bytes, LFS objects counted at their own size (agni issue 1877). A GitHub mount fetches each folder as it is read, so this caps one board's folder, not the repo. A bucket or SharePoint mount downloads all of it when made, so this caps the whole mount. It also caps a file written through a mount. 0 takes the default")
	c.Flags().IntVar(&mountMaxFiles, "mount-max-files", mounts.DefaultLimits.MaxFiles, "the most files one read from a github://, s3://, gs:// or msgraph:// mount may download, counted as --mount-max-bytes counts bytes (agni issue 1877). 0 takes the default")
	c.Flags().StringVar(&bootstrapPath, "bootstrap", "", "a YAML file naming the connections, mounts, packs, designs and projects this server should hold (agni issue 1808). The server applies it at start and again until every entry applies, and /readyz answers 503 until then. An entry that already matches is left alone. A stored design, pack or project the file doesn't name is logged, and prune: true in the file deletes it. Needs --store and --uploads")
	c.Flags().BoolVar(&checkStrict, "strict", false, "with --check, also exit 1 when the config uses a deprecated key or a key the role skips (agni issue 2376), so a pipeline can check a config before a rollout")
	c.Flags().BoolVar(&checkOnly, "check", false, "reach what the server would at start and exit without listening (agni issue 2269): ping a postgres:// --store, write and read a probe blob in a bucket --uploads and --answers-store, list each bootstrap mount's Blob Storage container, read --oidc-issuer's discovery document, and fetch the Azure identity's token when one signs. It prints a line for each, ok, FAIL with the error, or skip, and exits 1 if any failed. It reads no design. It also prints a WARN line for each deprecated flag the command line or --config sets, naming its replacement, and for each --config key --role serve skips")
	c.Flags().StringVar(&configPath, "config", "", "a YAML file that sets these flags (agni issue 1853). Each key is a flag's name, with underscores for dashes, and sections nest: github: {client_id: x} sets --github-client-id. A list sets a list flag. bootstrap: holds the --bootstrap resources inline, or names their file. A flag typed here wins over the file, and an unknown key stops the server before it listens. A value is passed as written, so a path resolves as the flag's would and a secret stays an env: or file: reference")
	c.Flags().DurationVar(&pollEvery, "poll", 0, "ask every source a linked design follows whether it moved, this often, such as 5m (agni issue 1726). It resolves each branch or folder once per pass, one request to GitHub for a repo, and syncs or marks the designs behind it. Servers sharing a store take turns through a lease in it (agni issue 1827). 0 polls nothing. Needs --store and --uploads")
	c.Flags().StringArrayVar(&defaultLibraries, "default-library", nil, "a library every design reads under when its project names no default libraries, or when it is in no project, as <id> or libraries/<id> (agni issue 2607); repeatable, in the order they layer. A design's own libraries layer after it")
	c.Flags().StringArrayVar(&ingestMounts, "ingest-mount", nil, "a mount whose folders become stored designs as they arrive, such as the blob container a customer drops boards into (agni issue 2268); repeatable. The server reads the source as it is now, proposes the designs its files make, as agni propose does, and adds each with its artifacts following their files, as a linked design's do, so it is prepared into parts before anyone opens it. A later look adds a file that landed late, such as a board after its schematic, and a changed file syncs as any linked design's does. It looks at start, on each --poll pass, and on each Event Grid or Graph change in the mount's source. A design id the mount did not make is left alone, and a folder that leaves the mount keeps its design. Needs --store and --uploads")
	c.Flags().StringVar(&tlsCert, "tls-cert", "", "a PEM certificate file to serve HTTPS with, HTTP/2 included, so gRPC clients reach the server over TLS; with --tls-key")
	c.Flags().StringVar(&tlsKey, "tls-key", "", "the PEM private key file for --tls-cert")
	c.Flags().StringSliceVar(&trustedProxy, "trusted-proxy", nil, "the proxy that ends TLS in front of the server, as an address or a CIDR range such as 10.0.0.0/8, comma-separated or repeated (agni issue 1810). With it, --auth serves plain HTTP on any address, and a request from one of these that says X-Forwarded-Proto: https gets Secure cookies. A forwarded header from any other peer is ignored. The proxy must set X-Forwarded-Proto itself rather than pass on the client's")
	return c
}

// githubSignIn is the GitHub App a server signs people in through (agni issue 1772).
// anonymousOwner owns the GitHub connections of a server that signs no one in (agni issue 2036).
const anonymousOwner = "anonymous"

type githubSignIn struct {
	clientID, clientSecret string
	allow                  []string
}

// oidcSignIn is the OpenID Connect provider a server signs people in through (agni issue 1811).
type oidcSignIn struct {
	issuer, clientID, clientSecret, label string
	allow                                 []string
	// allowUnverifiedEmail is --oidc-allow-unverified-email (agni issue 1992).
	allowUnverifiedEmail bool
}

// viewerOpts is everything the viewer server is built from, so `serve` and `open` compose the same
// process from different inputs.
//
// `serve` fills every field from its flags. `open` fills three and leaves the rest zero, since it
// offers one design, no deployment config and no review store.
type viewerOpts struct {
	addr        string
	webDir      string
	mountRoot   string
	nativeTools []string
	theme       string
	// datasheets are the server-wide datasheet services, --datasheets (agni issue 2523).
	datasheets  []string
	profilePath string
	conventions string

	// store is the opened --store, where the server keeps its records: designs, projects, snapshot
	// definitions, review runs, runtime mounts, connections and tokens. Nil without --store.
	store *storeurl.Store
	// marksDir is a folder to keep marks in when there is no store, as `agni open` keeps them per user
	// (agni issue 1594). Ignored when store is set, since marks then live in the store.
	marksDir string
	// uploadsDir is --uploads' folder, where the server keeps uploaded files by hash.
	uploadsDir string
	// defaultLibraries are --default-library's libraries, which a design reads under when its project
	// names none (agni issue 2607).
	defaultLibraries []string
	// githubAPI is the GitHub REST API's base URL, which a github:// mount reads through.
	githubAPI string
	// githubRaw is the host a linked github:// artifact's files are downloaded from, defaultGitHubRaw
	// when empty.
	githubRaw string
	// budget is the work budget every query the server evaluates runs under, and the threshold above
	// which a query's cost is logged (agni issue 792).
	budget server.Budget
	// slowRequest is --slow-request: requests over it are logged with where their time went.
	slowRequest time.Duration
	// pprof is --pprof, a loopback address that serves the runtime profiles, or "" for none.
	pprof string
	// listener, when non-nil, is a listener the caller already BOUND, and the server serves on it
	// instead of binding addr itself. `--server self` holds the port from the moment the flag is
	// parsed, so a taken port fails before the command does its work and nothing can take the port
	// between the check and the serve.
	listener net.Listener
	// stop, when non-nil, shuts the server down once it is done, as SIGTERM does: the server stops
	// accepting, drains its requests and closes its idle connections. A caller that only closed the
	// listener would leave each keep-alive connection served, holding the handler and every cache
	// behind it (agni issue 2317).
	stop context.Context
	// extraMounts are mounts the caller composed itself, merged with the declared and discovered ones.
	// `open` uses it to serve the mount it minted for the design named on the command line.
	extraMounts []mounts.Mount
	// banner replaces the default "serving ... at ..." line when non-nil. `open` prints the design's
	// own URL instead, so the link opens the design rather than a browse tree.
	banner func(urls []string, mountCount int)

	// requireViewer refuses to start without the viewer's assets, for `open`, which exists to show a
	// page. `serve` leaves it false and may run the API alone (resolveServeAssets).
	requireViewer bool
	// diagnostics is --diagnostics and its interval and key, nil for none (agni issue 2123).
	diagnostics *diagnosticsConfig
	// otel is --otel: export the diagnostics numbers and a span per request over OTLP, to where the
	// standard OTEL_EXPORTER_OTLP_* variables say (agni issue 2145).
	otel bool
	// telemetry is --telemetry, the address the OpenTelemetry tap listens on, or "" for none (agni
	// issue 2352). onTelemetry hears the address it bound, for a test.
	telemetry   string
	onTelemetry func(string)
	// noWarmSeeds leaves a design's seed unbuilt until a browser-engine page asks for it (--warm-seeds
	// false, agni issue 2122).
	noWarmSeeds bool
	// apiOnly serves the API alone and looks for no viewer assets, for `trial --profile`, whose
	// server only its own requests reach (agni issue 2123).
	apiOnly bool
	// onCaches, when non-nil, is handed the server's design cache and its cache of compressed
	// answers once both are built, so `trial --profile` can report what they hold (agni issues 2198,
	// 2207).
	onCaches func(*service.DesignCache, *immutable.Cache)
	// onParts, when non-nil, is handed the server's store of board parts, so `trial --profile` can
	// report what it holds (agni issue 2237).
	onParts func(service.PartStore)
	// onStage, when non-nil, is handed the server's compression stage, so `trial --profile` can read
	// the live heap once the stage holds no encoder, as a server's diagnostics line does (agni issue
	// 2258).
	onStage func(*compress.Stage)
	// wrapManifests, set by a test, wraps the server's store of parts manifests, to stand in for
	// another server writing one meanwhile (agni issue 2265).
	wrapManifests func(service.ManifestStore) service.ManifestStore
	// parts keeps a design's board layers and sheets as parts and answers from them (--parts, agni
	// issues 2237 and 2240).
	parts bool
	// role is --role: ingest, serve or both (agni issue 2331).
	role string
	// readyWait is --ready-wait: how long a serve role's /readyz waits for this build's parts before
	// it passes anyway (agni issue 2373). Zero passes at once.
	readyWait time.Duration
	// readyEvery is how often a serve role checks its parts for /readyz. Zero means readyEveryDefault.
	readyEvery time.Duration
	// ingestURL is --ingest-url: where a serve role passes the writes and webhooks it takes on to
	// (agni issue 2372). Empty refuses them.
	ingestURL string
	// prepareWait caps how long a write with wait_prepared waits for its parts (--prepare-wait).
	prepareWait time.Duration
	// compressWorkers is how many brotli encoders the parts' and answers' copies may hold at once
	// (--compress-workers). Zero means one.
	compressWorkers int
	// partCopyLevel is --part-copy-level, the brotli quality of the parts' copies.
	partCopyLevel int
	// partsURL is where the board's parts are kept: --answers-store's URL, whose folder or prefix
	// holds them under parts/. Empty keeps them in a temp folder for this process alone (see
	// storeurl.OpenParts).
	partsURL string
	// partsCache is --cache-parts-dir, the folder a bucket parts store keeps its local copies in past
	// the process. Empty takes a temp folder.
	partsCache string

	// datasheetsURL is where the datasheets workbench is served, for the landing page's links.
	datasheetsURL string

	// engine is the viewer's default engine, engineServer or engineWasm (agni issue 853).
	engine string

	// wasmMaxBytes is the largest design the page analyses in the browser (agni issue 852).
	wasmMaxBytes int64
	// embedOrigins are the origins besides the viewer's own whose pages may drive it over
	// postMessage (--embed-origin, agni issue 1152).
	embedOrigins []string
	// designCache is how many reads the server keeps between requests (agni issue 895). A read is a
	// parse, a derived design, a drawing, a board or a built model. 0 keeps none.
	designCache int
	// designBytes bounds the bytes the server's kept reads hold, by estimate, and refuses a read past
	// it (agni issue 1972). 0 bounds nothing.
	designBytes int64
	// pinShares is --cache-design-board-share and --cache-design-sheets-share, each kind's part of
	// designBytes a run's pinned parts may hold (agni issues 2302, 2334). Nil takes the defaults.
	pinShares map[string]float64
	// coldOpens is how many designs the server reads at once on a cache miss (--cold-opens, agni
	// issue 1827). 0 reads any number.
	coldOpens int
	// designFilesMax bounds a design's files, archive members unpacked, for ListDesignFiles and a
	// design sent as files (agni issue 1998). 0 takes service.DesignFilesMaxBytes.
	designFilesMax int64
	// brand is what the web pages, the sign-in page and the reports call this server (agni issue
	// 1986).
	brand brand
	// uploadMaxBytes caps how many bytes of uploaded designs the server keeps. A client uploads a
	// design by sending its files (agni issue 1061). 0 takes none.
	uploadMaxBytes int64
	// importMaxFiles and importMaxBytes cap one upload of a design's folder (agni issue 2204). 0
	// lifts a cap.
	importMaxFiles int
	importMaxBytes int64

	// mcp serves the services over the Model Context Protocol as well (agni issue 910): mcpHTTP at
	// /mcp beside the Connect API, or mcpStdio on stdin and stdout in place of the listener.
	mcp string
	// mcpAuth is how /mcp checks its callers, mcpAuthOAuth or mcpAuthNone (agni issue 2273), and
	// mcpNets the networks an open /mcp answers. No networks admits every address.
	mcpAuth string
	mcpNets []netip.Prefix
	// mcpLinks names a running `agni serve`, and an answer over stdio links to that viewer. Empty
	// withholds links. Over HTTP the server links to itself.
	mcpLinks string
	// viewerRooms serves a relay at /relay/ and the room bridge's tools on /mcp, so an agent can drive
	// the viewer tabs open on this server (--viewer-rooms, agni issue 1154). It needs mcpHTTP and the
	// viewer.
	viewerRooms bool
	// boardLayers is "all" when boards open with every layer rather than the side in view
	// (--board-layers, agni issue 2185).
	boardLayers string

	// auth is --auth: authgate.Tokens checks every call's token, and "" checks none (agni issue 1627).
	auth string
	// tlsCert and tlsKey are --tls-cert and --tls-key, the files the server speaks HTTPS with. Both
	// empty serves cleartext.
	tlsCert, tlsKey string
	// trustedProxies are --trusted-proxy, the proxies that end TLS in front of the server (agni issue
	// 1810).
	trustedProxies skmw.TrustedProxies
	// connectionsKey is --connections-key, where the key sealing people's own tokens is.
	connectionsKey string
	// githubSignIn is the GitHub App people sign in through, nil for none (agni issue 1772).
	githubSignIn *githubSignIn
	// oidcSignIn is the OpenID Connect provider people sign in through, nil for none (agni issue 1811).
	oidcSignIn *oidcSignIn
	// localAccounts is --local-accounts, which signs people in with the accounts agni users add makes
	// (agni issue 1815).
	localAccounts bool
	// grants are --grant, or a serve.yaml's access:, each validated. They let a signed-in caller read
	// a private source with no connection of their own (agni issue 1889).
	grants []connections.SourceGrant
	// writeGrants are --grant-write, or write: in a serve.yaml's access:, each validated. They let a
	// signed-in caller publish into a mount's source through agni (agni issue 1910).
	writeGrants []connections.SourceGrant
	// publicURL is --public-url, the server's URL as a browser reaches it. Empty takes the address it
	// listens on.
	publicURL string
	// webhookSecret is --github-webhook-secret resolved. Empty serves no webhook (agni issue 1726).
	webhookSecret []byte
	// graphState is --msgraph-client-state resolved. Empty serves no Graph notifications (agni
	// issue 1729).
	graphState []byte
	// azureEventSecret is --azure-event-secret resolved. Empty serves no Event Grid deliveries (agni
	// issue 1910).
	azureEventSecret []byte
	// s3Endpoint, gcsEndpoint, graphAPI and azblobEndpoint are --s3-endpoint, --gcs-endpoint,
	// --graph-api and --azblob-endpoint.
	s3Endpoint, gcsEndpoint, graphAPI, azblobEndpoint string
	// mountLimits is --mount-max-bytes and --mount-max-files. A zero field takes goapplib's default.
	mountLimits mounts.Limits
	// poll is --poll, how often the server asks followed sources whether they moved. 0 never asks.
	poll time.Duration
	// ingest is --ingest-mount, the mounts whose folders become stored designs as they arrive.
	ingest []string
	// bootstrap is --bootstrap read, the resources the server makes at start. Nil makes none.
	bootstrap *service.BootstrapPlan
	// follow, when non-nil, receives the server's follower before it starts polling, for a test to
	// wait on its moves or hear its turns.
	follow func(*follower)

	// answers is the opened --answers-store, where the design cache keeps what it builds past the
	// process (agni issue 2045). Nil keeps it in memory alone, and prepares nothing in the background.
	answers storeurl.Answers
	// answersVersion names this build in every key the answers store holds, so another build never
	// reads them. Empty keeps nothing in the store (see answersVersion).
	answersVersion string
	// prepared, when non-nil, receives the server's design cache and its background preparer, for a
	// test to read their counters.
	prepared func(*service.DesignCache, *service.Preparer)
	// backfilled, when non-nil, hears the designs the start's backfill queued, once they are
	// prepared, or nil when this server did not hold its lease.
	backfilled func(queued []string)
}

// partTokenTTL is how long a token GetParts hands out lets a client fetch a part. A viewer left
// open past it asks GetParts again when a fetch answers 403.
const partTokenTTL = 12 * time.Hour

// answersVersion is the version a server's answers are stored under: the browser engine's store
// version, which changes with every release and every uncommitted build that make agni stamps. A
// build that cannot name its version, such as a plain go build from a dirty tree, returns "" and
// keeps nothing in the store.
func answersVersion() string {
	v := wasmengine.StoreVersion()
	if v == "" {
		return ""
	}
	return "serve " + v
}

// proxyList names the trusted proxies for the startup note.
func proxyList(p skmw.TrustedProxies) string {
	out := make([]string, len(p))
	for i, x := range p {
		out[i] = x.String()
	}
	return strings.Join(out, ",")
}

const (
	mcpHTTP  = "http"
	mcpStdio = "stdio"
)

// The two engines a viewer page can analyse its design on.
const (
	engineServer = "server"
	engineWasm   = "wasm"
)

// defaultWasmMaxBytes is where the browser engine stops by default, measured in agni issue 852. A
// 97 MB KiCad board (1834 components) checked in 8.8 s in a Chromium worker at a 451 MB peak, 4 to 5
// times its native time, so 128 MB keeps a board of that class in the browser with some margin. The
// bytes are a proxy for cost that was calibrated on KiCad alone, where a board file is most of the
// size; an EDIF netlist of the same byte count may cost more.
const defaultWasmMaxBytes = 128 << 20

// defaultDesignCache keeps about three large designs when no byte budget bounds the cache. A Jetson
// open holds about 25 reads, one per sheet's drawing and one per packed board layer, besides its
// parse, design, board and model. A person moving between a few boards in the viewer needs about
// that many (agni issue 895). With a byte budget the count stops applying (agni issue 2155).
const defaultDesignCache = 75

// runViewer builds and runs the viewer server for both `serve` and `open`.
func runViewer(cmd *cobra.Command, o viewerOpts) error {
	// lines writes the server's log to stderr, and to OpenTelemetry once export starts below.
	lines := newServeLog(cmd.ErrOrStderr())
	if o.mcpAuth == "" {
		// serve's flags settle it. A caller that builds viewerOpts itself, as a test does, gets the
		// same default: oauth with --auth, none without (agni issue 2273).
		o.mcpAuth = mcpAuthNone
		if o.auth != "" {
			o.mcpAuth = mcpAuthOAuth
		}
	}
	// life ends when the server stops, and stops the work it started, such as the uploads sweep.
	base := cmd.Context()
	if base == nil {
		base = context.Background()
	}
	life, stop := context.WithCancel(base)
	defer stop()
	// background counts the goroutines the server starts on life, such as the uploads sweep and the
	// token prune. The server ends life and waits for them before it returns, so none of them writes
	// to the store after the server has stopped (agni issues 1867, 1869).
	var background sync.WaitGroup
	defer func() {
		stop()
		background.Wait()
	}()
	spawn := func(run func()) {
		background.Add(1)
		go func() {
			defer background.Done()
			run()
		}()
	}
	if o.pprof != "" {
		bound, err := servePprof(life, o.pprof, spawn, lines)
		if err != nil {
			return err
		}
		lines.Printf("runtime profiles at http://%s/debug/pprof/", bound)
	}
	if o.engine != "" && o.engine != engineServer && o.engine != engineWasm {
		return fmt.Errorf("--engine %q: want %s or %s", o.engine, engineServer, engineWasm)
	}
	addr, webDir, mountRoot := o.addr, o.webDir, o.mountRoot
	nativeTools, theme := o.nativeTools, o.theme
	profilePath, conventions := o.profilePath, o.conventions
	if theme == "" {
		theme = "default"
	}
	style, ok := render.Themes[theme]
	if !ok {
		return fmt.Errorf("unknown --theme %q (have: %s)", theme, strings.Join(themeNames(), ", "))
	}
	// The viewer's assets come from --web-dir, never a positional argument, since a positional
	// invited passing a DESIGN folder; checkWebAssets still guards that mistake (#468).
	var assets webAssets
	if o.apiOnly {
		// No page is served, so no assets are looked for.
	} else if o.requireViewer {
		dir, source, err := resolveWebAssets(webDir, os.Getenv)
		if err != nil {
			return err
		}
		assets = webAssets{dir: dir, source: source, viewer: true}
	} else {
		var err error
		if assets, err = resolveServeAssets(webDir, os.Getenv); err != nil {
			return err
		}
	}
	dir, source := assets.dir, assets.source
	// Only a value from the ENVIRONMENT is narrated here. applyEnvConfig already names the agni.yaml
	// it read, and the serving line prints the directory. Nothing else reports an AGNI_WEB_DIR that
	// someone exported into a shell months ago.
	if source == envWebDir {
		lines.Printf("note: serving web assets from %s (%s).", dir, source)
	}
	explicit, err := mountset.Parse(cliMountSpecs)
	if err != nil {
		return err
	}
	// --mount-root is the container's zero-flag path. Every subdirectory under it becomes a mount
	// named after itself, so `-v ~/boards:/workspace/boards` needs no --mount. Explicit --mount
	// values win on a name collision (see mountset.Merge). Empty disables discovery, as a local
	// `make serve` wants.
	var discovered []mounts.Mount
	if mountRoot != "" {
		if discovered, err = mountset.Discover(mountRoot); err != nil {
			return err
		}
	}
	// A caller-composed mount is layered in last, so `open`'s minted mount sits alongside anything a
	// flag or an agni.yaml declared.
	fixed := mountset.Merge(discovered, append(explicit, o.extraMounts...))
	if fixed, err = withUploadsMount(fixed, o.uploadsDir); err != nil {
		return err
	}
	// The table serves the fixed mounts and, with --store and --uploads, the GitHub mounts
	// CreateMount made, read back from --store so they outlive a restart (agni issues 1735, 1759).
	cfg := mountset.Config{Fixed: fixed, UploadsMount: uploadsMount, GitHubAPI: o.githubAPI, GitHubRaw: o.githubRaw, Log: lines,
		S3Endpoint: o.s3Endpoint, GCSEndpoint: o.gcsEndpoint, GraphAPI: o.graphAPI, AzBlobEndpoint: o.azblobEndpoint, Limits: o.mountLimits, Grants: o.grants,
		WriteGrants: o.writeGrants}
	runtime := o.store != nil && o.uploadsDir != ""
	if runtime {
		cfg.Uploads, cfg.ConnectionsKey = o.uploadsDir, o.connectionsKey
		// One blob store serves the mounts and the stored designs: the folder's, or a bucket behind it
		// (agni issue 1730).
		if cfg.Blobs, err = o.store.UploadBlobs(life); err != nil {
			return err
		}
		// A SharePoint mount's Graph subscription is a record in --store (agni issue 1729).
		if cfg.Subscriptions, err = storeRecords(o.store, storeSubscriptionsDir); err != nil {
			return err
		}
		// Each write into a mount's source is an audit record in --store (agni issue 1910).
		if cfg.Writes, err = storeRecords(o.store, storeMountWritesDir); err != nil {
			return err
		}
		if cfg.Stores, err = o.store.TableStores(); err != nil {
			return err
		}
		if dir := o.store.Dir; dir != "" {
			cfg.Records = filepath.Join(dir, storeMountsDir)
			cfg.Connections = filepath.Join(dir, mountset.ConnectionsDir)
			cfg.UserTokens = filepath.Join(dir, mountset.UserTokensDir)
		}
		if o.githubSignIn != nil {
			cfg.GitHubApp = &oauth2.Config{ClientID: o.githubSignIn.clientID, ClientSecret: o.githubSignIn.clientSecret, Endpoint: authgate.GitHubEndpoint(o.githubAPI)}
		}
		// A server that signs no one in keeps every GitHub connection under one owner, so everyone
		// imports through the one a person connected (agni issue 2036).
		if o.auth == "" {
			cfg.AnonymousOwner = anonymousOwner
		}
	}
	table, err := mountset.Open(cfg)
	if err != nil {
		return err
	}
	// The server-wide datasheet services, --datasheets (agni issue 2523). Each answers one generation
	// call before the listener opens, so a wrong URL or a folder that does not load fails at startup by
	// name. None leaves specs nil, so the params RPC returns no joined specs and never an error.
	probe := context.Background()
	if cmd != nil && cmd.Context() != nil {
		probe = cmd.Context()
	}
	specs, corpus, err := flagDatasheets(probe, o.datasheets)
	if err != nil {
		return err
	}

	mux := http.NewServeMux()
	// Connect handlers register under their fully-qualified service path
	// (/agni.v1.webapi.WorkspaceService/). Static assets live under /static/, and the goapplib
	// page catches the rest at "/". The services are the transport-neutral service package
	// implementations, which internal/server wraps for Connect (C13).
	// With --auth, a design or file read through a connection opens only for a caller whose own
	// connection can read its source (agni issue 1728). Without it, every caller reads everything.
	var guard *service.AccessGuard
	if o.auth != "" {
		guard = service.NewAccessGuard(table, uploadsMount)
	}
	cache := service.NewDesignCache(o.designCache).WithBudget(o.designBytes).WithPinShares(o.pinShares).WithColdOpens(o.coldOpens)
	// One key numbers a design for --diagnostics and for the routing key every answer about it
	// carries, so a router in front of replicas sends its requests to one (agni issue 1827).
	keys := o.diagnostics.designKeys()
	// The server reads every design through the mount table as an fs.FS (agni issue 864).
	host := servedHost(table, guard)
	checkAnswer := func(fp []byte) (*formats.Touched, bool) {
		return formats.CheckFingerprint(host.Root(), fp)
	}
	// --answers-store keeps what the cache builds past a restart, and for every replica over the same
	// store (agni issue 2045). An entry names each file by its path in the served tree, and is checked
	// against what that path holds now.
	if o.answers != nil {
		if o.answersVersion == "" {
			lines.Printf("note: --answers-store keeps nothing, since this build names no version; build it with make agni")
		}
		cache.Persist(o.answers, checkAnswer, o.answersVersion)
	}
	// With --parts and no --answers-store, the cache keeps what it builds in a temp folder that a stop
	// removes, so it can drop the parsed board once the board's parts are written and restore it for
	// the next check rather than parse it again (agni issue 2297). Only this process reads the folder,
	// so a build with no version keeps entries there too.
	if o.answers == nil && o.parts {
		dir, err := os.MkdirTemp("", "agni-answers-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(dir)
		local, err := storeurl.OpenAnswers(cmd.Context(), "file:///"+filepath.ToSlash(dir))
		if err != nil {
			return err
		}
		version := o.answersVersion
		if version == "" {
			version = "this-process"
		}
		cache.Persist(local, checkAnswer, version)
	}
	loader := service.NewCachingLoader(host, cache).WithGuard(guard)
	// The board's parts live on disk beside --answers-store's answers, or in a temp folder, and
	// /parts/{hash} sends them as files (agni issue 2237).
	parts, closeParts, err := storeurl.OpenParts(cmd.Context(), o.partsURL, storeurl.WithEndpoints(o.s3Endpoint, o.gcsEndpoint), storeurl.WithAzBlobEndpoint(o.azblobEndpoint), storeurl.WithPartsCache(o.partsCache))
	if err != nil {
		return err
	}
	defer closeParts()
	// A part's fetch carries a token GetParts minted under this key. It comes from
	// --diagnostics-key-file's key, so replicas given one file accept each other's tokens (agni issue
	// 2247). With no file it lives as long as the process, and a restart sends a client back to
	// GetParts for fresh tokens.
	partTokenKey := keys.Derive("part tokens")
	if o.onParts != nil {
		o.onParts(parts)
	}
	// --otel exports what the diagnostics lines hold, and a span per request, over OTLP (agni issue
	// 2145). Its exporters stop once the last interval's lines are out.
	var exporter *otelexport.Exporter
	var observe func(feedback.IntervalLine, []feedback.DesignLine)
	var exported func()
	if o.otel || o.telemetry != "" {
		out := telemetry.Outlets{Push: o.otel}
		if o.telemetry != "" {
			// The tap listens apart from the API's mux, as --pprof does (agni issue 2352).
			out.Tap, out.TapInterval = telemetry.NewTap(), o.diagnostics.interval()
			bound, wait, err := telemetry.Serve(life, o.telemetry, out.Tap)
			if err != nil {
				return fmt.Errorf("--telemetry: %w", err)
			}
			spawn(func() {
				if err := wait(); err != nil {
					lines.Printf("--telemetry: %v", err)
				}
			})
			lines.Printf("OpenTelemetry tap at http://%s%s", bound, telemetry.TapPath)
			if o.onTelemetry != nil {
				o.onTelemetry(bound)
			}
		}
		// Each export names the role this process runs, so a dashboard splits ingest from serve.
		// telemetry.Start names the instance and the pod from the host (agni issue 2377).
		p, err := telemetry.Start(life, "agni-serve", version.Version(), out, attribute.String("agni.role", cmp.Or(o.role, roleBoth)))
		if err != nil {
			return fmt.Errorf("OpenTelemetry: %w", err)
		}
		e, err := otelexport.New(p.Meter, p.Tracer)
		if err != nil {
			return errors.Join(fmt.Errorf("OpenTelemetry: %w", err), p.Shutdown(context.Background()))
		}
		// A failed or slow request also goes out as a log record of fixed words (agni issue 2360).
		e.LogTo(p.Slog("agni-serve"), o.slowRequest)
		// From here each line also goes out as a log record, with its format and none of its
		// arguments (agni issue 2362).
		lines.export(p.Logger)
		exporter, observe = e, e.Observe
		exported = func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			if err := p.Shutdown(ctx); err != nil {
				lines.Printf("--otel: %v", err)
			}
		}
	}
	diag, err := o.diagnostics.start(life, spawn, cache, parts, cmd.OutOrStdout(), observe, exported)
	if err != nil {
		return err
	}
	// Tier-1 fallback, as in resolveWebDir. The flag wins OUTRIGHT. If an operator names renderers
	// with it, those are the whole set, and agni.yaml cannot widen it.
	if len(nativeTools) == 0 {
		nativeTools = envConfigNativeTools
	}
	enabledNative := map[string]bool{}
	for _, t := range nativeTools {
		enabledNative[t] = true
	}
	nativeR := &osNative{mounts: table, enabled: enabledNative, cache: native.NewCache(), guard: guard}
	// ProjectService (agni issue 170) resolves the project/design descriptors in the mounts and
	// needs no flag. A mount with no descriptors resolves to nothing, so one project's config never
	// reaches another project's design.
	//
	// Each mount becomes one tree in the filesystem-backed store. Only this line of the serve wiring
	// knows that projects live in directories, so swapping in another service.ProjectStore changes
	// this line alone.
	// A project beside a tier folder it doesn't list is noted in the log when first read (agni 1861).
	// The project store and MCP share one set of trees, so a mount's archives are kept once
	// (agni issue 1966).
	trees := liveTrees(table)
	projectStore := projects.NewFSStoreFunc(trees).OnUnlisted(func(u projects.Unlisted) {
		fmt.Fprintln(lines, u.Note(u.Descriptor.String()))
	})
	// One resolver for every rule-running surface. Per-design config reaches a run through this,
	// and the startup flags below are only the DEFAULT for a design with no project (agni issue 173).
	projectResolver := &service.ProjectResolver{Store: projectStore, Config: &osProjectConfig{mounts: table, served: true}, Guard: guard, Cache: loader.Cache(), DesignFilesMaxBytes: o.designFilesMax, Routing: keys}
	if diag != nil {
		diag.NamesSnapshots(projectResolver.SnapshotDesign)
	}
	if o.uploadMaxBytes > 0 {
		projectResolver.Uploads, projectResolver.UploadMaxBytes = uploadedHost, o.uploadMaxBytes
	}
	// --store keeps snapshot definitions across a restart (agni issues 1639, 1732). Without it they
	// live in memory, which still recovers a snapshot the registry evicted.
	if o.store != nil {
		recs, err := storeRecords(o.store, storeSnapshotsDir)
		if err != nil {
			return err
		}
		projectResolver.Snapshots = &osSnapshotStore{recs: recs}
	}
	// --conventions is the DEPLOYMENT default for this server's project (WS3-102). Its lexicon is
	// installed process-wide, at startup and never mutated after (C22). Its RULES join the catalog
	// inside serveRuleServices. A request that names its own conventions REPLACES both halves for
	// that request, with that lexicon travelling with the read (WS3-106, WS3-124).
	var conventionCfg *configpb.NamingConvention
	if conventions != "" {
		cfg, err := naming.Load(conventions)
		if err != nil {
			return err
		}
		if err := naming.ApplyLexicon(cfg); err != nil {
			return err
		}
		conventionCfg = cfg
	}
	// --store holds stored review runs, apart from the read-only design mounts. Without it, the
	// review resource methods report that they are not configured rather than discarding runs.
	var reviewStore service.ReviewStore
	if o.store != nil {
		recs, err := storeRecords(o.store, storeReviewsDir)
		if err != nil {
			return err
		}
		reviewStore = newReviewStore(recs)
	}
	// Marks are kept beside the review runs in --store (agni issue 2397), or in agni open's per-user
	// folder (agni issue 1594). Without either, every mark method answers FAILED_PRECONDITION.
	markStore, err := markStoreFor(o)
	if err != nil {
		return err
	}
	checkSvc, reviewSvc, specs, err := serveRuleServices(loader, reviewStore, specs, profilePath, conventionCfg, projectResolver, lines)
	if err != nil {
		return err
	}
	// The report the viewer downloads names the deployment's server (agni issue 1986).
	checkSvc.WithBrand(o.brand.name)
	// Every service that evaluates queries runs under the deployment's budget and reports what its
	// queries cost (agni issue 792). Without --query-budget nothing is enforced, and the log says so once.
	budget := o.budget
	budget.Log = lines.Printf
	if budget.Enforce <= 0 {
		budget.Log("note: no query budget is enforced; queries costing more than %d work units are logged with a suggested cap. Pass --query-budget N to enforce one.", budget.Warn)
	}
	// A request that lists or reads a design warms its browser-engine seed (agni issue 1572).
	workspace := service.NewWorkspaceService(osWorkspace(table)).WithDesignFiles(projectResolver, osFiles(table)).WithGuard(guard)
	if runtime {
		workspace.WithMountMaker(table)
	}
	// An App with no --github-allow signs no one in, so the mount form links nowhere (agni issue 2036).
	if o.githubSignIn != nil && len(o.githubSignIn.allow) > 0 && o.auth != "" {
		workspace.WithSignInURL(authgate.SignInPath)
	}
	features := []string{"grpc"}
	switch {
	case o.mcp == mcpHTTP && o.mcpAuth == mcpAuthOAuth:
		features = append(features, "mcp_oauth")
	case o.mcp == mcpHTTP:
		features = append(features, "mcp_open")
	}
	if o.auth != "" {
		// A caller on another machine has no business with the server's folder layout.
		workspace.WithHiddenRoots()
		features = append(features, "auth")
	}
	seedCache := newSeeds(workspace, table, wasmengine.StoreVersion).lendingBoards(loader)
	budgeted := connect.WithInterceptors(budget.Interceptor())
	// ReviewService (WS9-047) is the served `agni review`, built with the CheckService above from
	// one composed catalog. The wasm engine registers through the same server.API.
	projectSvc, designSvc, packSvc, err := storeServices(life, spawn, table, o.store, o.uploadsDir, table.Blobs(), projectStore, projectResolver, checkSvc, guard, lines)
	if err != nil {
		return err
	}
	designSvc.WithRouting(keys).WithImportLimits(o.importMaxFiles, o.importMaxBytes)
	if _, err := projectSvc.WithDefaultLibraries(libraryNames(o.defaultLibraries)); err != nil {
		return fmt.Errorf("--default-library: %w", err)
	}
	// The parts' brotli copies and the cached answers' go through one stage, so their encoders'
	// memory has one bound however many designs are being made into parts and answered at once (agni
	// issue 2258). At the default --part-copy-level both write brotli at one quality and window, so a
	// worker keeps one encoder. Another level gives the parts an encoder of their own (agni issue 2279).
	copies, copyEncoding := copyStage(o.compressWorkers, o.partCopyLevel)
	if o.onStage != nil {
		o.onStage(copies)
	}
	designView := service.NewDesignViewService(loader, nativeR, style, projectResolver).WithSpecs(specs).WithParts(parts).WithPartTokens(partTokenKey, partTokenTTL).ServeFromParts(o.parts).BuildsNoParts(o.role == roleServe).WithCompressStage(copies, copyEncoding)
	// With --parts, an open's read_board builds no model, since the viewer reads the board's parts
	// (agni issue 2297), and a check, a query or a review reads the board's parts too, never
	// restoring the parsed board (agni issue 2302).
	snapshots := checkSvc.Snapshots().ReadsBoardAsParts(o.parts)
	if o.parts && o.role != roleServe {
		// Ingesting a design prepares its parts, so the open that follows restores them rather than
		// waiting on their build (agni issue 2509). A serve replica builds none, so it skips this.
		snapshots.PreparesWith(designView.PrepareSnapshot)
	}
	// They place their answers on sheets from the sheets' index part too, never restoring the
	// drawing (agni issue 2334).
	var boardParts service.BoardPartsReader
	var sheetParts service.SheetPartsReader
	if o.parts {
		boardParts, sheetParts = designView, designView
	}
	checkSvc.WithBoardParts(boardParts).WithSheetParts(sheetParts)
	reviewSvc.WithBoardParts(boardParts).WithSheetParts(sheetParts)
	// With --answers-store or --parts, a design written to --store is prepared in the background:
	// ingested with its board, and made into parts, or its board packed without --parts, so the cache
	// and the stores hold its answers before anyone opens it (agni issues 2045 and 2240). Every write
	// reaches the catalog, so the one hook hears them all.
	// Each preparation is an operation, kept in --store so any replica answers for it, or in memory
	// without one (agni issue 2318).
	var ops service.OperationStore = service.NewMemoryOperations()
	if o.store != nil {
		recs, err := storeRecords(o.store, storeOperationsDir)
		if err != nil {
			return err
		}
		ops = service.OperationsIn(storeurl.ServiceRecords{Store: recs})
	}
	operationSvc := service.NewOperationService(ops)
	spawn(func() { expireOperations(life, ops, lines) })
	if o.parts && o.role != roleServe {
		// A serve replica passes PrepareSnapshot on to this role, which ingests the definition and
		// makes its parts in the background (agni issue 2628).
		snapshots.PreparesOnRequest(life, ops, budget.Log)
	}
	// A serve replica that can pass PrepareSnapshot on to ingest says so, and a viewer then offers to
	// prepare a view nobody prepared (agni issue 2628). Every other role builds parts as it reads.
	if o.role == roleServe && o.ingestURL != "" {
		features = append(features, "prepare_on_demand")
	}
	var prep *service.Preparer
	if (o.answers != nil || o.parts) && o.role != roleServe {
		prep = service.NewPreparer(life, snapshots, designView, cache, budget.Log).WithOperations(ops)
		defer prep.Close()
		designSvc.OnChange(prep.Arrived).WithOperationOf(prep.OperationOf)
	}
	// Each prepared design's datasheet work list sits in --store, so every replica and role lists
	// it, or in memory without one (agni issue 2578).
	work := service.NewMemoryDatasheetWork()
	if o.store != nil {
		recs, err := storeRecords(o.store, service.DatasheetWorkKind)
		if err != nil {
			return err
		}
		work = service.DatasheetWorkIn(storeurl.ServiceRecords{Store: recs})
	}
	designSvc.WithDatasheetWork(work, specs)
	if prep != nil {
		prep.WithDatasheetWork(work, reviewSvc.DatasheetWork, designSvc.Stored)
	}
	var manifests service.ManifestStore
	if o.parts {
		manifests = service.NewMemoryManifests()
		if o.answers != nil {
			manifests = service.ManifestsIn(o.answers)
		}
		if o.wrapManifests != nil {
			manifests = o.wrapManifests(manifests)
		}
		designSvc.WithPartsManifests(manifests, prep.Wait, o.prepareWait).WithPartLinks(designView.PartTokens)
		designView.WithManifests(manifests, designSvc.Stored)
	}
	// A role that writes sweeps the records board keys keep once their design is gone (agni issue
	// 2395). The serve role leaves it to that role, as it does the parts sweep.
	if o.role != roleServe && projectResolver.Snapshots != nil && projectResolver.Snapshots.Persistent() {
		stored := func(ctx context.Context, name string) (bool, error) {
			_, _, err := designSvc.Stored(ctx, name)
			if errors.Is(err, service.ErrNotFound) {
				return false, nil
			}
			return err == nil, err
		}
		spawn(func() { sweepKeySnapshots(life, projectResolver.Snapshots, stored, lines) })
	}
	// The serve role reads the manifests ingest writes, and leaves the sweep and the backfill to it.
	if o.parts && prep != nil {
		prep.WithManifests(manifests, designSvc.Stored)
		// Parts no manifest names go once they are older than partsGrace, such as an earlier
		// version's (agni issue 2240).
		// Parts a pushed datasheet keeps are named by its blob references in --store (agni issue 2577).
		refs, err := blobRefsIn(o.store)
		if err != nil {
			return err
		}
		referrers := partsReferrers(manifests, designSvc.DesignNames, parts, refs)
		spawn(func() { sweepParts(life, parts, referrers, lines) })
		// A design stored before parts existed, or packed by an earlier version, is prepared now,
		// rather than packed on each open and swept each day (agni issue 2274). With manifests kept
		// in memory alone every design would qualify on every start, so that server opens on demand.
		if o.answers != nil && o.store != nil {
			leases, err := storeRecords(o.store, storeLeasesDir)
			if err != nil {
				return err
			}
			lease := records.NewLease(leases, backfillLeaseKey, records.Holder(), backfillLeaseTTL)
			spawn(func() { backfillParts(life, prep, designSvc.DesignNames, lease, lines, o.backfilled) })
		}
		// A design reads under its libraries and its project's rule sets, so a write to one of those
		// can leave its parts made under others, which a serve replica refuses (agni issue 2476).
		if packSvc.writes != nil {
			spawn(func() { recheckParts(life, prep, designSvc.DesignNames, packSvc.writes, lines) })
			// A datasheet service a person publishes to moves too, and a board's class layer follows
			// it (agni issue 2501).
			for _, c := range corpus {
				spawn(func() { watchCorpus(life, c, paramsMaxAge, packSvc.writes, lines) })
			}
		}
	}
	if o.prepared != nil {
		o.prepared(cache, prep)
	}
	connSvc := service.NewConnectionService(table.Connections(), table.MountsUsing).WithUserTokens(table).WithBaseURL(o.githubAPI)
	var boot *bootstrapper
	if runtime {
		// An artifact links to a mount, and a mount with artifacts linked to it isn't deleted under
		// them (agni issue 1723).
		designSvc.WithLinks(table.Readers, uploadsMount).WithSourceChanges(table.MountsOf)
		// An import reads a repo through the caller's own GitHub connection, and a page that has
		// none connects one at authgate.ConnectPath (agni issue 2036).
		connectURL := ""
		if o.githubSignIn != nil {
			connectURL = authgate.ConnectPath
		}
		designSvc.WithImports(table, connectURL)
		// A library or a rule set links to a project folder in a mount the same way (agni issues 1801,
		// 2451).
		packSvc.WithLinks(table.Readers, uploadsMount, table, table.MountsOf)
		workspace.WithLinkedArtifacts(func(ctx context.Context, mount string) ([]string, error) {
			arts, err := designSvc.LinkedTo(ctx, mount)
			if err != nil {
				return nil, err
			}
			packs, err := packSvc.LinkedTo(ctx, mount)
			return append(arts, packs...), err
		})
		// People publish into a mount's source through agni when a write grant names them (agni
		// issue 1910). The designs, libraries and rule sets that follow the folder then move, as a change notice
		// would move them.
		workspace.WithMountWriter(table, func(ctx context.Context, changed string) ([]string, error) {
			c := mounts.Change{Source: changed, Default: true}
			if _, err := packSvc.SourceChanged(ctx, c); err != nil {
				lines.Printf("a write into %s: moving libraries and rule sets: %v", changed, err)
			}
			moves, err := designSvc.SourceChanged(ctx, c)
			var names []string
			for _, m := range moves {
				names = append(names, m.Design)
			}
			return names, err
		})
		// A push or a poll moves the designs, libraries and rule sets that follow a branch or a folder
		// (agni issues 1726, 1801).
		f := &follower{designs: designSvc, packs: packSvc, life: life, log: lines, ingest: o.ingest, mountsOf: table.MountsOf}
		// Replicas sharing a store take turns through leases in it, so one of them polls and one
		// renews the Graph subscriptions (agni issue 1827).
		leases, err := storeRecords(o.store, storeLeasesDir)
		if err != nil {
			return err
		}
		holder := records.Holder()
		if o.poll > 0 {
			f.lease = records.NewLease(leases, "poll", holder, pollLeaseTerm(o.poll))
		}
		renewLease := records.NewLease(leases, "graph-renew", holder, 3*renewEvery)
		// Ending life stops the poll loop and tells a running move to stop. The server then waits
		// for them, so a store write never outlives it (agni issue 1867).
		defer func() {
			stop()
			f.wg.Wait()
		}()
		if len(o.webhookSecret) > 0 {
			mux.Handle("POST "+githubHookPath, f.githubHook(o.webhookSecret))
		}
		if len(o.azureEventSecret) > 0 {
			h := f.azureHook(o.azureEventSecret)
			mux.Handle("POST "+azureHookPath, h)
			mux.Handle("OPTIONS "+azureHookPath, h)
		}
		if len(o.graphState) > 0 {
			mux.Handle("POST "+graphHookPath, f.graphHook(o.graphState))
			spawn(func() { renewSubscriptions(life, table, o.graphState, renewLease, lines) })
		}
		if len(o.webhookSecret) > 0 || len(o.graphState) > 0 {
			workspace.WithWebhooks(table, service.WebhookSecrets{GitHub: o.webhookSecret, Graph: o.graphState})
		}
		if o.follow != nil {
			o.follow(f)
		}
		if o.poll > 0 {
			f.poll(o.poll)
		}
		if o.bootstrap != nil {
			boot = &bootstrapper{
				b:    service.Bootstrap{Connections: connSvc, Workspace: workspace, Libraries: packSvc.libraries, RuleSets: packSvc.ruleSets, Designs: designSvc, Projects: projectSvc},
				plan: o.bootstrap, lock: &f.mu, log: lines,
			}
			// A bootstrap may make the mount an --ingest-mount names, so the first ingest waits for it.
			spawn(func() { boot.run(life); ingestAtStart(f) })
		} else {
			spawn(func() { ingestAtStart(f) })
		}
	}
	// Pack drafts are kept in --store beside the packs, or in memory without one, and a Try reads the
	// stored designs that attach the pack as an operation (agni issue 2422).
	var drafts service.DraftStore
	if o.store != nil {
		recs, err := storeRecords(o.store, storeDraftsDir)
		if err != nil {
			return err
		}
		drafts = service.DraftsIn(storeurl.ServiceRecords{Store: recs})
	}
	librarySvc, ruleSetSvc := service.NewLibraryService(packSvc.libraries), service.NewRuleSetService(packSvc.ruleSets)
	draftSvc := service.NewPackDraftService(drafts, librarySvc, ruleSetSvc).
		WithTry(life, service.NewPropertyService(checkSvc), designSvc, snapshots, ops)
	// Symbol packs and modules write through drafts of their own (agni issue 2644).
	symbolPackSvc := service.NewSymbolPackService(packSvc.symbolPacks, draftSvc)
	moduleSvc := service.NewModuleService(packSvc.modules, draftSvc)
	// So do lexicons, BOM mappings and part lists (agni issue 2677).
	bomMappingSvc := service.NewBomMappingService(packSvc.bomMappings, draftSvc)
	partListSvc := service.NewPartListService(packSvc.partLists, draftSvc)
	answerCache := server.NewAnswerCache(copies)
	if o.onCaches != nil {
		o.onCaches(cache, answerCache)
	}
	api := server.API{
		AnswerCache:  answerCache,
		PartTokenKey: partTokenKey,
		Workspace:    workspace,
		Project:      projectSvc,
		Design:       designSvc,
		Library:      librarySvc,
		RuleSet:      ruleSetSvc,
		PackDraft:    draftSvc,
		SymbolPack:   symbolPackSvc,
		Module:       moduleSvc,
		BomMapping:   bomMappingSvc,
		PartList:     partListSvc,
		Lexicons:     packSvc.lexicons,
		// A private source is read through a connection the server keeps (agni issue 1724).
		Connection: connSvc,
		Snapshot:   snapshots,
		Operation:  operationSvc,
		DesignView: designView,
		Check:      checkSvc,
		Diff:       service.NewDiffService(loader, projectResolver).WithSheetParts(sheetParts),
		Query:      service.NewQueryService(loader, specs, projectResolver).WithBoardParts(boardParts).WithSheetParts(sheetParts),
		Review:     reviewSvc,
		Mark:       service.NewMarkService(checkSvc, markStore),
		Timing:     server.Timing{Slow: o.slowRequest, Log: budget.Log, Diagnostics: diag, OnRequest: onRequest(exporter)},
		Hooks:      seedHooks(seedCache, !o.noWarmSeeds),
		// The listener speaks gRPC beside Connect (newHTTPServer, agni issue 1626).
		// The designs page reads the design features to say what it cannot do up front (agni issue
		// 2202).
		Info: &service.ServerInfoService{Version: version.Version(), Features: append(features, designSvc.Features()...), Projects: projectResolver, Brand: o.brand.name},
	}
	apiPaths := api.Register(mux, budgeted)
	if o.listener == nil && o.mcp != mcpStdio {
		ln, err := bindFreePort(addr)
		if err != nil {
			return err
		}
		if ln != nil {
			o.listener, addr = ln, ln.Addr().String()
		}
	}
	if o.listener != nil {
		// A listener handed in, as a test does, is where the server is.
		addr = o.listener.Addr().String()
	}
	urls := serveURLs(addr, lanIPs)
	if o.tlsCert != "" {
		for i, u := range urls {
			urls[i] = "https://" + strings.TrimPrefix(u, "http://")
		}
	}
	if o.mcp != "" {
		// The tools name designs by path, so they list the designs the mounted folders declare too.
		mcpOpts := mcpserver.Options{Version: version.Version(), Budget: budget.Enforce, Folders: projects.NewMountedDesignsFunc(trees), Guard: guard, SignedIn: o.auth != "" && o.mcp == mcpHTTP}
		switch {
		case o.mcp == mcpStdio && o.mcpLinks != "":
			mcpOpts.URLBase = o.mcpLinks
		case o.mcp == mcpStdio:
			mcpOpts.NoLinks = "agni mcp was started without --server naming a running agni serve to link to"
		case assets.viewer:
			mcpOpts.URLBase = mcpLinkBase(o.publicURL, urls[0])
		default:
			mcpOpts.NoLinks = "this server serves the API without the viewer"
		}
		mcpSrv, err := mcpserver.New(api, mcpOpts)
		if err != nil {
			return err
		}
		if o.mcp == mcpStdio {
			// The command's own streams, so a test can pipe a client in.
			return mcpSrv.RunIO(cmd.Context(), cmd.InOrStdin(), cmd.OutOrStdout())
		}
		if o.viewerRooms {
			if !assets.viewer {
				return fmt.Errorf("--viewer-rooms needs the viewer, and this server serves the API without it")
			}
			vr, err := serveViewerRooms(mux, mcpSrv, projectResolver, urls, connect.WithInterceptors(api.Timing.Interceptor()))
			if err != nil {
				return err
			}
			defer vr.Close()
		}
		var mcpHandler http.Handler = mcpserver.HTTPHandler(mcpSrv, "/mcp")
		if o.mcpAuth == mcpAuthNone {
			mcpHandler = openMCP(mcpHandler, o.mcpNets, o.trustedProxies, o.auth != "")
		}
		mux.Handle("/mcp", mcpHandler)
	}
	if assets.viewer {
		mux.Handle("/static/", http.StripPrefix("/static/", staticHandler(filepath.Join(dir, "static"))))
	}
	// The rule-doc explainer diagrams (WS3-025) are served read-only, images only and from the embed
	// FS only, so the rules/expectations panels resolve their relative image refs (WS9-030). Each card
	// family keeps its docs in its own embed FS (WS3-093, agni issue 75), and all four share one
	// route, so firstImageHandler tries each in turn. catalogdocs refuses an image name two families
	// both ship, since only the first would ever be served.
	mux.Handle("/rule-docs/", http.StripPrefix("/rule-docs/", ruleDocImages()))
	// The per-relation fact-doc cards (WS14-005), read-only and image-only like the rule docs, so
	// the query panel resolves a relation Detail's image refs.
	mux.Handle("/relation-docs/", http.StripPrefix("/relation-docs/", relations.RelationDocImageHandler()))
	mux.Handle("GET /healthz", healthHandler())
	mux.Handle("GET "+authgate.BrandLogoPath, o.brand.logoHandler())
	ready := boot.readyHandler()
	if o.role == roleServe && manifests != nil {
		// A serve pod takes traffic once every stored design is prepared for this build, or
		// --ready-wait has passed (agni issue 2373).
		ready = watchParts(life, spawn, manifests, designSvc.DesignNames, designSvc.Stored, o.readyWait, o.readyEvery, cmp.Or(o.answersVersion, version.Version()), lines).handler(ready)
	}
	mux.Handle("GET /readyz", ready)
	// A design's files, read-only, for a page analysing it in the browser (agni issue 853). The
	// API already serves everything in a mount through its answers, so this exposes no file a client
	// could not reach before; ListDesignFiles says which ones a design needs.
	mux.Handle("GET /raw/", rawFileHandler(table, guard))
	// A design's store as a browser worker would write it, so a first visit restores the parsed
	// board rather than parsing it in the page (agni issue 1525).
	mux.Handle("GET /seed/", seedCache)
	// A datasheet folder's corpus as its service lists it, for a page analysing a design in the
	// browser, where no agnids runs (agni issue 2542).
	mux.Handle("GET "+specsPrefix, specsHandler(table, guard, datasheetPool().Snapshot))
	// A datasheet service a project names by URL, relayed with the server's token for the same page
	// (agni issue 2684). It dials only a URL the named project's config names.
	mux.Handle(specsRelayPattern, specsRelayHandler(projectStore, guard, datasheetPool().Snapshot))
	switch {
	case !assets.viewer:
		mux.Handle("/", apiOnlyHandler(apiPaths))
		lines.Printf("note: no web dir was named and there is no ./%s here, so this serves the API without the viewer. Point --web-dir, web_dir in an agni.yaml, or %s at a built web/ directory for the viewer. %s.", defaultWebDir, envWebDir, assets.why)
	default:
		registerPages(newPageApp(dir, &serveApp{mounts: table, datasheetsURL: workbenchBase(o.datasheetsURL), engine: o.engine, wasmMaxBytes: o.wasmMaxBytes, embedOrigins: o.embedOrigins, viewerRooms: o.viewerRooms, boardLayers: o.boardLayers, designs: projectResolver.Designs, brand: o.brand, designKey: pageDesignKeys(projectResolver, keys), servesOnlyPrepared: o.role == roleServe}), mux)
	}

	// The GitHub App connects GitHub for an import, for a person who signed in any way, or for
	// everyone on a server that signs no one in (agni issue 2036).
	if o.githubSignIn != nil && runtime {
		pub := o.publicURL
		if pub == "" {
			pub = strings.TrimSuffix(urls[0], "/")
		}
		connect, err := authgate.GitHubConnect{
			ClientID: o.githubSignIn.clientID, ClientSecret: o.githubSignIn.clientSecret, API: o.githubAPI, PublicURL: pub,
			HTTPS: o.trustedProxies.IsHTTPS,
			Save: func(ctx context.Context, login string, tok *oauth2.Token) error {
				_, err := table.SaveConnected(ctx, login, tok)
				return err
			},
		}.Handler()
		if err != nil {
			return err
		}
		mux.Handle(authgate.ConnectPath, connect)
		mux.Handle(authgate.ConnectPath+"/callback", connect)
	}
	var handler http.Handler = mux
	if o.role == roleServe {
		var ingest *url.URL
		if o.ingestURL != "" {
			if ingest, err = url.Parse(o.ingestURL); err != nil || ingest.Scheme == "" || ingest.Host == "" {
				return fmt.Errorf("--ingest-url %q: want the ingest role's address, such as http://agni-ingest:80", o.ingestURL)
			}
		}
		handler = server.ServeOnly(mux, ingest)
	}
	if o.auth != "" {
		tokens, err := o.store.Tokens()
		if err != nil {
			return err
		}
		gate := authgate.New(tokens, o.trustedProxies).WithBrand(o.brand.gate())
		if o.store != nil {
			// A sign-in agni login starts on one replica finishes on any other (agni issue 1827).
			devices, err := storeRecords(o.store, storeDevicesDir)
			if err != nil {
				return err
			}
			gate = gate.WithDevices(authgate.StoreDevices(devices))
		}
		spawn(func() { pruneTokens(life, tokens, lines) })
		if gs := o.githubSignIn; gs != nil && len(gs.allow) > 0 {
			pub := o.publicURL
			if pub == "" {
				pub = strings.TrimSuffix(urls[0], "/")
			}
			gate, err = gate.WithGitHub(authgate.GitHub{
				ClientID: gs.clientID, ClientSecret: gs.clientSecret, API: o.githubAPI, PublicURL: pub, Allow: gs.allow, GrantOrgs: authgate.GrantOrgs(grants.Patterns(o.grants)),
				Save: func(ctx context.Context, subject, login string, tok *oauth2.Token) error {
					_, err := table.SaveSignedIn(ctx, subject, login, tok)
					return err
				},
			})
			if err != nil {
				return err
			}
		}
		if oi := o.oidcSignIn; oi != nil {
			pub := o.publicURL
			if pub == "" {
				pub = strings.TrimSuffix(urls[0], "/")
			}
			gate, err = gate.WithOIDC(life, authgate.OIDC{
				Issuer: oi.issuer, ClientID: oi.clientID, ClientSecret: oi.clientSecret, PublicURL: pub, Allow: oi.allow, Label: oi.label,
				AllowUnverifiedEmail: oi.allowUnverifiedEmail,
			})
			if err != nil {
				return err
			}
		}
		if o.localAccounts {
			accts, err := o.store.Accounts()
			if err != nil {
				return err
			}
			if gate, err = gate.WithLocalAccounts(authgate.LocalAccounts{Store: accts}); err != nil {
				return err
			}
		}
		if o.viewerRooms {
			gate = gate.WithOwnAuth(relayPath)
		}
		if o.mcp == mcpHTTP && o.mcpAuth == mcpAuthNone {
			// An open /mcp checks its own callers' networks, and acts as openMCPCaller (agni issue 2273).
			gate = gate.WithOwnAuth("/mcp")
		}
		if o.mcp == mcpHTTP && o.mcpAuth == mcpAuthOAuth {
			// An MCP client finds where to sign in from /mcp's refusal (agni issue 2271).
			pub := o.publicURL
			if pub == "" {
				pub = strings.TrimSuffix(urls[0], "/")
			}
			// agni is /mcp's authorization server (agni issue 2272): a client registers itself, sends
			// the person through agni's own sign-in, and gets a token for /mcp alone. Its tokens are
			// signed under a key from --diagnostics-key-file, so every replica given one takes them.
			stores, err := o.store.MCPAuth()
			if err != nil {
				return err
			}
			as, err := mcpauth.New(mcpauth.Config{
				PublicURL: pub, Resource: pub + "/mcp", SigningKey: keys.Derive("mcp tokens"), Stores: stores,
				SignedIn: gate.SignedIn, LoginPath: "/signin", HTTPS: o.trustedProxies.IsHTTPS,
			})
			if err != nil {
				return err
			}
			as.Mount(mux)
			gate = gate.WithOwnAuth(as.Paths()...).WithResource(authgate.Resource{Path: "/mcp", PublicURL: pub, Tokens: as.Validator(), Revoked: as.Revoked()})
		}
		handler = gate.Wrap(handler)
	}
	srv := newHTTPServer(addr, requestQoS(handler))
	if o.banner != nil {
		o.banner(urls, len(table.List()))
	} else {
		what := dir
		if !assets.viewer {
			what = "the API"
		}
		fmt.Fprintf(os.Stderr, "serving %s at %s with %d mount(s) (Ctrl-C to stop)\n", what, urls[0], len(table.List()))
		for _, u := range urls[1:] {
			if o.auth == "" {
				fmt.Fprintf(os.Stderr, "  on this network: %s (all interfaces, no auth)\n", u)
			} else {
				fmt.Fprintf(os.Stderr, "  on this network: %s (all interfaces, tokens from agni token create)\n", u)
			}
		}
		if o.mcp == mcpHTTP {
			who := "MCP clients sign in through this server"
			switch {
			case o.mcpAuth == mcpAuthNone && len(o.mcpNets) > 0:
				who = fmt.Sprintf("open, with no sign-in, to %v", o.mcpNets)
			case o.mcpAuth == mcpAuthNone:
				who = "open, with no sign-in"
			}
			fmt.Fprintf(os.Stderr, "  MCP: %smcp (streamable HTTP; localhost origins only; %s)\n", urls[0], who)
		}
		if o.viewerRooms {
			fmt.Fprintf(os.Stderr, "  viewer rooms: %srelay/ (an agent drives a tab once its reader turns on \"Let agents drive this tab\")\n", urls[0])
		}
	}
	if o.auth != "" && o.tlsCert == "" {
		if len(o.trustedProxies) > 0 {
			fmt.Fprintf(os.Stderr, "note: --auth serves plain HTTP, and --trusted-proxy %s ends TLS in front of it; keep anything else off this port\n", proxyList(o.trustedProxies))
		} else {
			fmt.Fprintf(os.Stderr, "warning: --auth without --tls-cert sends tokens in the clear; this is safe on localhost only\n")
		}
	}
	return skhttp.ListenAndServeGraceful(srv, gracefulOptions(o)...)
}

// gracefulOptions are how the server listens and stops: on o's listener, until o.stop ends or a
// SIGINT or SIGTERM comes, with o's TLS. On a stop it drains what is in flight first (agni issue
// 2373 found a stopping pod cancelling them).
func gracefulOptions(o viewerOpts) []skhttp.GracefulOption {
	listen := []skhttp.GracefulOption{
		skhttp.WithCancelRequests(false),
		skhttp.WithDrainTimeout(drainTimeout),
	}
	if o.listener != nil {
		listen = append(listen, skhttp.WithListener(o.listener))
	}
	if o.stop != nil {
		listen = append(listen, skhttp.WithContext(o.stop))
	}
	if o.tlsCert != "" {
		// HTTP/2 comes over ALPN, so a gRPC client reaches the server over TLS too.
		listen = append(listen, skhttp.WithTLS(o.tlsCert, o.tlsKey))
	}
	return listen
}

// drainTimeout bounds how long a stopping server lets its in-flight requests finish. A request
// still running then, such as a WaitOperation held open on a preparation, is cut off. It sits under
// Kubernetes' default 30 seconds between SIGTERM and SIGKILL.
const drainTimeout = 25 * time.Second

// newHTTPServer is the server `agni serve` and `agni open` run. It speaks HTTP/1.1 and HTTP/2,
// cleartext HTTP/2 included, so one port answers all three protocols the API's handlers speak:
// Connect for the viewer and the Python client, gRPC for a client built with tonic, grpc-java or
// gRPC's C++ library, and gRPC-Web (agni issue 1626). A gRPC client on a plain socket speaks HTTP/2
// from its first byte, which an HTTP/1.1-only server refuses. A client that never finishes its
// headers holds a connection open, so headers get a deadline.
func newHTTPServer(addr string, h http.Handler) *http.Server {
	var protocols http.Protocols
	protocols.SetHTTP1(true)
	protocols.SetHTTP2(true)
	protocols.SetUnencryptedHTTP2(true)
	return &http.Server{Addr: addr, Handler: h, ReadHeaderTimeout: 10 * time.Second, Protocols: &protocols}
}

// uploadsMount is the mount name --uploads' design views serve under.
const uploadsMount = "uploads"

// The folders inside --store. Each holds one kind of record, and none holds a file's bytes.
const (
	storeDesignsDir  = "designs"
	storeProjectsDir = "projects"
	// storeSeriesDir holds the stored series (agni issue 2429).
	storeSeriesDir    = "series"
	storeSnapshotsDir = "snapshots"
	// storeOperationsDir holds the server's operations (agni issue 2318).
	storeOperationsDir = "operations"
	// storeLibrariesDir and storeRuleSetsDir hold the libraries and rule sets (agni issue 2451).
	storeLibrariesDir = "libraries"
	storeRuleSetsDir  = "rulesets"
	// storeSymbolPacksDir and storeModulesDir keep symbol packs and modules (agni issue 2644).
	storeSymbolPacksDir = "symbolpacks"
	storeModulesDir     = "modules"
	// storeLexiconsDir, storeBomMappingsDir and storePartListsDir keep lexicons, BOM mappings and
	// part lists (agni issue 2677).
	storeLexiconsDir    = "lexicons"
	storeBomMappingsDir = "bommappings"
	storePartListsDir   = "partlists"
	// storeDraftsDir holds the pack drafts, each under its pack's name (agni issue 2422).
	storeDraftsDir  = "drafts"
	storeReportsDir = "reports"
	storeReviewsDir = "reviews"
	storeMountsDir  = mountset.RecordsDir
	// storeDevicesDir holds the device sign-ins agni login has started and not finished.
	storeDevicesDir = "signins/devices"
	// storeLeasesDir holds the leases replicas take turns through, such as the poll's.
	storeLeasesDir = "leases"
	// storeSubscriptionsDir holds one record per SharePoint mount's Graph subscription (agni issue
	// 1729).
	storeSubscriptionsDir = "subscriptions"
	// storeMountWritesDir holds the audit record of each write into a mount, under the mount's name
	// (agni issue 1910).
	storeMountWritesDir = "mount-writes"
)

// hookSecrets resolves the secrets each change hook checks a delivery against: --github-webhook-secret,
// --msgraph-client-state and --azure-event-secret. Each is read on its own, and an empty ref leaves
// its hook unserved (agni issue 2005).
func hookSecrets(github, graph, azure string) (gh, gr, az []byte, err error) {
	out := make([][]byte, 3)
	for i, f := range []struct{ flag, ref string }{{"--github-webhook-secret", github}, {"--msgraph-client-state", graph}, {"--azure-event-secret", azure}} {
		if f.ref == "" {
			continue
		}
		if out[i], err = secretFlag(f.flag, f.ref); err != nil {
			return nil, nil, nil, err
		}
	}
	return out[0], out[1], out[2], nil
}

// withUploadsMount adds --uploads' design views as the mount "uploads", creating the folder (agni
// issue 1739). A mount already named "uploads" is refused, since the two would answer one name. An
// empty dir adds nothing.
func withUploadsMount(ms []mounts.Mount, dir string) ([]mounts.Mount, error) {
	if dir == "" {
		return ms, nil
	}
	for _, m := range ms {
		if m.Name == uploadsMount {
			return nil, fmt.Errorf("--uploads serves as the mount %q, and a mount of that name is already declared at %s", uploadsMount, m.Source)
		}
	}
	views := projects.ViewsRoot(dir)
	if err := os.MkdirAll(views, 0o750); err != nil {
		return nil, fmt.Errorf("--uploads %q: %w", dir, err)
	}
	return append(ms, mountset.Folder(uploadsMount, views)), nil
}

// projectTrees maps the configured mounts onto the filesystem-backed project store's trees. It is
// all of the OS adapter for projects. Each mount gets one os.DirFS, which makes containment
// structural, since an fs.FS has no parent to climb into. An archive in a mount reads as its folder,
// so a design.yaml inside one declares its design (agni issue 1591).
func projectTrees(ms []mounts.Mount) []projects.Tree {
	out := make([]projects.Tree, 0, len(ms))
	for _, m := range ms {
		out = append(out, projects.Tree{Mount: m.Name, FS: archivefs.Expand(os.DirFS(m.Source))})
	}
	return out
}

// liveTrees returns the project trees of the mounts t serves now. A tree is kept while its mount's
// root is unchanged, so an archive in it is not opened again on every read.
func liveTrees(t *mountset.Table) func() []projects.Tree {
	var mu sync.Mutex
	byRoot := map[string]projects.Tree{}
	return func() []projects.Tree {
		ms := t.List()
		mu.Lock()
		defer mu.Unlock()
		out := make([]projects.Tree, 0, len(ms))
		next := make(map[string]projects.Tree, len(ms))
		for _, m := range ms {
			// A lazy mount is walked through its tree, and its archives are not opened as folders,
			// since telling an archive from a file would fetch each one (agni issue 1877).
			lazy := mountset.Lazy(m)
			root := t.Root(m)
			if root == "" && !lazy {
				continue
			}
			key := m.Name + "\x00" + root + "\x00" + m.Version
			tr, ok := byRoot[key]
			if !ok && lazy {
				tr = projects.Tree{Mount: m.Name, FS: t.FS(m)}
			} else if !ok {
				tr = projects.Tree{Mount: m.Name, FS: archivefs.Expand(os.DirFS(root))}
			}
			next[key] = tr
			out = append(out, tr)
		}
		byRoot = next
		return out
	}
}

// serveLoader is the intersection of what the two rule-running services need. The engine facade
// names it once, because an embedder building the same pair needs it too.
type serveLoader = agni.RuleLoader

// serveRuleServices builds the two services that RUN rules from one composed catalog: the
// CheckService behind the check panel and ListRules, and the ReviewService behind the review resources.
//
// Both come from one catalog because every overlay knob is config for the whole server. If a rule
// were missing from the check panel's catalog, it would look like a rule that ran and found nothing
// (WS3-109). The function returns the services rather than the catalog. A caller never holds the
// catalog, so it cannot hand the two surfaces different ones. It also returns specs as the engine
// wraps it to ask for the catalog's datasheet symbols, for the query service, so a query resolves
// what a check would (agni issue 1207).
//
// conventions may be the zero Config, which contributes nothing. Its lexicon is NOT applied here.
// Installing a lexicon is process-global and happens once at startup. Tests call this function, so
// installing it here would leak one test's vocabulary into the next.
func serveRuleServices(loader serveLoader, store service.ReviewStore, specs param.ParamProvider, profilePath string, conventions *configpb.NamingConvention, projects *service.ProjectResolver, notes io.Writer) (*service.CheckService, *service.ReviewService, param.ParamProvider, error) {
	overlay, err := loadOverlayProfiles(profilePath)
	if err != nil {
		return nil, nil, nil, err
	}
	var extra []check.RuleSource
	if len(conventions.GetRules()) > 0 {
		src, err := naming.Source(conventions)
		if err != nil {
			return nil, nil, nil, err
		}
		extra = append(extra, src)
	}
	e, err := newEngine(overlay, extra, agni.WithProjectResolver(projects))
	if err != nil {
		return nil, nil, nil, err
	}
	if notes != nil {
		noteSupersededRules(notes, e.Catalog())
		for _, w := range e.Warnings() {
			fmt.Fprintln(notes, "note:", w)
		}
	}
	checkSvc, reviewSvc := e.RuleServices(agni.RuleServiceDeps{
		Loader:         loader,
		ReviewStore:    store,
		Specs:          specs,
		BaseConvention: conventions.GetName(),
	})
	return checkSvc, reviewSvc, e.AskingSpecs(specs), nil
}

// serveURLs turns a listen address into URLs a human can click. The default ":8080" alone would
// print as "http://:8080/", which no browser opens.
//
// An empty, "0.0.0.0", or "::" host is the WILDCARD, reachable on every interface. The first entry
// returned is the address to click on this machine, and any others are LAN addresses. Those are
// printed because this server has no authentication, so a wildcard bind exposes the mounted design
// folders to anything that can route here. Bind 127.0.0.1 to remove that.
//
// Only IPv4 is enumerated, because a link-local IPv6 address needs a zone suffix to be usable.
//
// ips is a parameter so tests do not depend on the host's interfaces; production passes lanIPs.
func serveURLs(addr string, ips func() []string) []string {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		// Not host:port. Nothing to shape, so echo it rather than guess at it.
		return []string{"http://" + addr + "/"}
	}
	if host != "" && host != "0.0.0.0" && host != "::" {
		return []string{hostURL(host, port)}
	}
	out := []string{hostURL("localhost", port)}
	for _, ip := range ips() {
		out = append(out, hostURL(ip, port))
	}
	return out
}

// hostURL joins a host and port into a URL. JoinHostPort already brackets an IPv6 literal, so do
// not bracket it here too.
func hostURL(host, port string) string {
	return "http://" + net.JoinHostPort(host, port) + "/"
}

// lanIPs reports this host's non-loopback IPv4 addresses, for the wildcard case in serveURLs. An
// interface that is down or has no usable address contributes nothing, and an enumeration error
// yields no addresses rather than an error, since this only decorates a startup line.
//
// Inside a container it reports nothing. A container interface address (172.17.0.2 and the like)
// is reachable only from the container network, and the published HOST port lives in the runtime
// where the process cannot see it. The operator set that port with `docker run -p` and knows it.
func lanIPs() []string {
	if inContainer() {
		return nil
	}
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return nil
	}
	var out []string
	for _, a := range addrs {
		n, ok := a.(*net.IPNet)
		if !ok {
			continue
		}
		ip := n.IP.To4()
		// IsGlobalUnicast excludes loopback and multicast; IsLinkLocalUnicast drops the 169.254/16
		// self-assigned range, which routes nowhere useful.
		if ip == nil || !ip.IsGlobalUnicast() || ip.IsLinkLocalUnicast() {
			continue
		}
		out = append(out, ip.String())
	}
	sort.Strings(out)
	return out
}

// inContainer reports whether this process is running inside a container, which lanIPs uses to
// decide that its own interface addresses are not worth printing. Docker writes /.dockerenv and
// Podman writes /run/.containerenv.
//
// A wrong answer costs one startup line either way, so this does not go further (parsing
// /proc/1/cgroup, checking pid 1) to catch runtimes that leave no marker.
func inContainer() bool {
	for _, marker := range []string{"/.dockerenv", "/run/.containerenv"} {
		if _, err := os.Stat(marker); err == nil {
			return true
		}
	}
	return false
}

// healthHandler answers the container orchestrator's liveness/readiness probe. It is registered on
// the exact path "GET /healthz" so it does not shadow the page space, and it reports only that this
// process is up and serving HTTP.
//
// It does NOT re-probe the mounts, the rule catalog, or the params set. A bad --mount,
// --profile-path or --params fails before the listener exists, so a 200 says
// nothing about configuration and should not be read as if it did.
func healthHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, "ok\n")
	})
}

// webAssets describes what a resolved --web-dir can serve. That is the viewer's pages or nothing at
// all. The datasheets workbench is not here, because the datasheet module's agnids serves it (agni
// issue 744).
type webAssets struct {
	dir    string
	source string // where dir came from, as resolveWebDir reports it
	// viewer is false only for API-only serving, when nothing named a web dir and the default is absent.
	viewer bool
	// why says, for API-only serving, why no bundle stood in for the absent default.
	why string
}

// resolveWebAssets resolves --web-dir through its fallback chain and requires the VIEWER to be
// servable from what it found. It returns the directory and where the value came from, so a caller
// can narrate the provenance.
//
// `--server self` calls it BEFORE the command it wraps does its work, so a run that cannot serve
// fails while its artifact is still unwritten, as a taken port does (agni issue 637).
func resolveWebAssets(flag string, getenv func(string) string) (dir, source string, err error) {
	if flag == "" {
		if dir, ok, err := checkoutWeb(); ok || err != nil {
			return dir, "", err
		}
	}
	dir, source = resolveWebDir(flag, getenv)
	fi, serr := os.Stat(dir)
	if flag == "" && source == "" && errors.Is(serr, fs.ErrNotExist) {
		bdir, how, berr := viewerBundle()
		if berr == nil {
			return bdir, how, nil
		}
		return dir, source, fmt.Errorf("--web-dir %q is not a directory. Set it with --web-dir, or web_dir in an agni.yaml, or %s. A checkout has one at ./%s. %s", dir, envWebDir, defaultWebDir, noViewerHint(berr))
	}
	if serr != nil || !fi.IsDir() {
		return dir, source, fmt.Errorf("--web-dir %q is not a directory. Set it with --web-dir, or web_dir in an agni.yaml, or %s. A checkout has one at ./%s", dir, envWebDir, defaultWebDir)
	}
	if err := checkWebAssets(dir); err != nil {
		return dir, source, err
	}
	return dir, source, nil
}

// resolveServeAssets is `serve`'s version of resolveWebAssets, and it also admits no viewer at all.
// Suppose NOTHING named a web dir, through a flag, agni.yaml or the environment, and the default
// ./web does not exist. Then serve takes the viewer that an installed binary carries or downloads.
// If there is none, serve runs the API alone. Every other failure still fails. A wrong named
// directory is a typo, and a ./web without its bundle is a checkout that forgot `make ui` (agni
// issue 735).
//
// `open` and `--server self` call resolveWebAssets instead, since for them no viewer is an error.
func resolveServeAssets(flag string, getenv func(string) string) (webAssets, error) {
	if flag == "" {
		if dir, ok, err := checkoutWeb(); err != nil {
			return webAssets{}, err
		} else if ok {
			return webAssets{dir: dir, viewer: true}, nil
		}
	}
	dir, source := resolveWebDir(flag, getenv)
	if flag == "" && source == "" {
		if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
			bdir, how, err := viewerBundle()
			if err != nil {
				return webAssets{dir: dir, why: noViewerHint(err)}, nil
			}
			return webAssets{dir: bdir, source: how, viewer: true}, nil
		}
	}
	dir, source, err := resolveWebAssets(flag, getenv)
	if err != nil {
		return webAssets{}, err
	}
	return webAssets{dir: dir, source: source, viewer: true}, nil
}

// checkoutWeb reports this working directory's ./web when it is a checkout's viewer.
//
// A directory that holds ViewerPage.html is a checkout, built or not. A built one is served, so a
// new clone uses the viewer `make ui` just produced and a web_dir in agni.yaml cannot point it at
// another tree. A half-built one is an error, the same one checkWebAssets reports, rather than a
// reason to fall through to that other tree. A folder with no viewer template is not a checkout.
func checkoutWeb() (dir string, ok bool, err error) {
	dir = defaultWebDir
	if _, statErr := os.Stat(filepath.Join(dir, "templates", "ViewerPage.html")); statErr != nil {
		return "", false, nil
	}
	if err := checkWebAssets(dir); err != nil {
		return dir, false, err
	}
	return dir, true, nil
}

// checkWebAssets verifies dir holds the viewer (its templates plus the built esbuild bundle) before
// the server starts, so a misdirected `serve --web-dir <design-folder>` fails upfront with guidance
// instead of a cryptic template-not-found on the first request. Design folders are exposed with
// --mount, not this flag.
func checkWebAssets(dir string) error {
	if _, err := os.Stat(filepath.Join(dir, "templates", "ViewerPage.html")); err != nil {
		return fmt.Errorf("%q has no templates/ViewerPage.html: --web-dir is the viewer's own assets dir (defaults to %q), not a folder to browse; mount design folders with --mount name=path", dir, defaultWebDir)
	}
	if _, err := os.Stat(filepath.Join(dir, "static", "app.js")); err != nil {
		return fmt.Errorf("%q has no static/app.js: build the frontend bundle first with `cd %s && pnpm build`", dir, dir)
	}
	// The design browser (WS9-049) is the second server-rendered page with its own bundle. "/" also
	// serves it, so a missing browse asset breaks the landing page, not a side route.
	if _, err := os.Stat(filepath.Join(dir, "templates", "BrowsePage.html")); err != nil {
		return fmt.Errorf("%q has no templates/BrowsePage.html (the design browse page)", dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "static", "browse.js")); err != nil {
		return fmt.Errorf("%q has no static/browse.js: build the frontend bundle first with `cd %s && pnpm build`", dir, dir)
	}
	return nil
}

// apiOnlyHandler answers every page URL when serve runs without a viewer. "/" gets a 200, so a probe
// or a person checking the server sees it is up. Any other page path is a 404. Whoever reads either
// body expected a page, so both bodies say what the server does serve and how to get the viewer.
func apiOnlyHandler(services []string) http.Handler {
	var b strings.Builder
	b.WriteString("agni serve is running WITHOUT the viewer: no web dir was named and there is no ./web here.\n\n")
	b.WriteString("The Connect API answers POST /<service>/<method> with Content-Type: application/json. Services:\n")
	for _, s := range services {
		fmt.Fprintf(&b, "  %s\n", strings.TrimSuffix(s, "/"))
	}
	fmt.Fprintf(&b, "\nTo serve the viewer, point --web-dir, web_dir in an agni.yaml, or %s at a built web/ directory\n"+
		"(from a checkout: make ui), or run the container image, which carries one.\n", envWebDir)
	body := b.String()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.URL.Path == "/" {
			w.WriteHeader(http.StatusOK)
		} else {
			w.WriteHeader(http.StatusNotFound)
		}
		io.WriteString(w, body)
	})
}

// firstImageHandler composes several rule-source image handlers into one, serving the response of the
// first that does not 404 (WS3-093). The web resolves every rule's card under the single /rule-docs/
// route, so a request is tried against each source in turn. Card basenames are unique across
// sources, so order does not matter. Each handler is image-only and 404s cleanly on a miss, so the
// buffered probe has no side effect to undo.
func firstImageHandler(handlers ...http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, h := range handlers {
			rec := &bufferedResponse{header: http.Header{}}
			h.ServeHTTP(rec, r)
			if rec.status == http.StatusNotFound {
				continue
			}
			maps.Copy(w.Header(), rec.header)
			if rec.status == 0 {
				rec.status = http.StatusOK
			}
			w.WriteHeader(rec.status)
			w.Write(rec.body.Bytes())
			return
		}
		http.NotFound(w, r)
	})
}

// ruleDocImages is the /rule-docs/ handler, every card family's diagrams behind one route.
func ruleDocImages() http.Handler {
	return firstImageHandler(builtin.RuleDocImageHandler(), intent.RuleDocImageHandler(),
		profiles.RuleDocImageHandler(), datalogrules.RuleDocImageHandler())
}

// bufferedResponse captures a handler's status, headers, and body in memory so firstImageHandler can
// discard a 404 and try the next source without having written anything to the client.
type bufferedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (b *bufferedResponse) Header() http.Header { return b.header }
func (b *bufferedResponse) WriteHeader(status int) {
	if b.status == 0 {
		b.status = status
	}
}
func (b *bufferedResponse) Write(p []byte) (int, error) {
	if b.status == 0 {
		b.status = http.StatusOK
	}
	return b.body.Write(p)
}

// themeNames returns the available --theme values in sorted order, for flag help and the
// unknown-theme error.
func themeNames() []string {
	names := make([]string, 0, len(render.Themes))
	for n := range render.Themes {
		names = append(names, n)
	}
	sort.Strings(names)
	return names
}

// osWorkspace is the OS-backed listing over a mount table. It is a function rather than a call at the
// use site because runViewer's local mount table shadows the mounts package there.
func osWorkspace(ms *mountset.Table) service.Workspace { return mountset.NewWorkspace(ms) }

// osFiles reads files inside the mounts, for ListDesignFiles.
func osFiles(ms *mountset.Table) service.FileReader { return mountset.NewWorkspace(ms) }

// uploadedHost reads a design that a client sent as files (agni issue 1061). It serves the files as
// the one mount they name, with the projects they declare. The browser engine reads its own files
// through the same in-memory host.
func uploadedHost(mount string, files map[string][]byte) (service.CacheableLoader, *service.ProjectResolver) {
	fsys := fshost.MemFS(files)
	ms := []fshost.Mount{{Name: mount, FS: fsys}}
	return fshost.New(ms...), &service.ProjectResolver{Store: projects.NewFSStore(projects.Tree{Mount: mount, FS: fsys}), Config: &fshost.ConfigResolver{Mounts: ms, Datasheets: osDatasheets(nil), Note: noteDatasheets}}
}

// bindFreePort binds addr when it asks for port 0, so the kernel picks a free port. The banner, the
// links and the MCP server then name the port it got rather than 0. A script that starts a server
// for itself reads that port off the first line (agni issue 1121). For any other addr it returns nil
// and leaves the bind to the serve.
func bindFreePort(addr string) (net.Listener, error) {
	if _, port, err := net.SplitHostPort(addr); err != nil || port != "0" {
		return nil, nil
	}
	return net.Listen("tcp", addr)
}

// tokenPruneInterval is how often a server with --auth deletes the tokens that have expired.
var tokenPruneInterval = 24 * time.Hour

// pruneTokens deletes the expired tokens in tokens now, and every tokenPruneInterval until ctx
// ends (agni issue 1778). A GitHub sign-in mints a 30-day token each time, and the store would
// otherwise keep each one after it stops working.
func pruneTokens(ctx context.Context, tokens authgate.Keys, log *serveLog) {
	prune := func() {
		if n, err := authgate.Prune(ctx, tokens, time.Now()); err != nil {
			log.Printf("note: deleting expired tokens: %v", err)
		} else if n > 0 {
			log.Printf("deleted %d expired tokens", n)
		}
	}
	prune()
	tick := time.NewTicker(tokenPruneInterval)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			prune()
		}
	}
}

// workbenchBase is the workbench's base URL, where agnids serves its pages under /datasheets/. A URL
// that already ends in /datasheets, as a person writes the address they open, names the same
// workbench, so it loses that path, and the landing page's link doesn't double it (agni issue 2562).
func workbenchBase(url string) string {
	url = strings.TrimSuffix(url, "/")
	return strings.TrimSuffix(url, "/datasheets")
}
