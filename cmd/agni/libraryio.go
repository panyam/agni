package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/projects"
)

// libraryIOCmds is `agni libraries export` (agni issue 2638). The server
// keeps a library, and yaml is how one comes in from a repo or goes out to one.
func libraryIOCmds(remote func(cmd *cobra.Command) (*remoteServer, error)) []*cobra.Command {
	export := &cobra.Command{
		Use:   "export <id> <folder>",
		Short: "Write a library as a project.yaml in a folder",
		Long: `export writes the library's project.yaml into the folder, making the folder when it is missing:
its BOM mapping, naming lexicon, symbol and library folders and approved parts. It leaves the
library's own files on the server, and says how many it left.`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := remote(cmd)
			if err != nil {
				return err
			}
			name := librariesKindCLI.name(args[0])
			libs := webapiconnect.NewLibraryServiceClient(r.http, r.url)
			lib, err := libs.GetLibrary(cmd.Context(), &webapi.GetLibraryRequest{Name: name})
			if err != nil {
				return err
			}
			rendered, err := libs.RenderLibrary(cmd.Context(), &webapi.RenderLibraryRequest{Name: name})
			if err != nil {
				return err
			}
			if err := os.MkdirAll(args[1], 0o750); err != nil {
				return err
			}
			path := filepath.Join(args[1], projects.ProjectDescriptor)
			if err := os.WriteFile(path, rendered.GetContent(), 0o600); err != nil {
				return err
			}
			fmt.Fprintln(cmd.OutOrStdout(), path)
			if n := len(lib.GetFiles()); n > 0 {
				fmt.Fprintf(cmd.ErrOrStderr(), "note: %s keeps %d files of its own, and export left them on the server\n", name, n)
			}
			return nil
		},
	}

	return []*cobra.Command{export}
}
