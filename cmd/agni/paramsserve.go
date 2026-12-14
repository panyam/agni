package main

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	skhttp "github.com/panyam/servicekit/http"
	"github.com/spf13/cobra"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/gen/go/agni/v1/param/paramconnect"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/service"
)

// paramsServeCmd serves a folder of PartSpecs as PartSpecService (agni issue 2474). It is the light
// stand-in for a datasheet service: `agni serve --params-url` reads it as it reads `agnids serve
// --corpus`, so the whole path runs with no datasheet module.
func paramsServeCmd() *cobra.Command {
	var addr string
	c := &cobra.Command{
		Use:   "serve <dir>",
		Short: "Serve a folder of PartSpec textprotos as a PartSpecService, for agni serve --params-url",
		Long: `Serve every PartSpec in a folder over the contract's PartSpecService, the two rpcs
agni serve --params-url reads: BatchGetPartSpecs and GetGeneration.

A folder with a corpus.index.json answers at the index's generation, and reloads its specs when that
generation moves. A folder without one answers at generation 1. The folder loads all or nothing, as
--params does, so a spec that does not parse stops the server at start.

It has no sign-in, so it listens on localhost unless --addr says otherwise.

  agni params serve examples/properties-project/params
  agni serve --params-url http://127.0.0.1:8090`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			mux, dir, err := partSpecHandler(args[0])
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
	return c
}

// partSpecHandler serves the PartSpecs in a folder path or file:// URL as PartSpecService, and returns
// the folder it read. The folder loads before anything listens.
func partSpecHandler(source string) (http.Handler, string, error) {
	dir := source
	if rest, ok := strings.CutPrefix(source, "file://"); ok {
		dir = rest
	} else if strings.Contains(source, "://") {
		return nil, "", fmt.Errorf("%s: serve a folder path or a file:// URL; a bucket source is agni issue 2481", source)
	}
	store, err := param.NewDirFetcher(os.DirFS(dir))
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", dir, err)
	}
	mux := http.NewServeMux()
	mux.Handle(paramconnect.NewPartSpecServiceHandler(service.NewPartSpecService(store), server.CodedErrors()))
	return mux, dir, nil
}
