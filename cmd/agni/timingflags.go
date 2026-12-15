package main

import (
	"fmt"
	"strings"

	"github.com/panyam/agni/core/timing"
	"github.com/spf13/cobra"
)

// withTiming gives a command --timing, and --explain and --why-not when it evaluates queries (agni
// issues 914 and 1965). The command's service calls run in-process under its context. So withTiming
// puts a recorder on that context before the command runs, and the recorder collects what a served
// request would report in its Agni-Timing header. The breakdown goes to stderr, so a timed run still
// pipes its answer.
func withTiming(c *cobra.Command, explain bool) *cobra.Command {
	var timed, explained, whyNot, memory bool
	c.Flags().BoolVar(&timed, "timing", false, "print where the run's time went to stderr, leaving stdout unchanged: each stage (resolving the project, reading each tier, building the model, the rules, locating), which cache tier answered each read, and the slowest rules")
	c.Flags().BoolVar(&memory, "timing-memory", false, "--timing, with the process's memory as each stage ended (Sys and the heap) and what each rule allocated, to find which stage raised the peak")
	if explain {
		c.Flags().BoolVar(&explained, "explain", false, "print each query's evaluation plan to stderr: the order each rule body ran in, where its work went, and how each relation was read and which index answered it")
		c.Flags().BoolVar(&whyNot, "why-not", false, "when a query answers no rows, print why to stderr: the first literal no binding got past, the bindings before it, and the same for each rule behind it, three rules deep. A query that answers rows prints nothing more")
	}
	inner := c.RunE
	c.RunE = func(cmd *cobra.Command, args []string) error {
		timed = timed || memory
		if !timed && !explained && !whyNot {
			return inner(cmd, args)
		}
		rec := timing.New()
		rec.Explain = explained
		rec.WhyNot = whyNot
		rec.Memory = memory
		cmd.SetContext(timing.With(cmd.Context(), rec))
		err := inner(cmd, args)
		s := rec.Snapshot()
		if !timed {
			// --explain and --why-not alone print their reports and none of the timings.
			for _, p := range s.Plans {
				fmt.Fprintf(cmd.ErrOrStderr(), "plan for %s\n%s\n", p.Query, strings.TrimRight(p.Text, "\n"))
			}
			for _, p := range s.Absent {
				fmt.Fprintf(cmd.ErrOrStderr(), "no rows for %s\n%s\n", p.Query, strings.TrimRight(p.Text, "\n"))
			}
			return err
		}
		fmt.Fprint(cmd.ErrOrStderr(), "timing: "+s.Text(20))
		return err
	}
	return c
}
