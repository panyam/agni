package main

import (
	"context"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/mountset"
)

// padLayerAnswers is what a server answers for the pad-layer relations on one design: the part
// layers, the pin layers and the mount layers, each as sorted "|"-joined rows.
type padLayerAnswers struct {
	part, pin, mount []string
}

// askPadLayers ingests uri on the server at url and asks the three board relations.
func askPadLayers(t *testing.T, url, uri string) padLayerAnswers {
	t.Helper()
	ctx := context.Background()
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, url)
	queries := webapiconnect.NewQueryServiceClient(http.DefaultClient, url)
	snap, err := snaps.Ingest(ctx, &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Uri: uri}, ReadBoard: true})
	if err != nil {
		t.Fatal(err)
	}
	rows := func(q string) []string {
		resp, err := queries.RunQuery(ctx, &webapi.RunQueryRequest{Snapshot: snap.GetName(), Query: q, OmitLocations: true})
		if err != nil {
			t.Fatalf("%s: %s: %v", uri, q, err)
		}
		var out []string
		for _, row := range resp.GetRows() {
			out = append(out, strings.Join(row.GetCells(), "|"))
		}
		slices.Sort(out)
		return out
	}
	return padLayerAnswers{
		part:  rows(`board.part_layer(?r, ?l) => ?r, ?l`),
		pin:   rows(`board.pin_layer(?r, ?p, ?l) => ?r, ?p, ?l`),
		mount: rows(`board.mount_layer(?r, ?l) => ?r, ?l`),
	}
}

// A serve replica answers board.part_layer and board.pin_layer from the board's parts, as a server
// that parses the board answers them (agni issue 2598). The first server over an answers store writes
// the parts. The second reads them back and builds and restores no parsed board. On jetson-cut every
// part is SMD, so its one part layer is its mount layer. On the chamfer board J2 is through-hole and
// mounted on the bottom, so its pads touch all four copper layers while it mounts on B.Cu alone.
func TestAServeReplicaAnswersPadLayersFromTheBoardsParts(t *testing.T) {
	cross, err := filepath.Abs("../../examples/cross-probe-project")
	if err != nil {
		t.Fatal(err)
	}
	kicad, err := filepath.Abs("../../readers/kicad/testdata")
	if err != nil {
		t.Fatal(err)
	}
	ms := []mounts.Mount{mountset.Folder("j", cross), mountset.Folder("k", kicad)}
	designs := []string{"mount://j/boards/jetson-cut/jetson-cut.kicad_sch", "mount://k/board_chamfer.kicad_pcb"}

	parsing := serveAnswers(t, viewerOpts{extraMounts: ms})
	var want []padLayerAnswers
	for _, uri := range designs {
		want = append(want, askPadLayers(t, parsing.url, uri))
	}
	if built, _ := parsing.cache.Tally("board"); built == 0 {
		t.Errorf("the parsing server built no parsed board, so it cannot stand for one that parses")
	}
	parsing.stop()

	dir := filepath.Join(t.TempDir(), "answers")
	o := viewerOpts{extraMounts: ms, answers: openAnswers(t, dir), answersVersion: "test-1", parts: true, partsURL: "file:///" + filepath.ToSlash(dir)}
	writer := serveAnswers(t, o)
	for _, uri := range designs {
		askPadLayers(t, writer.url, uri)
	}
	writer.stop()
	replica := serveAnswers(t, o)
	var got []padLayerAnswers
	for _, uri := range designs {
		got = append(got, askPadLayers(t, replica.url, uri))
	}
	if built, restored := replica.cache.Tally("board"); built != 0 || restored != 0 {
		t.Errorf("the replica built %d and restored %d parsed boards, want neither, since the parts answer", built, restored)
	}
	if _, restored := replica.cache.Tally("boardparts"); restored == 0 {
		t.Errorf("the replica restored no board part catalog, so the parts did not answer")
	}

	jetson, chamfer := want[0], want[1]
	if len(jetson.part) != 19 || len(jetson.mount) != 19 || len(jetson.pin) < 40 {
		t.Fatalf("jetson-cut: %d part layers, %d mount layers, %d pin layers; want 19, 19 and a pin layer for each pad", len(jetson.part), len(jetson.mount), len(jetson.pin))
	}
	if !slices.Equal(jetson.part, jetson.mount) {
		t.Errorf("jetson-cut is all SMD, so each part's one part layer is its mount layer\npart:  %v\nmount: %v", jetson.part, jetson.mount)
	}
	mountOf := map[string]string{}
	for _, r := range jetson.mount {
		ref, layer, _ := strings.Cut(r, "|")
		mountOf[ref] = layer
	}
	for _, r := range jetson.pin {
		f := strings.Split(r, "|")
		if mountOf[f[0]] != f[2] {
			t.Errorf("jetson-cut: pin %s.%s touches %s, want its side's layer %s", f[0], f[1], f[2], mountOf[f[0]])
		}
	}
	all := []string{"B.Cu", "F.Cu", "In1.Cu", "In2.Cu"}
	var j2 []string
	for _, r := range chamfer.part {
		if ref, layer, _ := strings.Cut(r, "|"); ref == "J2" {
			j2 = append(j2, layer)
		}
	}
	if !slices.Equal(j2, all) {
		t.Errorf("chamfer board: J2's part layers are %v, want every copper layer %v", j2, all)
	}
	if !slices.Contains(chamfer.mount, "J2|B.Cu") {
		t.Errorf("chamfer board: mount layers %v, want J2 on B.Cu", chamfer.mount)
	}
	if want := []string{"J2|3|B.Cu", "J2|3|F.Cu", "J2|3|In1.Cu", "J2|3|In2.Cu"}; !isSubset(want, chamfer.pin) {
		t.Errorf("chamfer board: pin layers %v, want J2's pin 3 on every copper layer", chamfer.pin)
	}
	for i, uri := range designs {
		if !slices.Equal(got[i].part, want[i].part) || !slices.Equal(got[i].pin, want[i].pin) || !slices.Equal(got[i].mount, want[i].mount) {
			t.Errorf("%s: the replica answers\n%+v\nand the parsing server\n%+v", uri, got[i], want[i])
		}
	}
}

func isSubset(sub, of []string) bool {
	for _, s := range sub {
		if !slices.Contains(of, s) {
			return false
		}
	}
	return true
}
