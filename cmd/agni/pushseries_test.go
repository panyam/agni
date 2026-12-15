package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// boardFolder writes a Telesis board with parts R1 up to R<n> into dir, beside design.yaml.
func boardFolder(t *testing.T, dir, entry string, n int, yaml string) {
	t.Helper()
	parts := ""
	for i := 1; i <= n; i++ {
		parts += fmt.Sprintf(" R%d", i)
	}
	body := fmt.Sprintf("$PACKAGES\n'RES' ! 'R0603' ;%s\n$NETS\n'A' ;  R1.1 R%d.1\n$END\n", parts, n)
	writeFiles(t, dir, map[string]string{entry: body, "design.yaml": yaml})
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

var seriesNameRE = regexp.MustCompile(`series/s[a-z2-7]{7}`)

// A first push records its series in design.yaml after asking, later pushes append to it, an
// unchanged folder appends nothing, and a copied folder stops before it lands in the wrong series
// (agni issue 2432).
func TestPushSavesRevisionsIntoTheSeriesItsDesignYAMLRecords(t *testing.T) {
	url := storeServer(t, t.TempDir()).URL
	dv0 := filepath.Join(t.TempDir(), "mb-dv0")
	yaml := "# MotherBoard, first generation\nname: mb\ntitle: MotherBoard DV0\nentry: mb.tel\n"
	boardFolder(t, dv0, "mb.tel", 2, yaml)

	if out, err := runDesigns(t, url, "push", dv0); err == nil || !strings.Contains(err.Error(), "pass --yes") {
		t.Fatalf("a first push with no terminal and no --yes = %q, %v; want it to stop and say --yes", out, err)
	}
	if got := readFile(t, filepath.Join(dv0, "design.yaml")); got != yaml {
		t.Errorf("design.yaml after the refused push = %q; want it unchanged", got)
	}
	if out, _ := runSeries(t, url, "list"); strings.TrimSpace(out) != "" {
		t.Errorf("series after the refused push = %q; want none made", out)
	}

	out, err := runDesigns(t, url, "push", dv0, "--yes")
	series := seriesNameRE.FindString(out)
	if err != nil || series == "" || !strings.Contains(out, "append revision 1 to MotherBoard DV0 ("+series+") in Global") {
		t.Fatalf("the first push = %q, %v; want it to append revision 1 to a new series", out, err)
	}
	if got, want := readFile(t, filepath.Join(dv0, "design.yaml")), yaml+"series: "+series+"\n"; got != want {
		t.Errorf("design.yaml after the first push = %q; want %q, the series line added and nothing else changed", got, want)
	}
	if out, err := runDesigns(t, url, "push", dv0); err != nil || !strings.Contains(out, "nothing changed since "+series+"@1") {
		t.Errorf("a push of the unchanged folder = %q, %v; want nothing appended", out, err)
	}
	boardFolder(t, dv0, "mb.tel", 3, readFile(t, filepath.Join(dv0, "design.yaml")))
	recorded := readFile(t, filepath.Join(dv0, "design.yaml"))
	if out, err := runDesigns(t, url, "push", dv0); err != nil || !strings.Contains(out, "append revision 2 to MotherBoard DV0 ("+series+")") || !strings.Contains(out, "after designs/mb") {
		t.Fatalf("a push after an edit = %q, %v; want revision 2 after designs/mb", out, err)
	}
	if got := readFile(t, filepath.Join(dv0, "design.yaml")); got != recorded {
		t.Errorf("design.yaml after a later push = %q; want it untouched", got)
	}

	// A copy for DV1 carries DV0's series line, and its entry file has a new name.
	dv1 := filepath.Join(t.TempDir(), "mb-dv1")
	boardFolder(t, dv1, "mb-dv1.tel", 3, strings.Replace(recorded, "entry: mb.tel", "entry: mb-dv1.tel", 1))
	if _, err := runDesigns(t, url, "push", dv1); err == nil || !strings.Contains(err.Error(), "looks like another board") || !strings.Contains(err.Error(), "--new-series") {
		t.Fatalf("a push of the copied folder = %v; want the copy guard to stop it", err)
	}
	out, err = runDesigns(t, url, "push", dv1, "--new-series", "--yes", "--title", "MotherBoard DV1")
	dv1Series := seriesNameRE.FindString(strings.Replace(out, series, "", -1))
	if err != nil || dv1Series == "" || !strings.Contains(out, "append revision 1 to MotherBoard DV1") || !strings.Contains(out, "after "+"designs/") {
		t.Fatalf("a push --new-series = %q, %v; want revision 1 of a new series after DV0's latest", out, err)
	}
	if got := readFile(t, filepath.Join(dv1, "design.yaml")); !strings.Contains(got, "series: "+dv1Series+"\n") || strings.Contains(got, series) {
		t.Errorf("the copy's design.yaml = %q; want its series line moved to %s", got, dv1Series)
	}
	if out, err := runSeries(t, url, "get", series); err != nil || strings.Count(out, "\ndesigns/") != 2 {
		t.Errorf("DV0 = %q, %v; want its two revisions and nothing from the copy", out, err)
	}
}

// With a terminal, push asks before writing design.yaml, and a label from before series finds the
// series with that title (agni issue 2432).
func TestPushAsksOnATerminalAndTakesALabelAsATitle(t *testing.T) {
	url := storeServer(t, t.TempDir()).URL
	out, err := runSeries(t, url, "create", "--title", "Legacy")
	if err != nil {
		t.Fatal(err)
	}
	legacy := strings.Fields(out)[0]
	dir := filepath.Join(t.TempDir(), "old")
	boardFolder(t, dir, "mb.tel", 2, "name: old\nentry: mb.tel\nseries: Legacy\n")
	defer func(was func(io.Reader) bool) { isTerminal = was }(isTerminal)
	isTerminal = func(io.Reader) bool { return true }
	cmd := designsCmd()
	var buf strings.Builder
	cmd.SetOut(&buf)
	cmd.SetErr(&buf)
	cmd.SetIn(strings.NewReader("maybe\ny\n"))
	cmd.SetArgs([]string{"push", dir, "--remote", url})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("push = %v\n%s", err, buf.String())
	}
	if strings.Count(buf.String(), "Write \"series: "+legacy+"\"") != 2 || !strings.Contains(buf.String(), "append revision 1 to Legacy ("+legacy+")") {
		t.Errorf("push on a terminal printed %q; want it to ask until answered, then append to %s", buf.String(), legacy)
	}
	if got := readFile(t, filepath.Join(dir, "design.yaml")); got != "name: old\nentry: mb.tel\nseries: "+legacy+"\n" {
		t.Errorf("design.yaml = %q; want the label replaced by %s", got, legacy)
	}
}

// A folder with no design.yaml has nowhere to record a series, so a push of it names one or asks
// for a new one, rather than starting another series on every push (agni issue 2432).
func TestPushOfAFolderWithNoDesignYAMLNeedsASeries(t *testing.T) {
	url := storeServer(t, t.TempDir()).URL
	dir := filepath.Join(t.TempDir(), "bare")
	writeFiles(t, dir, map[string]string{"mb.tel": "$PACKAGES\n'RES' ! 'R0603' ; R1 R2\n$NETS\n'A' ;  R1.1 R2.1\n$END\n"})

	if out, err := runDesigns(t, url, "push", dir); err == nil || !strings.Contains(err.Error(), "--new-series") {
		t.Fatalf("a push with no design.yaml = %q, %v; want it refused, naming --series and --new-series", out, err)
	}
	if out, _ := runSeries(t, url, "list"); strings.TrimSpace(out) != "" {
		t.Errorf("series after the refused push = %q; want none made", out)
	}
	out, err := runDesigns(t, url, "push", dir, "--new-series")
	series := seriesNameRE.FindString(out)
	if err != nil || series == "" || !strings.Contains(out, "pass --series "+series) {
		t.Fatalf("a push --new-series = %q, %v; want revision 1 of a new series, and a note naming it", out, err)
	}
	writeFiles(t, dir, map[string]string{"mb.tel": "$PACKAGES\n'RES' ! 'R0603' ; R1 R2 R3\n$NETS\n'A' ;  R1.1 R3.1\n$END\n"})
	if out, err := runDesigns(t, url, "push", dir, "--series", series); err != nil || !strings.Contains(out, "append revision 2") {
		t.Errorf("a push --series %s = %q, %v; want revision 2 of the same series", series, out, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "design.yaml")); !os.IsNotExist(err) {
		t.Errorf("design.yaml after the pushes: %v; want none written", err)
	}
}

// A new revision starts with its predecessor's artifacts (agni issue 2430), and reads them as the
// predecessor does: its netlist as the entry and its board as a companion (agni issue 2476). The
// store kept each copied artifact's type without its entry, so the revision's entry named the
// netlist's folder, and the preparing that the copy set off failed with no reader for "" files. A
// push of the next revision leaves no failed operation.
func TestARevisionReadsItsPredecessorsArtifactsAsThePredecessorDoes(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	answersDir := filepath.Join(root, "answers")
	srv := serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		answers: openAnswers(t, answersDir), answersVersion: "test-1",
		parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), role: roleBoth,
	})
	gw := filepath.Join(tutorialProject(t), "boards", "gw")
	out, err := runDesigns(t, srv.url, "push", gw, "--id", "gw", "--no-project", "--yes")
	if err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	series := regexp.MustCompile(`series/[a-z0-9]+`).FindString(out)
	if series == "" {
		t.Fatalf("push printed no series:\n%s", out)
	}

	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url)
	d, err := designs.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "gw2", Design: &webapi.Design{Series: series, Predecessor: "designs/gw"}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(d.GetEntryUri(), "/netlist/gateway.edn") || len(d.GetCompanionUris()) != 1 || !strings.HasSuffix(d.GetCompanionUris()[0], "/board/gateway.kicad_pcb") {
		t.Errorf("the revision made from designs/gw = entry %q, companions %v; want its netlist file and its board", d.GetEntryUri(), d.GetCompanionUris())
	}

	writeFiles(t, gw, map[string]string{"gateway.edn": readFile(t, filepath.Join(gw, "gateway.edn")) + "\n"})
	if out, err := runDesigns(t, srv.url, "push", gw, "--id", "gw3", "--series", series, "--yes"); err != nil {
		t.Fatalf("push of the next revision: %v\n%s", err, out)
	}
	ops := webapiconnect.NewOperationServiceClient(http.DefaultClient, srv.url)
	deadline := time.Now().Add(30 * time.Second)
	for {
		all, err := ops.ListOperations(ctx, &webapi.ListOperationsRequest{})
		if err != nil {
			t.Fatal(err)
		}
		settled, failed := 0, []string{}
		for _, o := range all.GetOperations() {
			switch o.GetState() {
			case webapi.OperationState_OPERATION_STATE_DONE:
				settled++
			case webapi.OperationState_OPERATION_STATE_FAILED:
				settled++
				failed = append(failed, o.GetDesign()+": "+o.GetError())
			}
		}
		if settled == len(all.GetOperations()) {
			if len(all.GetOperations()) < 3 {
				t.Fatalf("the pushes left %d operations; want one or more for each of gw, gw2 and gw3", len(all.GetOperations()))
			}
			if len(failed) > 0 {
				t.Errorf("failed operations: %v; want none", failed)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("operations still running after 30s: %v", all.GetOperations())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// A design.yaml push can't write, as in a folder the compose bundle mounts read-only, doesn't stop
// the push. The series is made and the design stored, and a note names the --series that appends
// to it next time (agni issue 2557).
func TestPushOfAFolderWhoseDesignYAMLCantBeWrittenStoresItAnyway(t *testing.T) {
	url := storeServer(t, t.TempDir()).URL
	dir := filepath.Join(t.TempDir(), "ro")
	yaml := "name: ro\nentry: mb.tel\n"
	boardFolder(t, dir, "mb.tel", 2, yaml)
	yamlPath := filepath.Join(dir, "design.yaml")
	if err := os.Chmod(yamlPath, 0o444); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(yamlPath, 0o644) })
	if canWrite(yamlPath) {
		t.Skip("this user can write a 0444 file, as root can, so the read-only case can't be set up")
	}

	out, err := runDesigns(t, url, "push", dir)
	series := seriesNameRE.FindString(out)
	if err != nil || series == "" || !strings.Contains(out, "append revision 1") || !strings.Contains(out, "pass --series "+series) {
		t.Fatalf("a push with a read-only design.yaml = %q, %v; want revision 1 stored and a note naming its series", out, err)
	}
	if got := readFile(t, yamlPath); got != yaml {
		t.Errorf("design.yaml after the push = %q; want it unchanged", got)
	}
	editFolder := func() {
		_ = os.Chmod(yamlPath, 0o644)
		boardFolder(t, dir, "mb.tel", 3, yaml)
		_ = os.Chmod(yamlPath, 0o444)
	}
	editFolder()
	if out, err := runDesigns(t, url, "push", dir, "--series", series); err != nil || !strings.Contains(out, "append revision 2") {
		t.Errorf("a push --series %s = %q, %v; want revision 2 of the same series", series, out, err)
	}
	if out, err := runSeries(t, url, "list"); err != nil || strings.Count(out, "series/") != 1 {
		t.Errorf("series after both pushes = %q, %v; want the one series", out, err)
	}

	// The writable control: the same first push asks for --yes.
	rw := filepath.Join(t.TempDir(), "rw")
	boardFolder(t, rw, "mb.tel", 2, yaml)
	if _, err := runDesigns(t, url, "push", rw); err == nil || !strings.Contains(err.Error(), "pass --yes") {
		t.Errorf("a push with a writable design.yaml = %v; want it to stop and ask for --yes, as before", err)
	}
}
