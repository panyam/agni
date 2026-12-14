// Command datasheet-resolve walks a rail check from blocked to judged when the part's datasheet
// value is not published (agni issue 1207). The run asks the corpus for the symbols its rules read,
// the corpus derives LM1117's VIN from the datasheet's doc-IR, the derived row waits for a person,
// and the check judges the part once a person publishes the confirmed row.
//
// The narration lives in walkthrough.md. Run modes are in the Makefile: `make run`, `make demo`,
// `make runquiet` (CI-safe) and `make doc`.
package main

import (
	_ "embed"
	"fmt"
	"strings"
	"testing/fstest"

	"github.com/panyam/agni/examples/common"
	"github.com/panyam/demokit"
)

//go:embed walkthrough.md
var walkthroughMD []byte

func main() {
	demo := demokit.New("datasheet-resolve").
		Dir("datasheet-resolve").
		FromMarkdownBytes(walkthroughMD)

	demo.Bind("derive").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		rows, err := derivedRows()
		if err != nil {
			return demokit.Errf("derive: %v", err)
		}
		fmt.Println(strings.Join(rows, "\n"))
		return nil
	})

	demo.Bind("blocked").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		it, err := reviewRail(fstest.MapFS{})
		if err != nil {
			return demokit.Errf("review: %v", err)
		}
		fmt.Print(itemLines(it))
		return nil
	})

	demo.Bind("propose").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		rows, err := proposals()
		if err != nil {
			return demokit.Errf("propose: %v", err)
		}
		fmt.Println(strings.Join(rows, "\n"))
		return nil
	})

	demo.Bind("confirmed").Run(func(ctx demokit.StepContext) *demokit.StepResult {
		it, err := reviewRail(fstest.MapFS{"lm1117.textproto": {Data: []byte(confirmedLM1117)}})
		if err != nil {
			return demokit.Errf("review: %v", err)
		}
		fmt.Print(itemLines(it))
		return nil
	})

	common.SetupRenderer(demo)
	demo.Execute()
}
