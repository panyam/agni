package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	skhttp "github.com/panyam/servicekit/http"
	"github.com/spf13/cobra"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// paramsServeCmd serves a corpus of PartSpecs as PartSpecService (agni issues 2474, 2481). It is the
// read side of a datasheet service: `agni serve --params-url` reads it, and a workbench writes the
// corpus it reads. It holds no state, so a chart runs as many as its serve pods need.
func paramsServeCmd() *cobra.Command {
	var addr, s3Endpoint, gcsEndpoint, azblobEndpoint string
	c := &cobra.Command{
		Use:   "serve <corpus>",
		Short: "Serve a corpus of PartSpec textprotos as a PartSpecService, for agni serve --params-url",
		Long: `Serve every PartSpec in a corpus over the contract's PartSpecService, which agni serve
--params-url reads, and the corpus's index.yaml over DatasheetListingService.

A part with no published spec that index.yaml lists by ordering code resolves NEEDS_PERSON, naming the
row's source_url, so a run says which datasheet to read. These servers derive nothing.

The corpus is a folder, a path or file:///path, or a bucket prefix, s3://<bucket>/<prefix>,
gs://<bucket>/<prefix> or azblob://<account>/<container>/<prefix>, which agnids serve --corpus
writes. A bucket signs in with the server's own credentials, as agni serve's --uploads does.

A corpus with a corpus.index.json answers at the index's generation, and reloads its specs when that
generation moves, so a spec the workbench publishes reaches the next fetch. One without an index
answers at generation 1. The corpus loads all or nothing, as --params does, so a spec that does not
parse stops the server at start.

It has no sign-in, so it listens on localhost unless --addr says otherwise.

  agni params serve examples/properties-project/params
  agni params serve s3://datasheets/corpus --addr :8090
  agni serve --params-url http://127.0.0.1:8090`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mux, dir, err := partSpecHandler(cmd.Context(), args[0], storeurl.WithEndpoints(s3Endpoint, gcsEndpoint), storeurl.WithAzBlobEndpoint(azblobEndpoint))
			if err != nil {
				return err
			}
			ln, err := net.Listen("tcp", addr)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "serving the PartSpecs in %s at http://%s/ for agni serve --params-url (Ctrl-C to stop)\n", dir, ln.Addr())
			srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
			return skhttp.ListenAndServeGraceful(srv, skhttp.WithListener(ln), skhttp.WithContext(cmd.Context()))
		},
	}
	c.Flags().StringVar(&addr, "addr", "127.0.0.1:8090", "address to listen on")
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
		abs, err := filepath.Abs(filepath.FromSlash(dir))
		if err != nil {
			return nil, "", err
		}
		source = "file://" + filepath.ToSlash(abs)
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
	store, err := param.NewDirFetcher(fsys)
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", dir, err)
	}
	// The corpus's index.yaml names each part's datasheet, so a part with no spec resolves NEEDS_PERSON
	// with the sheet to open rather than UNRESOLVED (agni issue 2516). The read pods mount no PDFs, so
	// a row's document is where it was downloaded from.
	listing := param.NewIndexListing(fsys, "")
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
	return mux, dir, nil
}
