package service

import (
	"context"
	"errors"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// fakeWriter records what a host would write and keep.
type fakeWriter struct {
	files   []PublishFile
	deletes []string
	records []*webapi.MountWrite
	err     error
}

func (f *fakeWriter) WriteFiles(_ context.Context, mount string, files []PublishFile, deletes []string, _ string) (MountWriteResult, error) {
	if f.err != nil {
		return MountWriteResult{}, f.err
	}
	f.files, f.deletes = files, deletes
	res := MountWriteResult{Changed: "azblob://acct/designs/boards/gw"}
	for _, fl := range files {
		res.Written = append(res.Written, fl.Path)
	}
	res.Deleted = deletes
	return res, nil
}

func (f *fakeWriter) RecordWrite(_ context.Context, w *webapi.MountWrite) error {
	f.records = append(f.records, w)
	return nil
}

func (f *fakeWriter) ListWrites(context.Context, string) ([]*webapi.MountWrite, error) {
	return f.records, nil
}

// WriteMountFiles puts the files under the request's folder, moves the designs that follow it, and
// records the write with who made it (agni issue 1910).
func TestWriteMountFilesWritesUnderTheFolderAndRecordsIt(t *testing.T) {
	w := &fakeWriter{}
	var movedBy string
	s := NewWorkspaceService(nil).WithMountWriter(w, func(_ context.Context, changed string) ([]string, error) {
		movedBy = changed
		return []string{"designs/gw"}, nil
	})
	ctx := WithCaller(context.Background(), Caller{Subject: "github:alice"})
	resp, err := s.WriteMountFiles(ctx, &webapi.WriteMountFilesRequest{Uri: "mount://boards/gw",
		Files: []*webapi.MountFileWrite{{Path: "gw.kicad_sch", Content: []byte("x")}}, Delete: []string{"old.edn"}, Message: "rev 2"})
	if err != nil {
		t.Fatal(err)
	}
	if len(w.files) != 1 || w.files[0].Path != "gw/gw.kicad_sch" || len(w.deletes) != 1 || w.deletes[0] != "gw/old.edn" {
		t.Errorf("the host was asked to write %+v and delete %v; want them under gw/", w.files, w.deletes)
	}
	if movedBy != "azblob://acct/designs/boards/gw" || len(resp.GetDesigns()) != 1 {
		t.Errorf("the designs moved by %q, answering %v", movedBy, resp.GetDesigns())
	}
	if len(w.records) != 1 || w.records[0].GetSubject() != "github:alice" || w.records[0].GetMessage() != "rev 2" || w.records[0].GetDesigns()[0] != "designs/gw" {
		t.Errorf("the audit records %+v; want alice's rev 2 that moved designs/gw", w.records)
	}
}

// A path that leaves the folder, a write of nothing, and files past the cap are refused before the
// host writes anything, and a host's refusal comes back as it is.
func TestWriteMountFilesRefusesBeforeWriting(t *testing.T) {
	w := &fakeWriter{}
	s := NewWorkspaceService(nil).WithMountWriter(w, nil)
	s.projects = &ProjectResolver{DesignFilesMaxBytes: 4}
	for _, tc := range []struct {
		req  *webapi.WriteMountFilesRequest
		want error
	}{
		{&webapi.WriteMountFilesRequest{Uri: "mount://boards/gw", Files: []*webapi.MountFileWrite{{Path: "../x", Content: []byte("x")}}}, ErrInvalidPath},
		{&webapi.WriteMountFilesRequest{Uri: "mount://boards/gw", Delete: []string{"/etc/passwd"}}, ErrInvalidPath},
		{&webapi.WriteMountFilesRequest{Uri: "mount://boards/gw"}, ErrInvalidArgument},
		{&webapi.WriteMountFilesRequest{Uri: "mount://boards/gw", Files: []*webapi.MountFileWrite{{Path: "a", Content: []byte("12345")}}}, ErrResourceExhausted},
	} {
		if _, err := s.WriteMountFiles(context.Background(), tc.req); !errors.Is(err, tc.want) {
			t.Errorf("WriteMountFiles(%v) = %v; want %v", tc.req, err, tc.want)
		}
	}
	if len(w.files) != 0 || len(w.records) != 0 {
		t.Errorf("a refused write reached the host: %+v, %+v", w.files, w.records)
	}
	w.err = ErrPermissionDenied
	if _, err := s.WriteMountFiles(context.Background(), &webapi.WriteMountFilesRequest{Uri: "mount://boards/gw", Files: []*webapi.MountFileWrite{{Path: "a"}}}); !errors.Is(err, ErrPermissionDenied) || len(w.records) != 0 {
		t.Errorf("a host refusal gave %v with %d records; want ErrPermissionDenied and none", err, len(w.records))
	}
	if _, err := NewWorkspaceService(nil).WriteMountFiles(context.Background(), &webapi.WriteMountFilesRequest{Uri: "mount://boards/gw"}); !errors.Is(err, ErrFailedPrecondition) {
		t.Errorf("a host with no writer gave %v; want ErrFailedPrecondition", err)
	}
}
