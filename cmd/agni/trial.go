package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/core/review"
	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/version"
	"github.com/panyam/agni/service"
	"github.com/panyam/agni/stdlib/rules/intent"
)

// feedbackRepo is where a trial's prefilled issue goes.
const feedbackRepo = "panyam/agni"

// trialCmd walks what a reviewer does with a design and reports how it went as a feedback.Report.
// The report holds nothing from the design (agni issue 1057). We try a release this way on a machine
// whose boards we never see. The compose bundle runs it as its `trial` service.
func trialCmd() *cobra.Command {
	var format, outPath string
	var profile bool
	var viewers int
	var boardParts bool
	var roles bool
	warmSeeds := true
	cmd := &cobra.Command{
		Use:   "trial <design>",
		Short: "Try agni on a design and write a report that holds nothing from it",
		Long: "trial reads the design, runs every rule, scores the project's checklists, answers its query\n" +
			"sets, traces a signal and saves the check report, timing each step. It writes the result as a\n" +
			"report of counts, timings and agni's own rule names, with no net name, reference designator,\n" +
			"part number, design name or path in it, and prints a link that opens it as a GitHub issue for\n" +
			"you to read and submit. The report type has no field for any of those, and it counts a project's own\n" +
			"rules without their names.\n\n" +
			"On a hierarchical netlist pass --flatten-hierarchy, or the report counts the top cell alone\n" +
			"and says how many blocks it did not read. A flattened report says so on its design line.\n" +
			"When the design declares an IO map, the report also counts its pin map, per check and per\n" +
			"reason a declared function went unchecked, and keeps no row's pin, net or function.",
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if format != "md" && format != "json" {
				return fmt.Errorf("--format %s: want md or json", format)
			}
			uri, err := cliArgURI(args[0])
			if err != nil {
				return err
			}
			// The profile runs first, so what the trial's own walk leaves behind is not in its idle
			// server's memory.
			var prof *feedback.Profile
			if profile {
				if prof, err = profileDesign(cmd.Context(), args[0], profileOptions{viewers: viewers, noWarmSeeds: !warmSeeds, boardParts: boardParts, roles: roles}); err != nil {
					return err
				}
			}
			rep, err := runTrial(cmd.Context(), uri)
			if err != nil {
				return err
			}
			rep.Profile = prof
			out := cmd.OutOrStdout()
			if outPath != "" && outPath != "-" {
				f, err := os.Create(outPath) // #nosec G304 -- writes the report file the user named
				if err != nil {
					return err
				}
				defer f.Close()
				out = f
				defer fmt.Fprintf(cmd.ErrOrStderr(), "wrote %s\n", absForNote(outPath))
			}
			if err := writeTrial(out, format, rep); err != nil {
				return err
			}
			fmt.Fprintf(cmd.ErrOrStderr(), "\nRead the report, then send it: %s\n", rep.IssueURL(feedbackRepo))
			return nil
		},
	}
	cmd.Flags().StringVar(&format, "format", "md", "md (for a person to read) | json")
	cmd.Flags().BoolVar(&profile, "profile", false, "also measure what serving the design costs a server, to size one (agni issue 2123): the server agni serve runs, started on a loopback port in this process, opens the design as the viewer does, and the report gains each step's time, answer bytes and memory, and the design's file sizes, pins and board counts")
	cmd.Flags().BoolVar(&warmSeeds, "warm-seeds", true, "with --profile, run the server as agni serve --warm-seeds does: false builds no browser-engine seed for a server-engine viewer, as the Helm chart's pods run, and the profile skips that step")
	cmd.Flags().BoolVar(&boardParts, "parts", true, "with --profile, run the server as agni serve --parts does, answering the board's layers and the sheets from their parts on disk and dropping the packed board and the drawing (agni issues 2237 and 2240). --parts=false profiles the kept path, so a profile with it and one without compare the two in one build")
	cmd.Flags().BoolVar(&boardParts, "board-parts", true, "the old name of --parts")
	_ = cmd.Flags().MarkDeprecated("board-parts", "use --parts")
	cmd.Flags().BoolVar(&roles, "roles", false, "with --profile, also run the design as a deployment that splits ingest from serving would (agni issue 2265): an agni serve process takes the design's folder through --ingest-mount and prepares its parts, then stops, and another serves it from the same stores with no mount. The report gains each process's peak, live heap and CPU from its own --diagnostics lines, and every cache layer the serve process built rather than restored")
	cmd.Flags().IntVar(&viewers, "viewers", 5, "with --profile, how many viewers open the design at once, first on the warm server and then on a fresh one. 0 measures one viewer alone")
	outFileFlag(cmd, &outPath)
	return cmd
}

func writeTrial(w io.Writer, format string, rep feedback.Report) error {
	if format == "json" {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		return enc.Encode(rep)
	}
	_, err := io.WriteString(w, rep.Markdown())
	return err
}

// runTrial walks the design through the in-process services, the ones `agni serve` answers with,
// and builds the report from their answers. A step that fails is recorded and the walk goes on, so
// one broken step still reports the rest.
func runTrial(ctx context.Context, uri string) (feedback.Report, error) {
	rep := feedback.Report{Version: version.Version(), Platform: platform()}
	catalog, byName, err := composeReviewInputs("")
	if err != nil {
		return rep, err
	}
	shipped := service.ShippedRules()
	ll := &localLoader{loader: newLoader()}
	design := service.NewDesignViewService(ll, nil, render.Style{}, cliProjects())
	checks := service.NewCheckService(ll, catalog, nil, "", nil, cliProjects())
	reviews := service.NewReviewService(ll, nil, catalog, byName, nil, service.ReviewEnv{ProducerVersion: version.Version()}, "", cliProjects())
	queries := service.NewQueryService(ll, nil, cliProjects())
	snaps := service.NewSnapshotService(ll, cliProjects(), nil, "")
	// The design is ingested in the read step, and every later step asks about that snapshot.
	var snap string
	drop := func() {}
	defer func() { drop() }()

	step := func(s feedback.Step, run func() (feedback.Status, error)) {
		start := time.Now()
		status, err := run()
		if err != nil {
			status = feedback.StatusFailed
		}
		rep.Steps = append(rep.Steps, feedback.StepResult{Step: s, Status: status, Duration: time.Since(start), Error: feedback.ClassifyError(err)})
	}

	step(feedback.StepRead, func() (feedback.Status, error) {
		// Through ingest, so --flatten-hierarchy reads a hierarchical netlist whole here as it does
		// for every other command (agni issue 1103).
		var err error
		if snap, drop, err = ingest(ctx, snaps, &webapi.Snapshot{Uri: uri}); err != nil {
			return "", err
		}
		d, err := design.GetSummary(ctx, &webapi.GetSummaryRequest{Snapshot: snap})
		if err != nil {
			return "", err
		}
		rep.Shape = feedback.Shape{
			Format:           d.GetSourceFormat(),
			Components:       int(d.GetComponentCount()),
			Nets:             int(d.GetNetCount()),
			Sheets:           len(d.GetSheets()),
			UnexpandedBlocks: len(d.GetUnexpandedHierarchy()),
			Flattened:        readFlatten,
		}
		for _, s := range d.GetSheets() {
			rep.Shape.HasBoard = rep.Shape.HasBoard || s.GetId() == "board"
		}
		return feedback.StatusOK, nil
	})

	var run *webapi.CheckDesignResponse
	step(feedback.StepCheck, func() (feedback.Status, error) {
		var err error
		if run, err = checks.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snap}); err != nil {
			return "", err
		}
		tallyRules(&rep, run, catalog, shipped)
		rep.PinMap = tallyPinMap(run)
		return feedback.StatusOK, nil
	})

	step(feedback.StepReview, func() (feedback.Status, error) {
		lists, err := reviews.ListChecklists(ctx, &webapi.ListChecklistsRequest{Snapshot: snap})
		if err != nil {
			return "", err
		}
		if len(lists.GetChecklists()) == 0 {
			return feedback.StatusSkipped, nil
		}
		for _, c := range lists.GetChecklists() {
			rv, err := reviews.CreateReview(ctx, &webapi.CreateReviewRequest{Snapshot: snap, Manifest: c.GetManifest(), ValidateOnly: true})
			if err != nil {
				return "", err
			}
			rep.Review.Checklists++
			var outcomes []review.Outcome
			for _, a := range rv.GetResults().GetAreas() {
				for _, it := range a.GetItems() {
					outcomes = append(outcomes, review.Outcome(it.GetOutcome()))
				}
			}
			t := review.TallyOf(outcomes...)
			rep.Review.Items += t.Total
			rep.Review.Answered += t.Answered()
			rep.Review.Pass += t.Pass
			rep.Review.Fail += t.Fail
		}
		return feedback.StatusOK, nil
	})

	step(feedback.StepQuerySets, func() (feedback.Status, error) {
		sets, err := queries.ListQuerySets(ctx, &webapi.ListQuerySetsRequest{Snapshot: snap})
		if err != nil {
			return "", err
		}
		if len(sets.GetQuerySets()) == 0 {
			return feedback.StatusSkipped, nil
		}
		for _, s := range sets.GetQuerySets() {
			resp, err := queries.RunQueries(ctx, &webapi.RunQueriesRequest{Snapshot: snap, Set: s.GetSet(), OmitLocations: true})
			if err != nil {
				return "", err
			}
			rep.Queries.Sets++
			for _, r := range resp.GetResults() {
				rep.Queries.Queries++
				if r.GetError() != "" {
					rep.Queries.Failed++
				} else {
					rep.Queries.Answered++
				}
			}
		}
		return feedback.StatusOK, nil
	})

	step(feedback.StepTrace, func() (feedback.Status, error) {
		// Trace through the design's first resistor, end to end. Any board with a resistor can
		// answer that. The resistor's name goes into the request and is kept nowhere.
		ans, err := queries.RunQuery(ctx, &webapi.RunQueryRequest{Snapshot: snap, Query: `component.class(?r, "resistor") => ?r`, Limit: 1, OmitLocations: true})
		if err != nil {
			return "", err
		}
		if len(ans.GetRows()) == 0 || len(ans.GetRows()[0].GetCells()) == 0 {
			return feedback.StatusSkipped, nil
		}
		ref := ans.GetRows()[0].GetCells()[0]
		if _, err := design.TraceDesign(ctx, &webapi.TraceDesignRequest{
			Snapshot: snap, From: &webapi.TraceEndpoint{RefDes: ref, Pin: "1"}, To: &webapi.TraceEndpoint{RefDes: ref, Pin: "2"},
		}); err != nil {
			return "", err
		}
		return feedback.StatusOK, nil
	})

	step(feedback.StepSaveReport, func() (feedback.Status, error) {
		if run == nil {
			return feedback.StatusSkipped, nil
		}
		_, err := checks.RenderCheckReport(ctx, &webapi.RenderCheckReportRequest{Snapshot: snap, Run: run, Format: webapi.CheckReportFormat_CHECK_REPORT_FORMAT_HTML})
		if err != nil {
			return "", err
		}
		return feedback.StatusOK, nil
	})
	return rep, nil
}

// tallyRules counts the run per rule. A shipped rule is named. A project or its overlay composed any
// other rule, and ProjectRules counts those without their names.
func tallyRules(rep *feedback.Report, run *webapi.CheckDesignResponse, catalog *check.Catalog, shipped map[string]bool) {
	byRule := map[string]*feedback.RuleTally{}
	project := map[string]bool{}
	get := func(name string) *feedback.RuleTally {
		if t, ok := byRule[name]; ok {
			return t
		}
		sr, ok := feedback.Shipped(name, shipped)
		if !ok {
			return nil
		}
		t := &feedback.RuleTally{Rule: sr}
		if r := catalog.Lookup(name); r != nil {
			t.Severity = r.Severity
		}
		byRule[name] = t
		return t
	}
	for _, f := range run.GetFindings() {
		t := get(f.GetRule())
		if t == nil {
			project[f.GetRule()] = true
			rep.ProjectRules.Findings++
			continue
		}
		t.Findings++
		if f.GetInconclusive() {
			t.Inconclusive++
		}
	}
	for _, v := range run.GetVerdicts() {
		t := get(v.GetRule())
		if t == nil {
			continue
		}
		switch service.OutcomeWord(v.GetOutcome()) {
		case "pass":
			t.Pass++
		case "fail":
			t.Fail++
		}
	}
	rep.ProjectRules.Rules = len(project)
	for _, t := range byRule {
		if t.Findings+t.Pass+t.Fail > 0 {
			rep.Rules = append(rep.Rules, *t)
		}
	}
}

// tallyPinMap counts the run's pin map without keeping a cell of it. `check --table pin_map` writes
// the same table. It also counts, by kind alone, why each function check compared nothing (agni issue
// 1196). Nil when the design declares no IO map.
func tallyPinMap(run *webapi.CheckDesignResponse) *feedback.PinMapTally {
	tb := service.PinMapTable(run.GetIoMap(), run.GetVerdicts())
	if tb == nil {
		return nil
	}
	col := map[string]int{}
	for i, c := range tb.GetColumns() {
		col[c.GetName()] = i
	}
	t := &feedback.PinMapTally{}
	count := func(n *feedback.OutcomeCounts, cell string) {
		switch cell {
		case "pass":
			n.Pass++
		case "fail":
			n.Fail++
		case "inconclusive":
			n.Inconclusive++
		case "":
			n.NotRun++
		default:
			n.NotConsidered++
		}
	}
	for _, r := range tb.GetRows() {
		c := r.GetCells()
		t.Rows++
		if c[col["function"]] != "" {
			t.WithFunction++
		}
		if c[col["far_end"]] != "" {
			t.WithFarEnd++
		}
		count(&t.Pin, c[col["pin_check"]])
		count(&t.Net, c[col["net_check"]])
		count(&t.FarEnd, c[col["far_end_check"]])
		count(&t.Function, c[col["function_check"]])
	}
	pinRule := intent.SourceName + "/" + intent.RuleIOMapPin
	fnRule := intent.SourceName + "/" + intent.RuleIOMapFunction
	for _, v := range run.GetVerdicts() {
		if v.GetRule() != pinRule && v.GetRule() != fnRule {
			continue
		}
		if intent.InferredMatch(v.GetWitness().GetStatement()) {
			t.Inferred++
		}
		if v.GetRule() == fnRule && service.OutcomeWord(v.GetOutcome()) == "not-considered" {
			if t.FunctionUnchecked == nil {
				t.FunctionUnchecked = map[feedback.FunctionReason]int{}
			}
			t.FunctionUnchecked[functionReason(intent.FunctionReasonOf(v.GetReason()))]++
		}
	}
	return t
}

// functionReason maps the intent rule's reason kind into the report's own vocabulary, so the
// report's type holds only words that feedback declares.
func functionReason(k intent.FunctionReason) feedback.FunctionReason {
	switch k {
	case intent.FunctionReasonNotDeclared:
		return feedback.FunctionNotDeclared
	case intent.FunctionReasonPinUnresolved:
		return feedback.FunctionPinUnresolved
	case intent.FunctionReasonNoPartNumber:
		return feedback.FunctionNoPartNumber
	case intent.FunctionReasonNoDatasheet:
		return feedback.FunctionNoDatasheet
	case intent.FunctionReasonNoDatasheetPins:
		return feedback.FunctionNoDatasheetPins
	case intent.FunctionReasonSpecPinUnknown:
		return feedback.FunctionSpecPinUnknown
	case intent.FunctionReasonNoPinMux:
		return feedback.FunctionNoPinMux
	}
	return feedback.FunctionOther
}

// platform names the OS and architecture, and whether the process runs in a container, which the
// compose bundle's images do.
func platform() string {
	p := runtime.GOOS + "/" + runtime.GOARCH
	if _, err := os.Stat("/.dockerenv"); err == nil {
		p += ", container"
	} else if _, err := os.Stat("/run/.containerenv"); err == nil {
		p += ", container"
	}
	return p
}
