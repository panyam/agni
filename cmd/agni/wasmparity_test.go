package main

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/core/render"
	"github.com/panyam/agni/fshost"
	checkspb "github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/internal/projects"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/internal/wasmengine"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/encoding/prototext"
	"google.golang.org/protobuf/proto"
)

// The browser engine serves designs from an in-memory copy through fshost, and `agni serve` reads the
// same files through osLoader. Two adapters behind one port can disagree with nothing erroring. For
// most of 2026 one design read two ways like that (C32). So this test asks both the same questions
// and requires identical answers. Two fixtures cover the two ways a design finds its drawing. The
// tutorial project names its companions in a descriptor and has profiles, params and a library. The
// review testdata holds an EDIF netlist whose schematic is an undeclared sibling .eds.

// parityMounts is the table both sides serve, relative to this package.
var parityMounts = []struct{ name, dir string }{
	{"tut", filepath.Join("..", "..", "examples", "tutorial-project")},
	{"rev", filepath.Join("testdata", "review")},
}

// servedParityMux composes the served side as `agni serve --mount ...` does. The mounts go in through
// the --mount flag's variable as well as the serve table, because the server's loader names
// provenance from that flag's table (newLoader), and without it every locator here records a
// basename that a real `serve --mount` does not.
func servedParityMux(t *testing.T, ms []mounts.Mount) http.Handler {
	t.Helper()
	return servedMuxFor(t, ms, ms)
}

// servedMuxFor is servedParityMux with two mount tables. cli holds this process's mounts, and ms
// holds the server's own. It serves a client whose files the server does not share. The server
// takes uploaded files, as `agni serve` does by default (agni issue 1061).
func servedMuxFor(t *testing.T, cli, ms []mounts.Mount) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	servedAPIFor(t, cli, ms).Register(mux)
	return mux
}

// servedAPIFor returns the services that servedMuxFor registers. A test uses it to serve them over
// another transport beside Connect, as `agni serve --mcp` does.
func servedAPIFor(t *testing.T, cli, ms []mounts.Mount) server.API {
	t.Helper()
	return servedAPIReading(t, cli, ms, nil)
}

// servedMuxReading is servedMuxFor with the server reading datasheet facts from specs, as a team's
// server reads its own datasheet service (agni issue 2523). A run sent with --remote leaves its
// datasheets folder behind, so a test comparing it with the local run gives the server the folder.
func servedMuxReading(t *testing.T, cli, ms []mounts.Mount, specs param.ParamProvider) http.Handler {
	t.Helper()
	mux := http.NewServeMux()
	servedAPIReading(t, cli, ms, specs).Register(mux)
	return mux
}

// folderSpecs opens the datasheets folder at dir through this process's pool.
func folderSpecs(t *testing.T, dir string) param.ParamProvider {
	t.Helper()
	abs, err := filepath.Abs(dir)
	if err != nil {
		t.Fatal(err)
	}
	specs, err := datasheetPool().Open(t.Context(), fileurl.FromPath(abs))
	if err != nil {
		t.Fatal(err)
	}
	return specs
}

func servedAPIReading(t *testing.T, cli, ms []mounts.Mount, specs param.ParamProvider) server.API {
	t.Helper()
	prevSpecs, prevVal, prevErr := cliMountSpecs, cliWSVal, cliWSErr
	cliMountSpecs = nil
	for _, m := range cli {
		cliMountSpecs = append(cliMountSpecs, m.Name+"="+m.Source)
	}
	cliWSOnce, cliWSVal, cliWSErr = sync.Once{}, nil, nil
	t.Cleanup(func() {
		cliMountSpecs, cliWSVal, cliWSErr = prevSpecs, prevVal, prevErr
		cliWSOnce = sync.Once{}
	})
	loader := &osLoader{mounts: tableOf(ms), loader: servedLoader(tableOf(ms))}
	resolver := &service.ProjectResolver{Store: projects.NewFSStore(projectTrees(ms)...), Config: &osProjectConfig{mounts: tableOf(ms)}, Uploads: uploadedHost}
	check, review, _, err := serveRuleServices(loader, nil, specs, "", nil, resolver, nil)
	if err != nil {
		t.Fatal(err)
	}
	projectSvc, designSvc, _, err := storeServices(t.Context(), spawnFor(t), tableOf(ms), nil, "", nil, resolver.Store, resolver, nil, nil, newServeLog(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	return server.API{
		Workspace:  service.NewWorkspaceService(osWorkspace(tableOf(ms))).WithDesignFiles(resolver, osFiles(tableOf(ms))),
		Project:    projectSvc,
		Design:     designSvc,
		DesignView: service.NewDesignViewService(loader, nil, render.DefaultStyle, resolver).WithSpecs(specs),
		Check:      check,
		Diff:       service.NewDiffService(loader, resolver),
		Query:      service.NewQueryService(loader, specs, resolver),
		Review:     review,
		Snapshot:   check.Snapshots(),
	}
}

// memCopy reads root into memory, as the browser holds a dropped folder.
func memCopy(t *testing.T, root string) fs.FS {
	t.Helper()
	files := map[string][]byte{}
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = b
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return fshost.MemFS(files)
}

type parityClients struct {
	snap   webapiconnect.SnapshotServiceClient
	design webapiconnect.DesignViewServiceClient
	check  webapiconnect.CheckServiceClient
	query  webapiconnect.QueryServiceClient
	ws     webapiconnect.WorkspaceServiceClient
	table  webapiconnect.TableServiceClient
	review webapiconnect.ReviewServiceClient
	diff   webapiconnect.DiffServiceClient
	lex    webapiconnect.LexiconServiceClient
	prop   webapiconnect.PropertyServiceClient
}

func newParityClients(t *testing.T, h http.Handler) parityClients {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	c := srv.Client()
	return parityClients{
		snap:   webapiconnect.NewSnapshotServiceClient(c, srv.URL),
		design: webapiconnect.NewDesignViewServiceClient(c, srv.URL),
		review: webapiconnect.NewReviewServiceClient(c, srv.URL),
		check:  webapiconnect.NewCheckServiceClient(c, srv.URL),
		query:  webapiconnect.NewQueryServiceClient(c, srv.URL),
		ws:     webapiconnect.NewWorkspaceServiceClient(c, srv.URL),
		table:  webapiconnect.NewTableServiceClient(c, srv.URL),
		diff:   webapiconnect.NewDiffServiceClient(c, srv.URL),
		lex:    webapiconnect.NewLexiconServiceClient(c, srv.URL),
		prop:   webapiconnect.NewPropertyServiceClient(c, srv.URL),
	}
}

func TestWasmEngineAnswersAsTheServerDoes(t *testing.T) {
	var hostMounts []mounts.Mount
	var memMounts []fshost.Mount
	for _, m := range parityMounts {
		root, err := filepath.Abs(m.dir)
		if err != nil {
			t.Fatal(err)
		}
		hostMounts = append(hostMounts, mountset.Folder(m.name, root))
		memMounts = append(memMounts, fshost.Mount{Name: m.name, FS: memCopy(t, root)})
	}
	// The browser engine reads the tutorial's params folder as the snapshot a server answers on
	// /specs/, so both sides read the project with its datasheets (agni issue 2542).
	eng, err := wasmengine.NewWith(wasmengine.Options{Specs: servedSpecs(t, hostMounts)}, memMounts...)
	if err != nil {
		t.Fatal(err)
	}
	served := newParityClients(t, servedParityMux(t, hostMounts))
	wasm := newParityClients(t, eng.Handler)

	cases := []struct {
		name, uri, query string
		// ruleFrom names rule sources that must appear in the report, so the project's own config
		// and its datasheets are on the path being compared rather than only the built-ins. Empty
		// for a fixture whose report is clean, where the drawing is what is being compared.
		ruleFrom []string
	}{
		{"descriptor companions, project config and datasheets", "mount://tut/boards/gateway", "net.has_test_point(?n) => ?n", []string{"gateway-profiles/", "supply-exceeds-abs-max"}},
		{"undeclared sibling .eds", "mount://rev/companion-demo.edn", "component.net(?r, ?n) => ?r, ?n", nil},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			askParity(t, served, wasm, c.uri, c.query, c.ruleFrom)
		})
	}
}

// askParity asks both hosts the questions the viewer asks on opening a design, and requires the same
// answers.
func askParity(t *testing.T, served, wasm parityClients, design, query string, ruleFrom []string) {
	t.Helper()
	ctx := context.Background()
	// Each host ingests the design into a snapshot of its own, whose name is random, so a question
	// names the snapshot of the host it is asked of.
	snaps := map[webapiconnect.SnapshotServiceClient]string{}
	for _, c := range []parityClients{served, wasm} {
		s, err := c.snap.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: design}})
		if err != nil {
			t.Fatalf("Ingest %s: %v", design, err)
		}
		snaps[c.snap] = s.GetName()
	}
	snapOn := func(c parityClients) string { return snaps[c.snap] }
	ask := func(name string, call func(parityClients) (proto.Message, error)) proto.Message {
		t.Helper()
		a, errA := call(served)
		b, errB := call(wasm)
		// Every question here has an answer, and two hosts failing alike is not two hosts agreeing.
		if errA != nil || errB != nil {
			t.Fatalf("%s: served err %v, wasm err %v", name, errA, errB)
		}
		if !proto.Equal(a, b) {
			t.Errorf("%s: the wasm engine answers differently from the server:\n%s", name, firstDifference(a, b))
		}
		return a
	}

	got := ask("GetSummary", func(c parityClients) (proto.Message, error) {
		r, err := c.design.GetSummary(ctx, &webapi.GetSummaryRequest{Snapshot: snapOn(c)})
		return msgOf(r, err)
	})
	sheets := got.(*webapi.GetSummaryResponse).GetSheets()
	if len(sheets) == 0 {
		t.Fatal("GetSummary: no sheets, so the sheet comparison below would compare nothing")
	}
	for _, s := range sheets {
		if s.GetId() == "graph" {
			t.Fatal("GetSummary: drew the auto-layout, so the design's own schematic was not found and both hosts agreeing on that proves nothing")
		}
	}
	for _, s := range sheets {
		ask("GetSheet "+s.GetId(), func(c parityClients) (proto.Message, error) {
			r, err := c.design.GetSheet(ctx, &webapi.GetSheetRequest{Snapshot: snapOn(c), Sheet: s.GetId()})
			return msgOf(r, err)
		})
	}
	// The page ingests with read_board after the first sheet draws (agni issue 1061), on either host.
	// Only the name belongs to the host, since each host picks it at random.
	ask("Ingest read_board", func(c parityClients) (proto.Message, error) {
		r, err := c.snap.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: design}, ReadBoard: true})
		if err != nil {
			return nil, err
		}
		if r.GetName() == "" {
			return nil, fmt.Errorf("the snapshot has no name")
		}
		r.Name = ""
		return r, nil
	})
	report := ask("GetCheckReport", func(c parityClients) (proto.Message, error) {
		r, err := c.check.GetCheckReport(ctx, &webapi.GetCheckReportRequest{Snapshot: snapOn(c)})
		return msgOf(r, err)
	})
	sections := report.(*webapi.GetCheckReportResponse).GetReport().GetSections()
	// A check asked about one subject answers on both hosts alike (agni issue 897), so the viewer's
	// question about a selected net does not depend on which engine the page runs.
	whole, err := served.check.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snapOn(served)})
	if err != nil || len(whole.GetVerdicts()) == 0 {
		t.Fatalf("CheckDesign: err %v with %d verdicts, so there is no subject to ask about", err, len(whole.GetVerdicts()))
	}
	subject := whole.GetVerdicts()[0].GetSubjects()[0]
	scoped := ask("CheckDesign scoped", func(c parityClients) (proto.Message, error) {
		r, err := c.check.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snapOn(c), Subjects: []*checkspb.Subject{subject}})
		return msgOf(r, err)
	})
	if len(scoped.(*webapi.CheckDesignResponse).GetVerdicts()) == 0 {
		t.Fatalf("CheckDesign about %s:%s: no verdicts, so two empty answers would compare equal", subject.GetKind(), subject.GetRef())
	}
	// Where a selection is drawn, the board included, is the same answer on either host (agni issue
	// 1325), so a click on one pane opens the same sheet of the other whichever engine runs the page.
	var locateSubjects []*checkspb.Subject
	for _, v := range whole.GetVerdicts() {
		if len(locateSubjects) == 8 {
			break
		}
		locateSubjects = append(locateSubjects, v.GetSubjects()...)
	}
	located := ask("LocateSubjects", func(c parityClients) (proto.Message, error) {
		r, err := c.design.LocateSubjects(ctx, &webapi.LocateSubjectsRequest{Snapshot: snapOn(c), Subjects: locateSubjects, Board: true})
		return msgOf(r, err)
	})
	drawn := 0
	for _, s := range located.(*webapi.LocateSubjectsResponse).GetSubjects() {
		if len(s.GetSheetIds()) > 0 {
			drawn++
		}
	}
	if drawn == 0 {
		t.Fatal("LocateSubjects: no subject drawn anywhere, so two empty answers would compare equal")
	}
	// A walk outwards from a part is the same answer on either host (agni issue 1339). It starts
	// from the first part a verdict names, so it runs on every design this test reads.
	var start string
	for _, v := range whole.GetVerdicts() {
		for _, sub := range v.GetSubjects() {
			if start == "" && (sub.GetKind() == "component" || sub.GetKind() == "pin") {
				start = sub.GetRef()
			}
		}
	}
	if start == "" {
		t.Fatal("no verdict names a part, so there is nothing to walk from")
	}
	walked := ask("WalkDesign from "+start, func(c parityClients) (proto.Message, error) {
		r, err := c.design.WalkDesign(ctx, &webapi.WalkDesignRequest{Snapshot: snapOn(c),
			From: &webapi.TraceEndpoint{RefDes: start}, Kind: "small-parts", Hops: 3})
		return msgOf(r, err)
	})
	if w := walked.(*webapi.WalkDesignResponse).GetWalk(); len(w.GetNets()) == 0 {
		t.Fatalf("WalkDesign from %s reached no net (%s), so two empty walks would compare equal", start, w.GetReason())
	}
	// How the design's names were read is the same question on either host (agni issue 1266).
	lx := ask("GetLexicon", func(c parityClients) (proto.Message, error) {
		//lint:ignore SA1019 the deprecated rpc answers until its removal trigger (agni issue 2420)
		r, err := c.lex.GetEffectiveLexicon(ctx, &webapi.GetEffectiveLexiconRequest{Snapshot: snapOn(c)})
		return msgOf(r, err)
	})
	if len(lx.(*webapi.GetEffectiveLexiconResponse).GetEntries()) == 0 {
		t.Fatal("GetLexicon: no entries, so two empty lexicons would compare equal")
	}
	for _, v := range whole.GetVerdicts() {
		if s := v.GetSubjects()[0]; s.GetKind() == "net" {
			ask("ExplainNet "+s.GetRef(), func(c parityClients) (proto.Message, error) {
				//lint:ignore SA1019 the deprecated rpc answers until its removal trigger, and both hosts must agree on it
				r, err := c.lex.ExplainNet(ctx, &webapi.ExplainNetRequest{Snapshot: snapOn(c), Net: s.GetRef()})
				return msgOf(r, err)
			})
			// The claims of one net, with their layers and agreements (agni issue 2420).
			ask("ExplainEntity "+s.GetRef(), func(c parityClients) (proto.Message, error) {
				r, err := c.prop.ExplainEntity(ctx, &webapi.ExplainEntityRequest{Snapshot: snapOn(c), Subject: &checkspb.Subject{Kind: "net", Ref: s.GetRef()}})
				return msgOf(r, err)
			})
			break
		}
	}
	// A change to the assignments is a value, so the browser engine tries it as the server does (agni
	// issue 2420).
	ask("CompareAssignments", func(c parityClients) (proto.Message, error) {
		r, err := c.prop.CompareAssignments(ctx, &webapi.CompareAssignmentsRequest{Snapshots: []string{snapOn(c)},
			Operations: []*webapi.AssignmentOperation{{Op: &webapi.AssignmentOperation_Put{Put: &configpb.Assignment{Name: "parity", Match: []string{"^GND"}, Sets: map[string]string{"bus": "return"}}}}}})
		// Each host names its snapshot its own way, so the snapshot column is left out.
		for _, t := range r.GetTables() {
			for _, row := range t.GetRows() {
				row.Cells[0] = ""
			}
		}
		return msgOf(r, err)
	})
	ask("CompareLexicons", func(c parityClients) (proto.Message, error) {
		r, err := c.lex.CompareLexicons(ctx, &webapi.CompareLexiconsRequest{Snapshot: snapOn(c),
			Conventions: &configpb.NamingConvention{Name: "parity", Lexicon: &configpb.NamingLexicon{Net: &configpb.NetNameVocab{Control: &configpb.VocabPatterns{Replace: true}}}}})
		return msgOf(r, err)
	})
	ask("GetLexicon candidate", func(c parityClients) (proto.Message, error) {
		//lint:ignore SA1019 the deprecated rpc answers until its removal trigger (agni issue 2420)
		r, err := c.lex.GetEffectiveLexicon(ctx, &webapi.GetEffectiveLexiconRequest{Snapshot: snapOn(c),
			Candidate: &configpb.NamingConvention{Name: "parity", Lexicon: &configpb.NamingLexicon{Net: &configpb.NetNameVocab{Rail: &configpb.VocabPatterns{Patterns: []string{"^PARITY$"}}}}}})
		return msgOf(r, err)
	})
	ask("RenderConvention", func(c parityClients) (proto.Message, error) {
		//lint:ignore SA1019 the deprecated rpc answers until its removal trigger, and both hosts must agree on it
		r, err := c.lex.RenderConvention(ctx, &webapi.RenderConventionRequest{
			Conventions: &configpb.NamingConvention{Name: "parity", Lexicon: &configpb.NamingLexicon{Net: &configpb.NetNameVocab{Rail: &configpb.VocabPatterns{Patterns: []string{"^PARITY$"}}}}}})
		return msgOf(r, err)
	})
	if len(ruleFrom) > 0 && len(sections) == 0 {
		t.Fatal("GetCheckReport: no findings, so two empty reports would compare equal")
	}
	for _, from := range ruleFrom {
		found := false
		for _, sec := range sections {
			for _, g := range sec.GetRules() {
				found = found || strings.HasPrefix(g.GetRule(), from)
			}
		}
		if !found {
			t.Errorf("GetCheckReport: no rule from %q, so the project's config or datasheets are not on the compared path", from)
		}
	}
	// A saved report is rendered from the run the page holds (agni issue 127), so each host renders its
	// own run, and the files must be the same bytes apart from when they were written.
	for _, format := range []webapi.CheckReportFormat{webapi.CheckReportFormat_CHECK_REPORT_FORMAT_RESULTS_JSON, webapi.CheckReportFormat_CHECK_REPORT_FORMAT_HTML} {
		render := func(c parityClients) (string, error) {
			run, err := c.check.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snapOn(c)})
			if err != nil {
				return "", err
			}
			r, err := c.check.RenderCheckReport(ctx, &webapi.RenderCheckReportRequest{Snapshot: snapOn(c), Run: run, Format: format})
			if err != nil {
				return "", err
			}
			return writtenAt.ReplaceAllString(string(r.GetContent()), "<time>"), nil
		}
		a, errA := render(served)
		b, errB := render(wasm)
		if errA != nil || errB != nil {
			t.Fatalf("RenderCheckReport %s: served err %v, wasm err %v", format, errA, errB)
		}
		if len(a) < 200 {
			t.Fatalf("RenderCheckReport %s: %d bytes, so two near-empty files would compare equal", format, len(a))
		}
		if a != b {
			t.Errorf("RenderCheckReport %s: the wasm engine writes a different file from the server", format)
		}
	}
	// A checklist run saved from the Review panel is rendered by whichever host the page runs on (agni
	// issue 1030), so both write one run's page identically. The run is a value, so neither host reads
	// a store. The browser engine has no store.
	rv := &webapi.Review{Results: &checkspb.CheckResults{
		Design:   &checkspb.DesignRef{Source: design, ContentHash: "abc123"},
		Manifest: "Parity",
		Areas: []*checkspb.ReviewArea{{Name: "Interfaces", Items: []*checkspb.ReviewItem{{
			Id: "I1", Title: "the CAN interface is terminated", Outcome: "fail",
			Findings: []*checkspb.Finding{{Rule: "can-term", Subject: &checkspb.Subject{Kind: "net", Ref: "CANH"}, Message: "not terminated"}},
		}}}},
	}}
	renderReview := func(c parityClients) (string, error) {
		r, err := c.review.RenderReviewReport(ctx, &webapi.RenderReviewReportRequest{Review: rv, Links: &webapi.ReportLinks{UrlBase: "http://h", DesignUri: design}})
		if err != nil {
			return "", err
		}
		return writtenAt.ReplaceAllString(string(r.GetContent()), "<time>"), nil
	}
	pa, errA := renderReview(served)
	pb, errB := renderReview(wasm)
	if errA != nil || errB != nil {
		t.Fatalf("RenderReviewReport: served err %v, wasm err %v", errA, errB)
	}
	if !strings.Contains(pa, "the CAN interface is terminated") {
		t.Fatal("RenderReviewReport: the page lacks its item, so two broken pages would compare equal")
	}
	if pa != pb {
		t.Error("RenderReviewReport: the wasm engine writes a different page from the server")
	}
	// A checklist is scored on the browser engine with validate_only, since it keeps no review store
	// (agni issue 931), so both hosts score one checklist alike and neither stores it.
	lists, err := served.review.ListChecklists(ctx, &webapi.ListChecklistsRequest{Snapshot: snapOn(served)})
	if err != nil {
		t.Fatalf("ListChecklists: %v", err)
	}
	// Only a design in a project has a checklist to score; the project case must have one, or the
	// comparison below is skipped for the case it exists for.
	if len(lists.GetChecklists()) == 0 && len(ruleFrom) > 0 {
		t.Fatal("ListChecklists: the project design offers no checklist")
	}
	if len(lists.GetChecklists()) > 0 {
		score := func(c parityClients) (*webapi.Review, error) {
			r, err := c.review.CreateReview(ctx, &webapi.CreateReviewRequest{
				Snapshot: snapOn(c), Manifest: lists.GetChecklists()[0].GetManifest(), ValidateOnly: true,
			})
			if err != nil {
				return nil, err
			}
			rv := r
			rv.GetResults().GetMeta().CreatedAt = ""
			return rv, nil
		}
		ra, errA := score(served)
		rb, errB := score(wasm)
		if errA != nil || errB != nil {
			t.Fatalf("CreateReview validate_only: served err %v, wasm err %v", errA, errB)
		}
		if n := len(ra.GetResults().GetAreas()); n == 0 {
			t.Fatal("CreateReview: the run scored no area, so two empty runs would compare equal")
		}
		if !proto.Equal(ra, rb) {
			t.Errorf("CreateReview validate_only: the wasm engine scores the checklist differently:\n%s", firstDifference(ra, rb))
		}
	}
	// A run saved as csv is tabulated and encoded by whichever host the page runs on (agni issue 956),
	// so both lay out and write one run identically. The run is the server's, sent to each.
	run, err := served.check.CheckDesign(ctx, &webapi.CheckDesignRequest{Snapshot: snapOn(served)})
	if err != nil {
		t.Fatalf("CheckDesign: %v", err)
	}
	tabulated := ask("Tabulate", func(c parityClients) (proto.Message, error) {
		r, err := c.table.Tabulate(ctx, &webapi.TabulateRequest{Answer: &webapi.TabulateRequest_Check{Check: run}})
		return msgOf(r, err)
	}).(*webapi.TabulateResponse)
	if len(tabulated.GetTables()) == 0 || (len(ruleFrom) > 0 && len(tabulated.GetTables()[0].GetRows()) == 0) {
		t.Fatal("Tabulate: no rows, so two empty tables would compare equal")
	}
	ask("Encode", func(c parityClients) (proto.Message, error) {
		r, err := c.table.Encode(ctx, &webapi.EncodeTablesRequest{Tables: tabulated.GetTables(), Encoding: webapi.TableEncoding_TABLE_ENCODING_CSV})
		return msgOf(r, err)
	})
	ask("RunQuery", func(c parityClients) (proto.Message, error) {
		r, err := c.query.RunQuery(ctx, &webapi.RunQueryRequest{Snapshot: snapOn(c), Query: query})
		return msgOf(r, err)
	})
	// The viewer asks for witnesses when a row is expanded (agni issue 794), so both hosts derive and
	// locate them alike.
	witnessed := ask("RunQuery witnesses", func(c parityClients) (proto.Message, error) {
		r, err := c.query.RunQuery(ctx, &webapi.RunQueryRequest{Snapshot: snapOn(c), Query: query, Witnesses: true})
		return msgOf(r, err)
	}).(*webapi.RunQueryResponse)
	if rows := witnessed.GetRows(); len(rows) == 0 || len(rows[0].GetWitnesses()) == 0 {
		t.Fatal("RunQuery witnesses: no witnessed row, so two answers without witnesses would compare equal")
	}
	// A project's query sets are read off its queries/ directory by whichever host serves the page
	// (agni issue 745). A fixture carrying project config keeps sets, so both listing none is a failure.
	sets := ask("ListQuerySets", func(c parityClients) (proto.Message, error) {
		r, err := c.query.ListQuerySets(ctx, &webapi.ListQuerySetsRequest{Snapshot: snapOn(c)})
		return msgOf(r, err)
	}).(*webapi.ListQuerySetsResponse)
	if len(ruleFrom) > 0 && len(sets.GetQuerySets()) == 0 {
		t.Fatal("ListQuerySets: no sets, so two empty lists would compare equal")
	}
	ask("ListDesignFiles", func(c parityClients) (proto.Message, error) {
		r, err := c.ws.ListDesignFiles(ctx, &webapi.ListDesignFilesRequest{Uri: design})
		return msgOf(r, err)
	})
	dir := design[:strings.LastIndex(design, "/")]
	ask("ListDir", func(c parityClients) (proto.Message, error) {
		r, err := c.ws.ListDir(ctx, &webapi.ListDirRequest{Uri: dir})
		return msgOf(r, err)
	})
}

// writtenAt matches the time a saved report records as its writing time. Two hosts writing the same
// run cannot share that part. It appears as a document's created_at and as a verdict page's
// generated line.
var writtenAt = regexp.MustCompile(`"createdAt":\s*"[^"]*"|\d{4}-\d{2}-\d{2}[ T]\d{2}:\d{2}:\d{2}(Z| UTC)`)

func msgOf[T proto.Message](r T, err error) (proto.Message, error) {
	if err != nil {
		return nil, err
	}
	return r, nil
}

// firstDifference shows where two messages' text forms first part, with a little context either side.
func firstDifference(a, b proto.Message) string {
	opt := prototext.MarshalOptions{Multiline: true}
	la := strings.Split(opt.Format(a), "\n")
	lb := strings.Split(opt.Format(b), "\n")
	i := 0
	for i < len(la) && i < len(lb) && la[i] == lb[i] {
		i++
	}
	lo := max(i-3, 0)
	hiA, hiB := min(i+4, len(la)), min(i+4, len(lb))
	return fmt.Sprintf("served, from line %d:\n%s\nwasm, from line %d:\n%s", lo+1, strings.Join(la[lo:hiA], "\n"), lo+1, strings.Join(lb[lo:hiB], "\n"))
}

// A design with a board the request attaches answers alike on both hosts (agni issue 1367). The
// design is an EDIF netlist beside its ODB++ job, which no design.yaml pairs, so the board reaches
// the engine through Snapshot.board_uri alone.
func TestWasmEngineAnswersAsTheServerDoesForAnAttachedBoard(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", "common", "boards", "odb"))
	if err != nil {
		t.Fatal(err)
	}
	eng, err := wasmengine.New(fshost.Mount{Name: "odb", FS: memCopy(t, root)})
	if err != nil {
		t.Fatal(err)
	}
	served := newParityClients(t, servedParityMux(t, []mounts.Mount{mountset.Folder("odb", root)}))
	wasm := newParityClients(t, eng.Handler)
	ctx := context.Background()
	def := &webapi.Snapshot{Uri: "mount://odb/gateway.edn", BoardUri: "mount://odb/gateway-layout/matrix/matrix"}
	snapOn := map[webapiconnect.SnapshotServiceClient]string{}
	for _, c := range []parityClients{served, wasm} {
		s, err := c.snap.Ingest(ctx, &webapi.IngestRequest{Snapshot: def})
		if err != nil {
			t.Fatalf("Ingest: %v", err)
		}
		snapOn[c.snap] = s.GetName()
	}
	ask := func(name string, call func(parityClients) (proto.Message, error)) proto.Message {
		t.Helper()
		a, errA := call(served)
		b, errB := call(wasm)
		if errA != nil || errB != nil {
			t.Fatalf("%s: served err %v, wasm err %v", name, errA, errB)
		}
		if !proto.Equal(a, b) {
			t.Errorf("%s: the wasm engine answers differently from the server:\n%s", name, firstDifference(a, b))
		}
		return a
	}
	got := ask("GetSummary", func(c parityClients) (proto.Message, error) {
		r, err := c.design.GetSummary(ctx, &webapi.GetSummaryRequest{Snapshot: snapOn[c.snap]})
		return msgOf(r, err)
	}).(*webapi.GetSummaryResponse)
	board := false
	for _, s := range got.GetSheets() {
		board = board || s.GetId() == "board"
	}
	if !board {
		t.Fatalf("GetSummary lists %v, with no board sheet for the attached job", got.GetSheets())
	}
	svg := ask("GetSheet board", func(c parityClients) (proto.Message, error) {
		r, err := c.design.GetSheet(ctx, &webapi.GetSheetRequest{Snapshot: snapOn[c.snap], Sheet: "board", Format: webapi.SheetFormat_SHEET_FORMAT_SVG})
		return msgOf(r, err)
	}).(*webapi.GetSheetResponse).GetSvg()
	if !strings.Contains(svg, `data-kind="pin"`) {
		t.Fatalf("the attached board draws %d bytes with no pads, so two empty boards would compare equal", len(svg))
	}
	located := ask("LocateSubjects", func(c parityClients) (proto.Message, error) {
		r, err := c.design.LocateSubjects(ctx, &webapi.LocateSubjectsRequest{Snapshot: snapOn[c.snap],
			Subjects: []*checkspb.Subject{{Kind: "component", Ref: "U1"}}, Board: true})
		return msgOf(r, err)
	}).(*webapi.LocateSubjectsResponse)
	if ids := located.GetSubjects()[0].GetSheetIds(); len(ids) == 0 || ids[len(ids)-1] != "board" {
		t.Errorf("U1 locates on %v, want the board among its sheets", ids)
	}
	declared := ask("DeclareCompanion", func(c parityClients) (proto.Message, error) {
		r, err := c.ws.DeclareCompanion(ctx, &webapi.DeclareCompanionRequest{DesignUri: def.GetUri(), CompanionUri: def.GetBoardUri()})
		return msgOf(r, err)
	}).(*webapi.DeclareCompanionResponse)
	if !strings.Contains(declared.GetDesignYaml(), "- gateway-layout/matrix/matrix") {
		t.Errorf("DeclareCompanion answers\n%s\nwith no companion for the attached job", declared.GetDesignYaml())
	}
}

// TestWasmEngineReadsADatasheetServiceURLThroughTheRelay checks the tutorial with its datasheets named
// as a service URL in place of a folder (agni issue 2684). The server reads the service itself, and the
// browser engine reads it through the server's relay, so both report the datasheet rule alike.
func TestWasmEngineReadsADatasheetServiceURLThroughTheRelay(t *testing.T) {
	src, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	corpus := folderCorpus(t, filepath.Join(src, "params"))
	desc := filepath.Join(root, "project.yaml")
	b, err := os.ReadFile(desc)
	if err != nil {
		t.Fatal(err)
	}
	named := strings.Replace(string(b), "datasheets: [file://./params]", "datasheets: ["+corpus.URL+"]", 1)
	if named == string(b) {
		t.Fatal("the tutorial's project.yaml no longer names file://./params, so this test names no URL")
	}
	if err := os.WriteFile(desc, []byte(named), 0o644); err != nil {
		t.Fatal(err)
	}
	hostMounts := []mounts.Mount{mountset.Folder("tut", root)}
	store := projects.NewFSStore(projects.Tree{Mount: "tut", FS: os.DirFS(root)})
	eng, err := wasmengine.NewWith(wasmengine.Options{Specs: servedSpecs(t, hostMounts), Relay: servedRelay(t, store)}, fshost.Mount{Name: "tut", FS: memCopy(t, root)})
	if err != nil {
		t.Fatal(err)
	}
	served := newParityClients(t, servedParityMux(t, hostMounts))
	wasm := newParityClients(t, eng.Handler)
	askParity(t, served, wasm, "mount://tut/boards/gateway", "net.has_test_point(?n) => ?n", []string{"gateway-profiles/", "supply-exceeds-abs-max"})
}

// TestWasmEngineReadsADesignsOwnDatasheetServiceURLThroughTheRelay is the test above with the URL in
// the design's own config, and none in its project's (agni issue 2696). The relay checks it against
// the design's merged config, so both engines read the same facts.
func TestWasmEngineReadsADesignsOwnDatasheetServiceURLThroughTheRelay(t *testing.T) {
	src, err := filepath.Abs(filepath.Join("..", "..", "examples", "tutorial-project"))
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(src)); err != nil {
		t.Fatal(err)
	}
	corpus := folderCorpus(t, filepath.Join(src, "params"))
	rewrite := func(name, old, new string) {
		t.Helper()
		p := filepath.Join(root, filepath.FromSlash(name))
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		edited := strings.Replace(string(b), old, new, 1)
		if edited == string(b) {
			t.Fatalf("%s no longer holds %q, so this test names no URL where it means to", name, old)
		}
		if err := os.WriteFile(p, []byte(edited), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rewrite("project.yaml", "datasheets: [file://./params]", "")
	rewrite("boards/gateway/design.yaml", "entry: gateway.edn\n", "entry: gateway.edn\ndatasheets: ["+corpus.URL+"]\n")
	hostMounts := []mounts.Mount{mountset.Folder("tut", root)}
	store := projects.NewFSStore(projects.Tree{Mount: "tut", FS: os.DirFS(root)})
	eng, err := wasmengine.NewWith(wasmengine.Options{Specs: servedSpecs(t, hostMounts), Relay: servedRelay(t, store)}, fshost.Mount{Name: "tut", FS: memCopy(t, root)})
	if err != nil {
		t.Fatal(err)
	}
	served := newParityClients(t, servedParityMux(t, hostMounts))
	wasm := newParityClients(t, eng.Handler)
	askParity(t, served, wasm, "mount://tut/boards/gateway", "net.has_test_point(?n) => ?n", []string{"gateway-profiles/", "supply-exceeds-abs-max"})
}

// servedRelay is the browser engine's RelayFetcher against a server over store. It asks the server's
// relay in process, as the page's worker asks it over the network.
func servedRelay(t *testing.T, store service.ProjectStore) wasmengine.RelayFetcher {
	t.Helper()
	h := specsRelayHandler(store, nil, datasheetPool().Snapshot)
	return func(ctx context.Context, path string) ([]byte, error) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/"+path, nil))
		switch rec.Code {
		case http.StatusOK:
			return rec.Body.Bytes(), nil
		case http.StatusNotFound:
			return nil, wasmengine.ErrNoSpecs
		}
		return nil, fmt.Errorf("/%s: %d %s", wasmengine.SpecsRelayRoute, rec.Code, rec.Body.String())
	}
}

// servedSpecs is the browser engine's SpecsFetcher against a server over ms. It asks the server's
// /specs/ route in process, as the page's worker asks it over the network.
func servedSpecs(t *testing.T, ms []mounts.Mount) wasmengine.SpecsFetcher {
	t.Helper()
	h := specsHandler(tableOf(ms), nil, datasheetPool().Snapshot)
	return func(ctx context.Context, u mounts.URI) ([]byte, error) {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/"+wasmengine.SpecsPath(u), nil))
		switch rec.Code {
		case http.StatusOK:
			return rec.Body.Bytes(), nil
		case http.StatusNotFound:
			return nil, wasmengine.ErrNoSpecs
		}
		return nil, fmt.Errorf("/specs/: %d %s", rec.Code, rec.Body.String())
	}
}
