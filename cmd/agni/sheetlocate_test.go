package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/checks"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/readers/formats"
)

// locateDesign is a design the locating answers are compared on: its URI on the server, and its
// netlist on disk, which names every subject to locate.
type locateDesign struct {
	uri, path string
}

// Every answer that places a subject on sheets reads the same from a server with parts as from one
// that reads the drawing (agni issue 2334): locating each component, pin and net, a check run's
// badges, its report, a query's cells, a trace, a walk, a review where a checklist applies, and a diff
// of two EDIF revisions, and a packed highlight of each sheet. Jetson is the KiCad hierarchy, rev-a
// and rev-b the EDIF designs, the tutorial's gateway the design with checklists, and shared-net-name
// the EDIF drawing whose two nets share a name (agni issue 1208).
func TestLocatingAnswersTheSameFromPartsAsFromTheDrawing(t *testing.T) {
	examples, err := filepath.Abs("../../examples/common/boards")
	if err != nil {
		t.Fatal(err)
	}
	ms := append(samplesMount(t, "boards/jetson-agx-thor-baseboard"), mountset.Folder("e", examples))
	ms = append(ms, tutorialMount(t)...)
	edif, err := filepath.Abs("../../readers/edif/testdata")
	if err != nil {
		t.Fatal(err)
	}
	ms = append(ms, mountset.Folder("x", edif))
	designs := []locateDesign{
		{"mount://s/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch", "../../tools/samples/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch"},
		{"mount://e/rev-a.edn", "../../examples/common/boards/rev-a.edn"},
		{"mount://e/rev-b.edn", "../../examples/common/boards/rev-b.edn"},
		{"mount://tut/boards/gateway", "../../examples/tutorial-project/boards/gateway/gateway.edn"},
		{"mount://x/shared-net-name.eds", "../../readers/edif/testdata/shared-net-name.eds"},
	}
	answers := map[bool]map[string]string{}
	for _, on := range []bool{false, true} {
		answers[on] = locateAnswers(t, ms, designs, on)
	}
	names := make([]string, 0, len(answers[false]))
	for name := range answers[false] {
		names = append(names, name)
	}
	sort.Strings(names)
	reviews := 0
	for _, name := range names {
		if strings.HasSuffix(name, " review") {
			reviews++
		}
	}
	highlights := 0
	for _, name := range names {
		if strings.Contains(name, " highlight ") {
			highlights++
		}
	}
	if len(names) < 5*6+1 || reviews == 0 || highlights < 19 {
		t.Fatalf("collected %d answers, %d reviews and %d sheet highlights, want six for each of five designs, a diff, a review, and a highlight on each sheet", len(names), reviews, highlights)
	}
	jetson := answers[false][designs[0].uri+" locate"]
	if n := strings.Count(jetson, `"sheetIds"`); n < 1000 {
		t.Fatalf("Jetson's locate answer places %d subjects on sheets, want over a thousand", n)
	}
	for _, name := range names {
		if a, b := answers[false][name], answers[true][name]; a != b {
			t.Errorf("%s answers differently from parts than from the drawing:\n%s", name, firstDiff(a, b))
		}
	}
}

// locateAnswers asks a server with parts on or off every question that locates, for each design,
// and returns each answer as normalized JSON by name.
func locateAnswers(t *testing.T, ms []mounts.Mount, designs []locateDesign, parts bool) map[string]string {
	t.Helper()
	ctx := context.Background()
	s := serveAnswers(t, viewerOpts{extraMounts: ms, parts: parts})
	defer s.stop()
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
	view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
	check := webapiconnect.NewCheckServiceClient(http.DefaultClient, s.url)
	query := webapiconnect.NewQueryServiceClient(http.DefaultClient, s.url)
	diff := webapiconnect.NewDiffServiceClient(http.DefaultClient, s.url)
	review := webapiconnect.NewReviewServiceClient(http.DefaultClient, s.url)
	out := map[string]string{}
	keep := func(name string, m proto.Message, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("parts %v: %s: %v", parts, name, err)
		}
		out[name] = normalized(t, m)
	}
	snapOf := map[string]string{}
	for _, d := range designs {
		snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: d.uri}}))
		if err != nil {
			t.Fatal(err)
		}
		sn := snap.Msg.GetName()
		snapOf[d.uri] = sn
		subjects, from, to := locateSubjects(t, d.path)
		if len(subjects) < 10 {
			t.Fatalf("%s names %d subjects, too few to compare", d.uri, len(subjects))
		}
		loc, err := view.LocateSubjects(ctx, connect.NewRequest(&webapi.LocateSubjectsRequest{Snapshot: sn, Subjects: subjects}))
		keep(d.uri+" locate", loc.Msg, err)
		run, err := check.CheckDesign(ctx, connect.NewRequest(&webapi.CheckDesignRequest{Snapshot: sn}))
		keep(d.uri+" check", run.Msg, err)
		rep, err := check.GetCheckReport(ctx, connect.NewRequest(&webapi.GetCheckReportRequest{Snapshot: sn}))
		keep(d.uri+" report", rep.Msg, err)
		q, err := query.RunQuery(ctx, connect.NewRequest(&webapi.RunQueryRequest{Snapshot: sn, Query: `component.class(?c, "capacitor") => ?c`}))
		keep(d.uri+" query", q.Msg, err)
		tr, err := view.TraceDesign(ctx, connect.NewRequest(&webapi.TraceDesignRequest{Snapshot: sn, From: from, To: to, Hops: 4}))
		keep(d.uri+" trace", tr.Msg, err)
		w, err := view.WalkDesign(ctx, connect.NewRequest(&webapi.WalkDesignRequest{Snapshot: sn, From: from, Hops: 3}))
		keep(d.uri+" walk", w.Msg, err)
		// A packed highlight of every sheet, over every net by name and by id, and every part, reads
		// the sheet's part (agni issue 2334).
		spec := &geom.HighlightSpec{}
		for _, sub := range subjects {
			switch sub.GetKind() {
			case "component":
				spec.Components = append(spec.Components, sub.GetRef())
			case "net":
				spec.Nets = append(spec.Nets, sub.GetRef())
				if sub.GetNetId() != "" {
					spec.NetIds = append(spec.NetIds, sub.GetNetId())
				}
			}
		}
		byID := &geom.HighlightSpec{NetIds: spec.GetNetIds()}
		sum, err := view.GetSummary(ctx, connect.NewRequest(&webapi.GetSummaryRequest{Snapshot: sn}))
		if err != nil {
			t.Fatal(err)
		}
		for _, sh := range sum.Msg.GetSheets() {
			if sh.GetId() == "board" {
				continue
			}
			hl, err := view.HighlightSheet(ctx, connect.NewRequest(&webapi.HighlightSheetRequest{Snapshot: sn, Sheet: sh.GetId(), Format: webapi.SheetFormat_SHEET_FORMAT_PACKED, Specs: []*geom.HighlightSpec{spec, byID}}))
			keep(d.uri+" highlight "+sh.GetId(), hl.Msg, err)
		}
		lists, err := review.ListChecklists(ctx, connect.NewRequest(&webapi.ListChecklistsRequest{Snapshot: sn}))
		if err != nil {
			t.Fatal(err)
		}
		if len(lists.Msg.GetChecklists()) == 0 {
			continue
		}
		rv, err := review.CreateReview(ctx, connect.NewRequest(&webapi.CreateReviewRequest{Snapshot: sn, Manifest: lists.Msg.GetChecklists()[0].GetManifest(), ValidateOnly: true}))
		keep(d.uri+" review", rv.Msg, err)
	}
	df, err := diff.DiffDesigns(ctx, connect.NewRequest(&webapi.DiffDesignsRequest{ASnapshot: snapOf[designs[1].uri], BSnapshot: snapOf[designs[2].uri]}))
	keep("diff rev-a rev-b", df.Msg, err)
	return out
}

// locateSubjects reads a design's netlist and names every component, pin and net to locate, and
// two pins on one net for a trace and a walk.
func locateSubjects(t *testing.T, path string) (subjects []*checks.Subject, from, to *webapi.TraceEndpoint) {
	t.Helper()
	d, err := (&formats.Loader{}).ReadDesign(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range d.GetComponents() {
		subjects = append(subjects, &checks.Subject{Kind: "component", Ref: c.GetRefDes()})
	}
	for _, n := range d.GetNets() {
		subjects = append(subjects, &checks.Subject{Kind: "net", Ref: n.GetName(), NetId: n.GetId()})
		for _, cn := range n.GetConnections() {
			subjects = append(subjects, &checks.Subject{Kind: "pin", Ref: cn.GetComponentRef(), Pin: cn.GetPinRef()})
		}
		if from == nil && len(n.GetConnections()) >= 2 {
			a, b := n.GetConnections()[0], n.GetConnections()[1]
			from = &webapi.TraceEndpoint{RefDes: a.GetComponentRef(), Pin: a.GetPinRef()}
			to = &webapi.TraceEndpoint{RefDes: b.GetComponentRef(), Pin: b.GetPinRef()}
		}
	}
	if from == nil {
		t.Fatalf("%s has no net with two pins to trace", path)
	}
	return subjects, from, to
}

// volatile names the fields that differ between two servers asked the same question: the snapshot's
// random id, and how long and how much work the answer took.
var volatile = regexp.MustCompile(`(?i)(snapshot|took|duration|elapsed|timing|work|millis|_ms$|Ms$|time$)`)

// normalized is m as JSON with its keys sorted and its volatile fields dropped.
func normalized(t *testing.T, m proto.Message) string {
	t.Helper()
	b, err := protojson.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	var v any
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	var strip func(any) any
	strip = func(v any) any {
		switch x := v.(type) {
		case map[string]any:
			for k, e := range x {
				if volatile.MatchString(k) {
					delete(x, k)
					continue
				}
				x[k] = strip(e)
			}
		case []any:
			for i, e := range x {
				x[i] = strip(e)
			}
		}
		return v
	}
	out, err := json.MarshalIndent(strip(v), "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

// firstDiff shows the first line where two answers part.
func firstDiff(a, b string) string {
	al, bl := strings.Split(a, "\n"), strings.Split(b, "\n")
	for i := 0; i < len(al) && i < len(bl); i++ {
		if al[i] != bl[i] {
			lo := max(0, i-3)
			return fmt.Sprintf("line %d:\n drawing: %s\n parts:   %s\n before it:\n%s", i, al[i], bl[i], strings.Join(al[lo:i], "\n"))
		}
	}
	return fmt.Sprintf("one answer is longer: %d lines against %d", len(al), len(bl))
}

// A server with parts that drew every sheet, then ran a check and located subjects, holds no drawing
// and read none for them: it decoded the sheets' index part once (agni issue 2334). A server without
// parts holds the drawing after the check, so the comparison counts something.
func TestACheckOnPartsLocatesFromTheIndexPartAlone(t *testing.T) {
	ctx := context.Background()
	ms := samplesMount(t, "boards/jetson-agx-thor-baseboard")
	const uri = "mount://s/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch"
	for _, on := range []bool{true, false} {
		s := serveAnswers(t, viewerOpts{extraMounts: ms, parts: on})
		snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
		view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
		check := webapiconnect.NewCheckServiceClient(http.DefaultClient, s.url)
		snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: uri}}))
		if err != nil {
			t.Fatal(err)
		}
		sn := snap.Msg.GetName()
		sum, err := view.GetSummary(ctx, connect.NewRequest(&webapi.GetSummaryRequest{Snapshot: sn}))
		if err != nil {
			t.Fatal(err)
		}
		for _, sh := range sum.Msg.GetSheets() {
			if sh.GetId() == "board" {
				continue
			}
			if _, err := view.GetSheet(ctx, connect.NewRequest(&webapi.GetSheetRequest{Snapshot: sn, Sheet: sh.GetId()})); err != nil {
				t.Fatal(err)
			}
		}
		built, restored := s.cache.Tally("geometry")
		run, err := check.CheckDesign(ctx, connect.NewRequest(&webapi.CheckDesignRequest{Snapshot: sn}))
		if err != nil {
			t.Fatal(err)
		}
		subjects, _, _ := locateSubjects(t, "../../tools/samples/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch")
		if _, err := view.LocateSubjects(ctx, connect.NewRequest(&webapi.LocateSubjectsRequest{Snapshot: sn, Subjects: subjects})); err != nil {
			t.Fatal(err)
		}
		placed := 0
		for _, f := range run.Msg.GetFindings() {
			if len(f.GetSheets()) > 0 {
				placed++
			}
		}
		if placed == 0 {
			t.Fatalf("parts %v: the check placed none of its %d findings on a sheet", on, len(run.Msg.GetFindings()))
		}
		b2, r2 := s.cache.Tally("geometry")
		held := 0
		for _, k := range s.cache.HeldByKind() {
			if k.Kind == "geometry" {
				held = k.Entries
			}
		}
		decoded, _ := s.cache.Tally("sheetindexpart")
		if on {
			if b2 != built || r2 != restored || held != 0 {
				t.Errorf("with parts, the check and the locate read the drawing %d times, restored it %d, and %d drawings are held; want none", b2-built, r2-restored, held)
			}
			if decoded != 1 {
				t.Errorf("with parts, the sheets' index part was decoded %d times; want once", decoded)
			}
		} else if held == 0 {
			t.Error("without parts the server holds no drawing after the check, so this test counts nothing")
		}
		s.stop()
	}
}

// A question about one sheet's drawing decodes that sheet's part alone, holds it under the sheets'
// share of the budget while it answers, and keeps nothing after (agni issue 2334): a packed sheet,
// then a packed highlight of it.
func TestOneSheetsQuestionDecodesThatSheetAlone(t *testing.T) {
	ctx := context.Background()
	ms := samplesMount(t, "boards/jetson-agx-thor-baseboard")
	s := serveAnswers(t, viewerOpts{extraMounts: ms, parts: true})
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
	view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
	snap, err := snaps.Ingest(ctx, connect.NewRequest(&webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: "mount://s/boards/jetson-agx-thor-baseboard/jetson-agx-thor-baseboard.kicad_sch"}}))
	if err != nil {
		t.Fatal(err)
	}
	sn := snap.Msg.GetName()
	sum, err := view.GetSummary(ctx, connect.NewRequest(&webapi.GetSummaryRequest{Snapshot: sn}))
	if err != nil {
		t.Fatal(err)
	}
	if len(sum.Msg.GetSheets()) < 10 {
		t.Fatalf("Jetson lists %d sheets, want fifteen", len(sum.Msg.GetSheets()))
	}
	one := sum.Msg.GetSheets()[3].GetId()
	decoded := func() int64 {
		built, _ := s.cache.Tally("sheetpart")
		return built
	}
	if _, err := view.GetSheet(ctx, connect.NewRequest(&webapi.GetSheetRequest{Snapshot: sn, Sheet: one, Format: webapi.SheetFormat_SHEET_FORMAT_PACKED})); err != nil {
		t.Fatal(err)
	}
	if n := decoded(); n != 1 {
		t.Errorf("a packed sheet decoded %d sheet parts; want its own alone", n)
	}
	if _, err := view.HighlightSheet(ctx, connect.NewRequest(&webapi.HighlightSheetRequest{Snapshot: sn, Sheet: one, Format: webapi.SheetFormat_SHEET_FORMAT_PACKED, Specs: []*geom.HighlightSpec{{Nets: []string{"GND"}}}})); err != nil {
		t.Fatal(err)
	}
	if n := decoded(); n != 2 {
		t.Errorf("a packed sheet and a highlight of it decoded %d sheet parts; want one each", n)
	}
	if p := s.cache.Pinned("sheets"); p != 0 {
		t.Errorf("%d bytes of sheet parts are still held after the requests answered; want none", p)
	}
	for _, k := range s.cache.HeldByKind() {
		if (k.Kind == "sheetpart" || k.Kind == "geometry") && k.Entries > 0 {
			t.Errorf("the cache keeps %d %s entries after the requests answered; want none", k.Entries, k.Kind)
		}
	}
}
