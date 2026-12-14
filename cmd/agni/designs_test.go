package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"connectrpc.com/connect"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// runDesigns runs `agni designs <args> --remote url` and returns what it printed.
func runDesigns(t *testing.T, url string, args ...string) (string, error) {
	t.Helper()
	cmd := designsCmd()
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	// No person answers a test's push, as on a server with no terminal.
	cmd.SetIn(strings.NewReader(""))
	cmd.SetArgs(append(args, "--remote", url))
	err := cmd.ExecuteContext(context.Background())
	return out.String(), err
}

func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for p, body := range files {
		dst := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dst, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

// A KiCad folder pushes as a schematic artifact holding the root and its sheets, and a board
// artifact. A design.yaml there sets the title (agni issue 1696). Its series is a label from before
// series, which titles the series push makes and records there (agni issue 2432).
func TestPushKeepsAKiCadFolderAsASchematicAndABoard(t *testing.T) {
	ctx := context.Background()
	srv := storeServer(t, t.TempDir())
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{
		"design.yaml":     "name: bb-1.1.3\ntitle: Baseboard 1.1.3\nseries: bb\nentry: bb.kicad_sch\nintent:\n  components:\n    J1: {exposure: internal}\n",
		"bb.kicad_pro":    "{}",
		"bb.kicad_sch":    `(kicad_sch (sheet (property "Sheetname" "Power") (property "Sheetfile" "power.kicad_sch")))`,
		"power.kicad_sch": "(kicad_sch)",
		"bb.kicad_pcb":    "(kicad_pcb)",
		"README.md":       "notes",
		".git/config":     "hidden",
	})
	out, err := runDesigns(t, srv.URL, "push", dir, "--yes")
	if err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	if !strings.Contains(out, "not kept, as no reader opens them: README.md") {
		t.Errorf("push output does not name README.md as not sent:\n%s", out)
	}
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL)
	d, err := designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: "designs/bb-1.1.3"})
	if err != nil {
		t.Fatal(err)
	}
	if d.GetTitle() != "Baseboard 1.1.3" || !strings.HasPrefix(d.GetSeries(), "series/s") || d.GetRevision() != 1 ||
		!inUploads("bb-1.1.3", "schematic/bb.kicad_sch").MatchString(d.GetEntryUri()) ||
		len(d.GetCompanionUris()) != 1 || d.GetCompanionUris()[0] != d.GetUri()+"/board/bb.kicad_pcb" {
		t.Errorf("pushed design = %v; want the descriptor's title, @1 of a series of its own, the root sheet as entry and the board as companion", d)
	}
	// The label bb, from before series, titles the series push made, and design.yaml now names it.
	if got := readFile(t, filepath.Join(dir, "design.yaml")); !strings.Contains(got, "series: "+d.GetSeries()+"\n") || strings.Contains(got, "series: bb") {
		t.Errorf("design.yaml after the push = %q; want its series label replaced by %s", got, d.GetSeries())
	}
	list, err := designs.ListArtifacts(ctx, &webapi.ListArtifactsRequest{Parent: "designs/bb-1.1.3"})
	if err != nil || len(list.GetArtifacts()) != 2 {
		t.Fatalf("artifacts = %v, %v; want board and schematic", list, err)
	}
	var sch []string
	for _, f := range list.GetArtifacts()[1].GetFiles() {
		sch = append(sch, f.GetPath())
	}
	if !slices.Equal(sch, []string{"bb.kicad_pro", "bb.kicad_sch", "power.kicad_sch"}) {
		t.Errorf("schematic artifact holds %v; want the project file, the root and its sheet", sch)
	}

	// A second push saves revision 2 with the new board, and revision 1 keeps the old one.
	writeFiles(t, dir, map[string]string{"bb.kicad_pcb": "(kicad_pcb rev2)"})
	before := list.GetArtifacts()[0].GetFiles()[0].GetSha256()
	if out, err := runDesigns(t, srv.URL, "push", dir); err != nil || !strings.Contains(out, "append revision 2 to bb ("+d.GetSeries()+")") {
		t.Fatalf("second push = %q, %v; want revision 2 of %s", out, err, d.GetSeries())
	}
	two, err := designs.GetDesign(ctx, &webapi.GetDesignRequest{Name: d.GetSeries() + "@2"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := designs.GetArtifact(ctx, &webapi.GetArtifactRequest{Name: two.GetName() + "/artifacts/board"})
	if err != nil || b.GetFiles()[0].GetSha256() == before {
		t.Errorf("revision 2's board = %v, %v; want its new contents", b, err)
	}
	if a, err := designs.GetArtifact(ctx, &webapi.GetArtifactRequest{Name: "designs/bb-1.1.3/artifacts/board"}); err != nil || a.GetFiles()[0].GetSha256() != before {
		t.Errorf("revision 1's board after the second push = %v, %v; want it unchanged", a, err)
	}
}

func TestPushRefusesAFolderHoldingTwoDesigns(t *testing.T) {
	srv := storeServer(t, t.TempDir())
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"alpha.edn": "(edif alpha)", "beta.edn": "(edif beta)"})
	out, err := runDesigns(t, srv.URL, "push", dir, "--new-series", "--id", "two")
	if err == nil || !strings.Contains(err.Error(), "hold 2 designs") {
		t.Errorf("push of two designs = %v\n%s; want a refusal naming both", err, out)
	}
	if out, err := runDesigns(t, srv.URL, "get", "two"); err == nil {
		t.Errorf("a refused push left designs/two behind:\n%s", out)
	}
}

// put sends one artifact, a folder by its relative paths, and replaces it whole.
func TestPutReplacesAnArtifactWhole(t *testing.T) {
	ctx := context.Background()
	srv := storeServer(t, t.TempDir())
	labSeries(t, srv.URL)
	if out, err := runDesigns(t, srv.URL, "create", "mul", "--series", "series/lab"); err != nil || !strings.Contains(out, "series/lab@1") {
		t.Fatalf("create = %q, %v; want designs/mul as series/lab@1", out, err)
	}
	first, second := t.TempDir(), t.TempDir()
	writeFiles(t, first, map[string]string{"mul.kicad_sch": `(kicad_sch (sheet (property "Sheetfile" "sub/a.kicad_sch")))`, "sub/a.kicad_sch": "(kicad_sch)"})
	writeFiles(t, second, map[string]string{"mul.kicad_sch": "(kicad_sch)"})
	for _, dir := range []string{first, second} {
		if out, err := runDesigns(t, srv.URL, "replace", "mul", "schematic", dir); err != nil {
			t.Fatalf("put %s: %v\n%s", dir, err, out)
		}
	}
	a, err := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.URL).GetArtifact(ctx, &webapi.GetArtifactRequest{Name: "designs/mul/artifacts/schematic"})
	if err != nil || len(a.GetFiles()) != 1 || a.GetFiles()[0].GetPath() != "mul.kicad_sch" {
		t.Errorf("schematic after the second put = %v, %v; want only mul.kicad_sch, the first put's sheet gone", a, err)
	}
	out, err := runDesigns(t, srv.URL, "get", "mul")
	if err != nil || !strings.Contains(out, "series/lab@1") || !strings.Contains(out, "designs/mul/artifacts/schematic\tschematic\tentry mul.kicad_sch") {
		t.Errorf("get = %v\n%s; want the series and the schematic artifact", err, out)
	}
	if out, err := runDesigns(t, srv.URL, "rm", "mul", "schematic"); err != nil {
		t.Fatalf("rm artifact: %v\n%s", err, out)
	}
	if out, err := runDesigns(t, srv.URL, "artifacts", "mul"); err != nil || strings.TrimSpace(out) != "" {
		t.Errorf("artifacts after rm = %q, %v; want none", out, err)
	}
}

// put --type sends expect_type, so a schematic put as a board is refused and nothing is written
// (agni issue 2217).
func TestPutTypeRefusesFilesOfAnotherType(t *testing.T) {
	srv := storeServer(t, t.TempDir())
	if out, err := runDesigns(t, srv.URL, "create", "ty"); err != nil {
		t.Fatalf("create: %v\n%s", err, out)
	}
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"ty.kicad_sch": "(kicad_sch)"})
	out, err := runDesigns(t, srv.URL, "replace", "ty", "board", dir, "--type", "board")
	if err == nil || !strings.Contains(err.Error(), "read as a schematic, from ty.kicad_sch, not a board") {
		t.Errorf("put --type board of a schematic = %v\n%s; want the server's refusal naming what it read as", err, out)
	}
	if out, err := runDesigns(t, srv.URL, "artifacts", "ty"); err != nil || strings.TrimSpace(out) != "" {
		t.Errorf("artifacts after the refused put = %q, %v; want none", out, err)
	}
	if out, err := runDesigns(t, srv.URL, "replace", "ty", "schematic", dir, "--type", "schematic"); err != nil {
		t.Errorf("put --type schematic of a schematic: %v\n%s", err, out)
	}
	out, err = runDesigns(t, srv.URL, "replace", "ty", "x", dir, "--type", "bom")
	if err == nil || !strings.Contains(err.Error(), "--type takes schematic, board, netlist, symbols, params or other") {
		t.Errorf("put --type bom = %v\n%s; want a refusal listing the types put takes", err, out)
	}
}

// A push whose import the server answers UNAVAILABLE, as when its bucket reset a connection, makes
// the import again rather than failing the push, and gives up after unavailableTries (agni issue
// 2476). Any other answer is returned at once.
func TestRetryUploadMakesAnUnavailableWriteAgain(t *testing.T) {
	pause := unavailablePause
	unavailablePause = time.Millisecond
	t.Cleanup(func() { unavailablePause = pause })
	write := func(fails int, code connect.Code) (func() (string, error), *int) {
		calls := 0
		return func() (string, error) {
			calls++
			if calls <= fails {
				return "", connect.NewError(code, errors.New("mounts: source unavailable: s3://agni/uploads: connection reset by peer"))
			}
			return "imported", nil
		}, &calls
	}
	ctx := context.Background()
	w, calls := write(2, connect.CodeUnavailable)
	if out, err := retryUpload(ctx, nil, fileSet{}, w); err != nil || out != "imported" || *calls != 3 {
		t.Errorf("two UNAVAILABLE answers then success = %q, %v after %d calls; want imported after 3", out, err, *calls)
	}
	w, calls = write(unavailableTries+5, connect.CodeUnavailable)
	if _, err := retryUpload(ctx, nil, fileSet{}, w); connect.CodeOf(err) != connect.CodeUnavailable || *calls != unavailableTries {
		t.Errorf("a server that stays UNAVAILABLE = %v after %d calls; want UNAVAILABLE after %d", err, *calls, unavailableTries)
	}
	w, calls = write(1, connect.CodeInvalidArgument)
	if _, err := retryUpload(ctx, nil, fileSet{}, w); connect.CodeOf(err) != connect.CodeInvalidArgument || *calls != 1 {
		t.Errorf("an INVALID_ARGUMENT answer = %v after %d calls; want it returned after 1", err, *calls)
	}
}
