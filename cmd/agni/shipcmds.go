package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// shipCommands are `agni designs freeze` and `agni designs since-shipped` (agni issue 2434), each
// dialing the server through client.
func shipCommands(client func(*cobra.Command) (*designsClient, error)) []*cobra.Command {
	var report string
	var ruleSets []string
	var pinRuleSets bool
	freeze := &cobra.Command{
		Use:   "freeze <design>",
		Short: "Mark a revision as shipped, keeping a report as its ship report",
		Long: `freeze marks a stored revision as shipped (agni issue 2434). It runs a report under the project's
rule sets and each --rule-set, or keeps the --report already run on the design, and pins each record
of the read config the report read the design under. The design then reads as it shipped and takes no artifact write.
It keeps following its rule sets, so a rule added later reaches it: agni designs since-shipped says
what changed. --pin-rule-sets keeps the rule sets' versions too, so a check can name them again as
rulesets/<id>@<version>. Save a change as the next revision.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			req := &webapi.FreezeDesignRequest{Name: designName(args[0]), RuleSets: ruleSetNames(ruleSets), PinRuleSets: pinRuleSets}
			if report != "" {
				req.Report = report
				if !strings.Contains(report, "/reports/") {
					req.Report = designName(args[0]) + "/reports/" + report
				}
			}
			d, err := c.designs.FreezeDesign(cmd.Context(), req)
			if err != nil {
				return err
			}
			printDesign(cmd.OutOrStdout(), d)
			if reads := readConfigRefs(d.GetReadConfig()); len(reads) > 0 {
				fmt.Fprintf(cmd.OutOrStdout(), "reads under %s\n", strings.Join(reads, ", "))
			}
			return nil
		},
	}
	freeze.Flags().StringVar(&report, "report", "", "keep this report on the design as its ship report, by id or name, rather than running one")
	freeze.Flags().StringArrayVar(&ruleSets, "rule-set", nil, "a rule set the new report applies after the project's, by id or rulesets/<id> (repeatable)")
	freeze.Flags().BoolVar(&pinRuleSets, "pin-rule-sets", false, "keep the ship report's rule set versions too")

	since := &cobra.Command{
		Use:   "since-shipped <design>",
		Short: "Check a frozen revision under its rule sets as they are now, and list what changed since its ship report",
		Long: `since-shipped checks a frozen revision under its rule sets as they are now, and compares the
result with its ship report. It prints the summary, then one tab-separated line per change:

  changed   <rule set>  <shipped version> -> <current version, or gone>
  new       <rule>  <kind>:<ref>  <message>  from <the rule sets that brought it>
  resolved  <rule>  <kind>:<ref>  <message>`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, err := client(cmd)
			if err != nil {
				return err
			}
			delta, err := c.designs.GetShipDelta(cmd.Context(), &webapi.GetShipDeltaRequest{Name: designName(args[0])})
			if err != nil {
				return err
			}
			printShipDelta(cmd.OutOrStdout(), delta)
			return nil
		},
	}
	return []*cobra.Command{freeze, since}
}

// printShipDelta writes the summary, then a line per changed rule set, new finding and resolved
// finding.
func printShipDelta(w io.Writer, d *webapi.ShipDelta) {
	fmt.Fprintln(w, d.GetSummary())
	for _, c := range d.GetRuleSetChanges() {
		to := c.GetCurrentVersion()
		if to == "" {
			to = "gone"
		}
		fmt.Fprintf(w, "changed\t%s\t%s -> %s\n", c.GetRuleSet(), c.GetShippedVersion(), to)
	}
	for _, f := range d.GetNewFindings() {
		from := strings.Join(f.GetRuleSets(), ",")
		if from == "" {
			from = "this server's rules"
		}
		g := f.GetFinding()
		fmt.Fprintf(w, "new\t%s\t%s:%s\t%s\tfrom %s\n", g.GetRule(), g.GetSubject().GetKind(), g.GetSubject().GetRef(), g.GetMessage(), from)
	}
	for _, g := range d.GetResolvedFindings() {
		fmt.Fprintf(w, "resolved\t%s\t%s:%s\t%s\n", g.GetRule(), g.GetSubject().GetKind(), g.GetSubject().GetRef(), g.GetMessage())
	}
}
