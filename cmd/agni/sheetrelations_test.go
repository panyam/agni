package main

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/checks"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
)

// `agni query` answers the sheet relations on a KiCad hierarchy, where GND has a ground symbol on
// both sheets (agni issue 2591). Before, each was an unknown relation.
func TestQueryAnswersTheSheetsThatDrawANet(t *testing.T) {
	out, err := runAgni(t, "query", jetsonCut, `net.sheet("GND", ?s) => ?s`, "--format", "csv")
	if err != nil {
		t.Fatal(err)
	}
	for _, sheet := range []string{"/Power", "/USB Debug, PD"} {
		if !strings.Contains(out, sheet) {
			t.Errorf("net.sheet(GND) printed\n%s\nwithout %s", out, sheet)
		}
	}
	out, err = runAgni(t, "query", jetsonCut, `component.sheet(?r, "/Power") => ?r`, "--format", "csv")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "U6") || strings.Contains(out, "R119") {
		t.Errorf("component.sheet on /Power printed\n%s\nwant U6 and not R119, which /USB Debug, PD draws", out)
	}
}

// On a KiCad hierarchy each relation answers the sheets LocateSubjects answers for every component,
// net and pin, from a server that reads the drawing and from one that reads its sheet parts.
func TestSheetRelationsAnswerWhatLocateSubjectsAnswersOnJetson(t *testing.T) {
	abs, err := filepath.Abs("../../examples/cross-probe-project")
	if err != nil {
		t.Fatal(err)
	}
	const uri = "mount://j/boards/jetson-cut/jetson-cut.kicad_sch"
	subjects, _, _ := locateSubjects(t, filepath.Join(jetsonCut, "jetson-cut.kicad_sch"))
	for _, parts := range []bool{false, true} {
		ctx := context.Background()
		s := serveAnswers(t, viewerOpts{extraMounts: []mounts.Mount{mountset.Folder("j", abs)}, parts: parts})
		snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
		view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
		queries := webapiconnect.NewQueryServiceClient(http.DefaultClient, s.url)
		snap, err := snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: uri}})
		if err != nil {
			t.Fatal(err)
		}
		loc, err := view.LocateSubjects(ctx, &webapi.LocateSubjectsRequest{Snapshot: snap.GetName(), Subjects: subjects})
		if err != nil {
			t.Fatal(err)
		}
		var want []string
		for _, l := range loc.GetSubjects() {
			sub := l.GetSubject()
			for _, sheet := range l.GetSheetIds() {
				want = append(want, sub.GetKind()+"|"+sub.GetRef()+"|"+sub.GetPin()+"|"+sheet)
			}
		}
		slices.Sort(want)
		want = slices.Compact(want)
		var got []string
		for _, q := range []string{
			`component.sheet(?r, ?s), ?k = "component", ?p = "" => ?k, ?r, ?p, ?s`,
			`net.sheet(?n, ?s), ?k = "net", ?p = "" => ?k, ?n, ?p, ?s`,
			`pin.sheet(?r, ?p, ?s), pin.net(?r, ?p, ?_), ?k = "pin" => ?k, ?r, ?p, ?s`,
		} {
			resp, err := queries.RunQuery(ctx, &webapi.RunQueryRequest{Snapshot: snap.GetName(), Query: q, OmitLocations: true})
			if err != nil {
				t.Fatalf("parts %v: %s: %v", parts, q, err)
			}
			for _, row := range resp.GetRows() {
				got = append(got, strings.Join(row.GetCells(), "|"))
			}
		}
		slices.Sort(got)
		got = slices.Compact(got)
		s.stop()
		if len(want) < 80 || !slices.Contains(want, "net|GND||/Power") || !slices.Contains(want, "net|GND||/USB Debug, PD") {
			t.Fatalf("parts %v: LocateSubjects placed %d subjects %d times, without GND on both sheets", parts, len(subjects), len(want))
		}
		if !slices.Equal(got, want) {
			t.Errorf("parts %v: the relations answer %d placements and LocateSubjects %d\nrelations: %v\nlocate:    %v", parts, len(got), len(want), got, want)
		}
	}
}

// The cross-probe project's where-drawn set answers every query it holds.
func TestTheWhereDrawnSetAnswers(t *testing.T) {
	out, err := runAgni(t, "query", "../../examples/cross-probe-project/boards/jetson-cut", "--set", "../../examples/cross-probe-project/where-drawn.yaml", "--format", "markdown")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	for _, want := range []string{"Sheets GND crosses", "/USB Debug, PD", "C261", "U61", "Copper layers per part on the Power sheet", "TP76"} {
		if !strings.Contains(out, want) {
			t.Errorf("the set printed\n%s\nwithout %q", out, want)
		}
	}
}

// board.mount_layer answers the copper layer LocateSubjects answers for each part on the board, on a
// side the board view turns to, from a server that reads the board and one that reads its parts
// (agni issue 2591). The cut's README lists eleven parts on the back.
func TestBoardMountLayerAnswersWhatLocateSubjectsAnswers(t *testing.T) {
	abs, err := filepath.Abs("../../examples/cross-probe-project")
	if err != nil {
		t.Fatal(err)
	}
	const uri = "mount://j/boards/jetson-cut/jetson-cut.kicad_sch"
	all, _, _ := locateSubjects(t, filepath.Join(jetsonCut, "jetson-cut.kicad_sch"))
	var parts []*checks.Subject
	for _, s := range all {
		if s.GetKind() == "component" {
			parts = append(parts, s)
		}
	}
	back := []string{"C133", "C134", "C135", "C261", "C30", "C34", "C38", "C44", "Q5", "U6", "U61"}
	for _, fromParts := range []bool{false, true} {
		ctx := context.Background()
		s := serveAnswers(t, viewerOpts{extraMounts: []mounts.Mount{mountset.Folder("j", abs)}, parts: fromParts})
		snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, s.url)
		view := webapiconnect.NewDesignViewServiceClient(http.DefaultClient, s.url)
		queries := webapiconnect.NewQueryServiceClient(http.DefaultClient, s.url)
		snap, err := snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: uri}})
		if err != nil {
			t.Fatal(err)
		}
		loc, err := view.LocateSubjects(ctx, &webapi.LocateSubjectsRequest{Snapshot: snap.GetName(), Subjects: parts, Board: true})
		if err != nil {
			t.Fatal(err)
		}
		var want []string
		side := map[string]string{}
		for _, l := range loc.GetSubjects() {
			for _, ly := range l.GetBoardLayers() {
				want = append(want, l.GetSubject().GetRef()+"|"+ly)
			}
			side[l.GetSubject().GetRef()] = l.GetBoardSide()
		}
		slices.Sort(want)
		rows := func(q string) []string {
			resp, err := queries.RunQuery(ctx, &webapi.RunQueryRequest{Snapshot: snap.GetName(), Query: q, OmitLocations: true})
			if err != nil {
				t.Fatalf("parts %v: %s: %v", fromParts, q, err)
			}
			var out []string
			for _, row := range resp.GetRows() {
				out = append(out, strings.Join(row.GetCells(), "|"))
			}
			slices.Sort(out)
			return out
		}
		got := rows(`board.mount_layer(?r, ?l) => ?r, ?l`)
		bottom := rows(`board.mount_layer(?r, "B.Cu") => ?r`)
		s.stop()
		if len(parts) != 19 || len(want) != 19 {
			t.Fatalf("parts %v: LocateSubjects placed %d of %d parts on a board layer, want all 19", fromParts, len(want), len(parts))
		}
		if !slices.Equal(got, want) {
			t.Errorf("parts %v: board.mount_layer answers\n%v\nand LocateSubjects\n%v", fromParts, got, want)
		}
		if !slices.Equal(bottom, back) {
			t.Errorf("parts %v: the bottom parts are %v, want %v", fromParts, bottom, back)
		}
		for _, r := range bottom {
			if side[r] != "back" {
				t.Errorf("parts %v: %s mounts on B.Cu and LocateSubjects puts it on the %q side", fromParts, r, side[r])
			}
		}
	}
}
