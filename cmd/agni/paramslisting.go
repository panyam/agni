package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"google.golang.org/protobuf/encoding/protojson"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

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

  agni params listing team/corpus/index.yaml`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			rows, err := param.ParseIndex(data)
			if err != nil {
				return fmt.Errorf("%s: %w", args[0], err)
			}
			if err := param.CheckListing(rows); err != nil {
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
