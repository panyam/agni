// agnids is the datasheet service. It serves the extraction workbench's page and API, and it runs the
// derive step. It is a separate binary from agni because it is a separate service. It is deployed
// with its own mounts, its own writable store and the docling environment. It is built from the
// datasheet module, and the engine never imports that module (C34, agni issue 744).
package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/internal/opscmd"
	"github.com/panyam/agni/internal/version"
)

func main() {
	if err := rootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func rootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:           "agnids",
		Short:         "The agni datasheet service: the extraction workbench and the derive step",
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version.Version(),
	}
	root.AddCommand(serveCmd(), paramsCmd(), deriveCmd(), publishCmd(), mergeMuxCmd(), indexCmd(), corpusCmd(), pushCmd(), datasheetsCmd(), opscmd.Version("agnids"), opscmd.Healthcheck("agnids", "localhost:8090"))
	return root
}
