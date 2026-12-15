package main

import (
	"encoding/json"
	"fmt"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/intake"
	"github.com/spf13/cobra"
)

// intakeCmd is the CLI wrapper over the intake library. It loads a design, builds the sanitized
// Skeleton, and renders it. The sanitization guarantee lives in the intake.Skeleton type, and this
// command only picks the parameter corpus and the output format.
func intakeCmd() *cobra.Command {
	var sheets []string
	var format, parts string
	c := &cobra.Command{
		Use:   "intake <file>",
		Short: "Extract a SANITIZED design summary (parts, classes, rails-by-nominal, anomalies) safe to cross the confidentiality boundary",
		Long: `Extract the deterministic, sanitized skeleton of a design. It holds aggregates, a query-derived class
summary, the AVL/BOM parts table, rail NOMINALS (net names withheld), and anomaly counts. The output
holds no net name or topology by construction (the intake.Skeleton type has no field for one), so it is
safe to commit and cross the confidentiality boundary (CONSTRAINTS C16). This is the deterministic first
half of design onboarding; the /design-intake skill runs it and then layers judgment (interface
role-naming, anomaly narration) on top. The MPN and datasheet-gap columns need part facts. A design
inside a project reads them from the datasheets its project names, with no flag. --datasheets names a
service or a folder for a design that belongs to no project. A project's own datasheets answer first.

Each anomaly is a kind and a count, with the parts it touches where there are any.
ref_des_collision, pin_net_conflict and unmodeled_bus come from the read. duplicate_net_name counts
the nets sharing a name with another net, as check's duplicate-net-name reports them. A viewer
keys a net by its name, so on such a design a find or a click lights both nets as one.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			d, ov, err := readDesignWithConfig(args[0])
			if err != nil {
				return err
			}
			// The design's PROJECT corpus is layered over the flag's per MPN, the same precedence
			// check uses (Overlay.SpecsOver, agni issues 474, 749).
			flagSpecs, _, err := flagDatasheets(cmd.Context(), sheets)
			if err != nil {
				return err
			}
			// A nil provider is the same as none, so this covers a design with no corpus too.
			s := intake.Build(check.NewModel(d, check.WithParamProvider(ov.SpecsOver(flagSpecs))))
			full := parts == "full"
			switch format {
			case "json":
				if !full {
					s.Parts = nil // default json carries the type-BOM (part_types); the full per-component list only with --parts full
				}
				enc := json.NewEncoder(cmd.OutOrStdout())
				enc.SetIndent("", "  ")
				return enc.Encode(s)
			case "", "md", "markdown":
				fmt.Fprint(cmd.OutOrStdout(), intake.Markdown(s, full))
				return nil
			default:
				return fmt.Errorf("unknown --format %q (want md|json)", format)
			}
		},
	}
	c.Flags().StringArrayVar(&sheets, "datasheets", nil, datasheetsFlagHelp+". It enables the MPN and datasheet-gap columns")
	c.Flags().StringVar(&format, "format", "md", "output format: md | json")
	c.Flags().StringVar(&parts, "parts", "types", "parts view: types (BOM by distinct part type, default) | full (per-component AVL)")
	return c
}
