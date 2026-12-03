package odb

import (
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

// docJob is the inch-job fixture with four DOCUMENT layers added after its own, three in the MISC
// context, as Allegro's export writes them, and one in the BOARD context. Each draws one line and
// one text. source names the job's producer in misc/info.
func docJob(t *testing.T, source string) fstest.MapFS {
	t.Helper()
	job := inchJobCopy(t)
	matrix := string(job["matrix/matrix"].Data)
	for i, l := range []struct{ context, name string }{
		{"MISC", "ASSY_TOP"}, {"MISC", "DRILL-1-6"}, {"MISC", "OUTLINE"}, {"BOARD", "NOTES_BOT"},
	} {
		matrix += "\nLAYER {\n    ROW=" + strconv.Itoa(9+i) + "\n    CONTEXT=" + l.context + "\n    TYPE=DOCUMENT\n    NAME=" + l.name + "\n    POLARITY=POSITIVE\n}\n"
		job["steps/pcb/layers/"+strings.ToLower(l.name)+"/features"] = &fstest.MapFile{Data: []byte(
			"UNITS=INCH\n$0 r5\nL 2.0 2.0 2.5 2.0 0 P 0\nT 2.0 2.2 standard P 0 0 0.05 0.06 1.0 '" + l.name + "' 1\n")}
	}
	job["matrix/matrix"] = &fstest.MapFile{Data: []byte(matrix)}
	job["misc/info"] = &fstest.MapFile{Data: []byte("JOB_NAME=inchjob\nUNITS=INCH\nODB_SOURCE=" + source + "\n")}
	return job
}

// A DOCUMENT layer is drawn on a row of its own kind, in either context (agni issue 2079). ODB++
// types an assembly drawing, a drill drawing and a note all DOCUMENT, so the name tells the kind and
// the side. ASSY_TOP is the front assembly drawing, and DRILL-1-6 the drill drawing of the 1-6 span.
func TestADocumentLayerIsDrawnOnARowOfItsKind(t *testing.T) {
	_, g := readJob(t, docJob(t, "Cadence Allegro extract file"))
	lines, texts := map[string]int{}, map[string]int{}
	for _, gr := range g.GetGraphics() {
		lines[gr.GetLayer()]++
	}
	for _, tx := range g.GetTexts() {
		texts[tx.GetLayer()]++
	}
	for _, layer := range []string{"F.ASSY_TOP.Assy", "DRILL-1-6.DrillDwg", "OUTLINE.Doc", "B.NOTES_BOT.Doc"} {
		if lines[layer] != 1 || texts[layer] != 1 {
			t.Errorf("%s draws %d lines and %d texts, want 1 of each", layer, lines[layer], texts[layer])
		}
	}
	if lines["F.SilkS"] != 1 || texts["F.SilkS"] != 1 {
		t.Errorf("the silkscreen draws %d lines and %d texts, want its 1 of each", lines["F.SilkS"], texts["F.SilkS"])
	}
	// The BOARD layer's table row takes the name its graphics carry.
	found := false
	for _, l := range g.GetLayers() {
		if l.GetName() == "B.NOTES_BOT.Doc" {
			found = l.GetKind() == "document"
		}
	}
	if !found {
		t.Errorf("the layer table has no document row B.NOTES_BOT.Doc: %v", g.GetLayers())
	}
}

// A KiCad-written job's DOCUMENT layers are KiCad's own user, fab and courtyard layers, and the KiCad
// board reader leaves a footprint's user-layer drawing out (agni 946). So the reader reads none of
// them as a documentation row, and the job reads as before.
func TestAKiCadJobsDocumentLayersStayUnread(t *testing.T) {
	_, g := readJob(t, docJob(t, "KiCad EDA"))
	for _, gr := range g.GetGraphics() {
		if gr.GetLayer() != "F.SilkS" && gr.GetLayer() != "F.Fab" && gr.GetLayer() != "B.Fab" {
			t.Errorf("a KiCad job draws a graphic on %s", gr.GetLayer())
		}
	}
	for _, tx := range g.GetTexts() {
		if tx.GetLayer() != "F.SilkS" {
			t.Errorf("a KiCad job draws text on %s", tx.GetLayer())
		}
	}
}
