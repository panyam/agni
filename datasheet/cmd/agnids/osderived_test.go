package main

import (
	"context"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
	"github.com/panyam/goapplib/storage/mounts"

	dsapi "github.com/panyam/agni/datasheet/gen/go/agni/v1/dsapi"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
)

// A workbench whose corpus is a bucket extracts a datasheet and keeps an annotation there, and a
// second workbench over the same bucket reads both (agni issue 2516). Before, a bucket corpus left
// the workbench nowhere to write, so it extracted nothing.
func TestAWorkbenchKeepsWhatItDerivesInABucketCorpus(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_REGION", "us-east-1")
	backend := s3mem.New()
	if err := backend.CreateBucket("ds"); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(gofakes3.New(backend).Server())
	defer srv.Close()
	ctx := context.Background()
	open := func() *storeurl.Corpus {
		t.Helper()
		c, err := openCorpusURL(ctx, "s3://ds/corpus", false, storeurl.WithEndpoints(srv.URL, ""))
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	pdfs := t.TempDir()
	writePDF(t, filepath.Join(pdfs, "LM1117.pdf"), "pdf-lm1117")
	stub := filepath.Join(t.TempDir(), "stub.sh")
	if err := os.WriteFile(stub, []byte(stubProducer), 0o755); err != nil {
		t.Fatal(err)
	}
	ms := tableOf([]mounts.Mount{mountset.Folder("m", pdfs)})
	uri := mustURI("m", "LM1117.pdf")

	first := derived{mounts: ms, corpus: open()}
	if d, err := (&osDocLoader{derived: first}).Document(ctx, uri); err != nil || d != nil {
		t.Fatalf("before extraction Document = %v, %v; want none (the control)", d, err)
	}
	if _, err := (&osDocExtractor{derived: first, cmd: []string{stub}}).Extract(ctx, uri); err != nil {
		t.Fatalf("Extract into the bucket: %v", err)
	}
	if err := (&osAnnotationStore{derived: first}).Save(ctx, uri, "alice", &dsapi.AnnotationSet{Author: "alice"}); err != nil {
		t.Fatalf("Save into the bucket: %v", err)
	}

	second := derived{mounts: ms, corpus: open()}
	d, err := (&osDocLoader{derived: second}).Document(ctx, uri)
	if err != nil || d.GetContentHash() != "sha256:stub" {
		t.Errorf("another workbench's Document = %v, %v; want the extracted doc-IR", d, err)
	}
	sets, err := (&osAnnotationStore{derived: second}).Get(ctx, uri)
	if err != nil || len(sets) != 1 || sets[0].GetAuthor() != "alice" {
		t.Errorf("another workbench's annotations = %v, %v; want alice's", sets, err)
	}
}
