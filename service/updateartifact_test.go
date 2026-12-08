package service_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// updateInRounds sends one UpdateArtifact the way the page's Replace does, uploading the contents
// each answer names until nothing is missing. It returns the artifact, and the unread files the first
// round named.
func updateInRounds(t *testing.T, svc *service.DesignService, held blobs, req *webapi.UpdateArtifactRequest, local map[string]string) (*webapi.Artifact, []string, error) {
	t.Helper()
	all := blobs{}
	req.Artifact.Files = all.files(local)
	var unread []string
	for round := 1; round <= 10; round++ {
		a, err := svc.UpdateArtifact(context.Background(), req)
		var bm *service.BlobsMissingError
		if !errors.As(err, &bm) {
			return a, unread, err
		}
		if round == 1 {
			unread = bm.Unread
		}
		for _, h := range bm.Hashes {
			held[h] = all[h]
		}
	}
	t.Fatal("the update took more than 10 rounds")
	return nil, nil, nil
}

func artifactPaths(a *webapi.Artifact) []string {
	var out []string
	for _, f := range a.GetFiles() {
		out = append(out, f.GetPath())
	}
	slices.Sort(out)
	return out
}

// A folder picked to replace a schematic keeps the sheets a reader opens, and its README and build
// output stay behind, as ImportDesignFiles leaves them (agni issue 2212). Symbols and other files
// keep every file, since no reader says which matter.
func TestUpdateArtifactKeepsOnlyTheFilesAReaderOpens(t *testing.T) {
	ctx := context.Background()
	svc, b, _ := designService(t)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb"}); err != nil {
		t.Fatal(err)
	}
	folder := map[string]string{
		"bb.kicad_pro":        "{}",
		"bb.kicad_sch":        `(kicad_sch (sheet (property "Sheetfile" "sub/power.kicad_sch")))`,
		"sub/power.kicad_sch": "(kicad_sch)",
		"README.md":           "notes",
		"build/bb.pdf":        "pdf",
	}
	a, unread, err := updateInRounds(t, svc, b, &webapi.UpdateArtifactRequest{
		Artifact: &webapi.Artifact{Name: "designs/bb/artifacts/schematic"}, AllowMissing: true,
	}, folder)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"bb.kicad_pro", "bb.kicad_sch", "sub/power.kicad_sch"}; !slices.Equal(artifactPaths(a), want) {
		t.Errorf("the schematic holds %v, want %v", artifactPaths(a), want)
	}
	if want := []string{"README.md", "build/bb.pdf"}; !slices.Equal(unread, want) {
		t.Errorf("the first round named %v unread, want %v", unread, want)
	}

	// A board no reader opens stays in the upload beside the README the trim drops, so the store refuses
	// it by name rather than the trim dropping it unseen (agni issue 2218).
	stray := map[string]string{"a.kicad_pcb": "(kicad_pcb)", "job/matrix/matrix": "STEP {\n}\n", "job/steps/pcb/profile": "", "README.md": "notes"}
	_, _, err = updateInRounds(t, svc, b, &webapi.UpdateArtifactRequest{
		Artifact: &webapi.Artifact{Name: "designs/bb/artifacts/board"}, AllowMissing: true,
	}, stray)
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "a.kicad_pcb") {
		t.Errorf("a .kicad_pcb beside an ODB++ job and a README = %v, want ErrInvalidArgument naming a.kicad_pcb", err)
	}

	other := map[string]string{"datasheet.pdf": "pdf", "README.md": "notes"}
	a, _, err = updateInRounds(t, svc, b, &webapi.UpdateArtifactRequest{
		Artifact: &webapi.Artifact{Name: "designs/bb/artifacts/files"}, AllowMissing: true, ExpectType: webapi.ArtifactType_ARTIFACT_TYPE_OTHER,
	}, other)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"README.md", "datasheet.pdf"}; !slices.Equal(artifactPaths(a), want) {
		t.Errorf("other files hold %v, want every file picked, %v", artifactPaths(a), want)
	}
}

// An UpdateArtifact past the server's caps is refused before any contents are asked for, as
// ImportDesignFiles is, and so is a batch whose artifacts together pass them (agni issue 2212).
func TestUpdateArtifactIsHeldToTheImportCaps(t *testing.T) {
	ctx := context.Background()
	svc, _, _ := designService(t)
	svc.WithImportLimits(2, 0)
	if _, err := svc.CreateDesign(ctx, &webapi.CreateDesignRequest{DesignId: "bb"}); err != nil {
		t.Fatal(err)
	}
	three := blobs{}.files(map[string]string{"bb.kicad_sch": "(kicad_sch)", "a.md": "a", "b.md": "b"})
	_, err := svc.UpdateArtifact(ctx, &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: "designs/bb/artifacts/schematic", Files: three}, AllowMissing: true})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "--import-max-files") {
		t.Errorf("three files against a cap of two = %v, want ErrInvalidArgument naming --import-max-files", err)
	}
	two := func(name string) *webapi.UpdateArtifactRequest {
		return &webapi.UpdateArtifactRequest{Artifact: &webapi.Artifact{Name: "designs/bb/artifacts/" + name, Files: blobs{}.files(map[string]string{"x.pdf": name, "y.pdf": name})}, AllowMissing: true, ExpectType: webapi.ArtifactType_ARTIFACT_TYPE_OTHER}
	}
	_, err = svc.BatchUpdateArtifacts(ctx, &webapi.BatchUpdateArtifactsRequest{Parent: "designs/bb", Requests: []*webapi.UpdateArtifactRequest{two("files"), two("files-2")}})
	if !errors.Is(err, service.ErrInvalidArgument) || !strings.Contains(err.Error(), "--import-max-files") {
		t.Errorf("a batch of four files against a cap of two = %v, want ErrInvalidArgument naming --import-max-files", err)
	}
}
