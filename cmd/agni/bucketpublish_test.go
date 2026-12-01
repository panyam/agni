package main

import (
	"context"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	"connectrpc.com/connect"
	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/panyam/goapplib/storage/connections"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/authgate"
)

func getS3(t *testing.T, c *awss3.Client, key string) string {
	t.Helper()
	out, err := c.GetObject(context.Background(), &awss3.GetObjectInput{Bucket: aws.String("designs"), Key: aws.String(key)})
	if err != nil {
		t.Fatal(err)
	}
	defer out.Body.Close()
	b, _ := io.ReadAll(out.Body)
	return string(b)
}

// The viewer's publish into an S3 mount (agni issues 2005, 2006). The server signs as itself, with
// the AWS default chain, and a write grant names alice. Her mount listing says she can publish and
// mallory's doesn't. She asks which files a publish replaces, sends the contents with UploadBlobs,
// and writes them by hash, each guarded by the version she read. A write against a version that has
// since changed is aborted and writes nothing, and the guarded write lands and moves the design.
func TestPublishingIntoAnS3MountByHashWithGuards(t *testing.T) {
	endpoint, s3c := fakeS3(t)
	putS3(t, s3c, "boards/gw/gw.kicad_sch", []byte("(kicad_sch)"))
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAFAKE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fake-secret")
	t.Setenv("AWS_REGION", "us-east-1")
	dir := t.TempDir()
	store := filepath.Join(dir, "store")
	mint := func(who string) string {
		t.Helper()
		out, err := runCobra(t, tokenCmd(), "create", who, "--store", testStoreURL(t, store))
		if err != nil {
			t.Fatal(err)
		}
		tok, _, _ := strings.Cut(strings.TrimSpace(out), "\n")
		return tok
	}
	alice, mallory := mint("alice"), mint("mallory")
	url := serveViewer(t, viewerOpts{store: testStore(t, store), uploadsDir: filepath.Join(dir, "uploads"), auth: authgate.Tokens,
		s3Endpoint: endpoint, uploadMaxBytes: 1 << 26, writeGrants: []connections.SourceGrant{{Source: "s3://designs/boards", Viewers: []string{"alice"}}}})
	must := func(out string, err error) string {
		t.Helper()
		if err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return out
	}
	t.Setenv(envToken, alice)
	must(runMounts(t, "add", "boards", "s3://designs/boards", "--remote", url))
	must(runDesigns(t, url, "create", "gw"))
	must(runDesigns(t, url, "link", "gw", "schematic", "boards/gw/gw.kicad_sch"))
	before := must(runDesigns(t, url, "artifacts", "gw"))
	if ls := must(runMounts(t, "ls", "--remote", url)); !strings.Contains(ls, "you can publish") {
		t.Errorf("alice's mounts ls = %q; want boards marked as one she can publish into", ls)
	}
	t.Setenv(envToken, mallory)
	if ls := must(runMounts(t, "ls", "--remote", url)); strings.Contains(ls, "you can publish") {
		t.Errorf("mallory's mounts ls = %q; want no mount she can publish into", ls)
	}

	ctx := context.Background()
	ws := webapiconnect.NewWorkspaceServiceClient(http.DefaultClient, url, bearer(alice))
	snaps := webapiconnect.NewSnapshotServiceClient(http.DefaultClient, url, bearer(alice))
	stat, err := ws.StatMountFiles(ctx, connect.NewRequest(&webapi.StatMountFilesRequest{Uri: "mount://boards/gw", Paths: []string{"gw.kicad_sch", "gw.kicad_pcb"}}))
	if err != nil {
		t.Fatal(err)
	}
	sheet, board := stat.Msg.GetFiles()[0].GetVersion(), stat.Msg.GetFiles()[1].GetVersion()
	if sheet == "" || board != "" {
		t.Fatalf("StatMountFiles = %v; want the sheet's ETag and none for the board", stat.Msg.GetFiles())
	}
	up, err := snaps.UploadBlobs(ctx, connect.NewRequest(&webapi.UploadBlobsRequest{Contents: [][]byte{[]byte("(kicad_sch (version 2))"), []byte("(kicad_pcb)")}}))
	if err != nil {
		t.Fatal(err)
	}
	hashes := up.Msg.GetSha256()
	write := func(sheetVersion string) error {
		_, err := ws.WriteMountFiles(ctx, connect.NewRequest(&webapi.WriteMountFilesRequest{Uri: "mount://boards/gw", Message: "rev 2", Files: []*webapi.MountFileWrite{
			{Path: "gw.kicad_pcb", Sha256: hashes[1], IfAbsent: true},
			{Path: "gw.kicad_sch", Sha256: hashes[0], IfMatch: sheetVersion},
		}}))
		return err
	}

	putS3(t, s3c, "boards/gw/gw.kicad_sch", []byte("(kicad_sch (edited elsewhere))"))
	if err := write(sheet); connect.CodeOf(err) != connect.CodeAborted || !strings.Contains(err.Error(), "gw/gw.kicad_sch") {
		t.Fatalf("a write against the sheet's old version gave %v; want aborted, naming the sheet", err)
	}
	if got := getS3(t, s3c, "boards/gw/gw.kicad_sch"); got != "(kicad_sch (edited elsewhere))" {
		t.Errorf("the aborted write left the sheet as %q", got)
	}
	if _, err := s3c.HeadObject(ctx, &awss3.HeadObjectInput{Bucket: aws.String("designs"), Key: aws.String("boards/gw/gw.kicad_pcb")}); err == nil {
		t.Error("the aborted write wrote the board, which came before the stale sheet")
	}

	stat, err = ws.StatMountFiles(ctx, connect.NewRequest(&webapi.StatMountFilesRequest{Uri: "mount://boards/gw", Paths: []string{"gw.kicad_sch"}}))
	if err != nil {
		t.Fatal(err)
	}
	if err := write(stat.Msg.GetFiles()[0].GetVersion()); err != nil {
		t.Fatalf("the guarded write gave %v", err)
	}
	if got := getS3(t, s3c, "boards/gw/gw.kicad_sch"); got != "(kicad_sch (version 2))" {
		t.Errorf("the bucket holds %q; want the published sheet", got)
	}
	if got := getS3(t, s3c, "boards/gw/gw.kicad_pcb"); got != "(kicad_pcb)" {
		t.Errorf("the bucket holds %q for the board", got)
	}
	t.Setenv(envToken, alice)
	if now := must(runDesigns(t, url, "artifacts", "gw")); now == before {
		t.Errorf("the design that follows the folder didn't move:\n%s", now)
	}

	mws := webapiconnect.NewWorkspaceServiceClient(http.DefaultClient, url, bearer(mallory))
	if _, err := mws.StatMountFiles(ctx, connect.NewRequest(&webapi.StatMountFilesRequest{Uri: "mount://boards/gw", Paths: []string{"gw.kicad_sch"}})); connect.CodeOf(err) != connect.CodePermissionDenied {
		t.Errorf("mallory's StatMountFiles gave %v; want permission denied", err)
	}
}
