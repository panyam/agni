package service

import (
	"context"
	"fmt"
	"path"
	"slices"
	"time"

	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// PublishFile is one file a write puts into a mount, by its path in the mount. IfMatch, when set,
// is the version the file must still have, and IfAbsent says it must not exist yet (agni issue
// 2006). A host checks every file's guard before it writes any of them.
type PublishFile struct {
	Path     string
	Data     []byte
	IfMatch  string
	IfAbsent bool
}

// MountWriteResult is what a host's write changed: the files written and deleted, as paths in the
// mount, and Changed, the source the designs that follow the folder are moved by.
type MountWriteResult struct {
	Written, Deleted []string
	Changed          string
}

// MountWriter is the host's write path into its mounts' sources (agni issue 1910). This package
// opens no files, so the host checks the caller against its write grants, signs with the mount's
// connection, and keeps the audit records.
type MountWriter interface {
	// WriteFiles writes files and deletes deletes in mount. Each path is in the mount, and the
	// service has cleaned it. A caller no write grant admits returns ErrPermissionDenied, and a mount
	// whose source can't be written returns ErrFailedPrecondition.
	WriteFiles(ctx context.Context, mount string, files []PublishFile, deletes []string, message string) (MountWriteResult, error)
	// RecordWrite keeps w as an audit record.
	RecordWrite(ctx context.Context, w *webapi.MountWrite) error
	// ListWrites returns mount's audit records, newest first.
	ListWrites(ctx context.Context, mount string) ([]*webapi.MountWrite, error)
	// StatFiles returns each path's current version in mount, "" for a file that doesn't exist. It
	// refuses a caller WriteFiles would refuse.
	StatFiles(ctx context.Context, mount string, paths []string) ([]string, error)
	// CanPublish reports whether WriteFiles into mount would admit the caller.
	CanPublish(ctx context.Context, mount string) bool
}

// MovedBy moves the stored designs and packs that follow changed, a source a write touched, and
// returns the designs it moved.
type MovedBy func(ctx context.Context, changed string) ([]string, error)

// WithMountWriter enables WriteMountFiles and ListMountWrites through w. moved, when set, moves the
// designs that follow the folder after each write (agni issue 1910).
func (s *WorkspaceService) WithMountWriter(w MountWriter, moved MovedBy) *WorkspaceService {
	s.writer, s.moved = w, moved
	return s
}

// WriteMountFiles publishes files into a mount's source through agni (agni issue 1910). The files
// add up to at most the host's design files cap, each path is cleaned and must stay under the
// request's folder, and the write is recorded with who made it after the designs that follow the
// folder move.
func (s *WorkspaceService) WriteMountFiles(ctx context.Context, req *webapi.WriteMountFilesRequest) (*webapi.WriteMountFilesResponse, error) {
	if s.writer == nil {
		return nil, fmt.Errorf("%w: this host publishes into no mount", ErrFailedPrecondition)
	}
	folder, err := ParseArtifactURI(req.GetUri())
	if err != nil {
		return nil, err
	}
	if len(req.GetFiles()) == 0 && len(req.GetDelete()) == 0 {
		return nil, fmt.Errorf("%w: the write names no file to write or delete", ErrInvalidArgument)
	}
	limit := s.projects.designFilesMax()
	var total int64
	under := func(p string) (string, error) {
		clean, err := mounts.CleanPath(p)
		if err != nil || clean == "" || clean != p {
			return "", fmt.Errorf("%w: %q isn't a clean path under the folder", ErrInvalidPath, p)
		}
		return path.Join(folder.Path, clean), nil
	}
	files := make([]PublishFile, 0, len(req.GetFiles()))
	var missing []string
	for _, f := range req.GetFiles() {
		p, err := under(f.GetPath())
		if err != nil {
			return nil, err
		}
		data := f.GetContent()
		if h := f.GetSha256(); h != "" {
			// Contents sent with UploadBlobs, as the Load page sends a folder (agni issue 2006).
			b, ok := s.projects.Blob(ctx, h)
			if !ok {
				missing = append(missing, h)
				continue
			}
			data = b
		}
		if total += int64(len(data)); total > limit {
			return nil, fmt.Errorf("%w: the files add up to more than this host's %d MB (--design-files-max-bytes)", ErrResourceExhausted, limit>>20)
		}
		files = append(files, PublishFile{Path: p, Data: data, IfMatch: f.GetIfMatch(), IfAbsent: f.GetIfAbsent()})
	}
	if len(missing) > 0 {
		slices.Sort(missing)
		return nil, &BlobsMissingError{Hashes: slices.Compact(missing)}
	}
	deletes := make([]string, 0, len(req.GetDelete()))
	for _, d := range req.GetDelete() {
		p, err := under(d)
		if err != nil {
			return nil, err
		}
		deletes = append(deletes, p)
	}
	res, err := s.writer.WriteFiles(ctx, folder.Mount, files, deletes, req.GetMessage())
	if err != nil {
		return nil, err
	}
	out := &webapi.WriteMountFilesResponse{Written: res.Written, Deleted: res.Deleted}
	if s.moved != nil && res.Changed != "" {
		// The files are written, so a design that fails to move is reported, not the write undone.
		if out.Designs, err = s.moved(ctx, res.Changed); err != nil {
			out.Designs = append(out.Designs, "(moving the designs that follow the folder failed: "+err.Error()+")")
		}
	}
	rec := &webapi.MountWrite{Mount: folder.Mount, Subject: CallerFrom(ctx).Subject, Time: time.Now().UTC().Format(time.RFC3339),
		Written: out.Written, Deleted: out.Deleted, Designs: out.Designs, Message: req.GetMessage()}
	if err := s.writer.RecordWrite(ctx, rec); err != nil {
		return nil, fmt.Errorf("the files are written, but the audit record wasn't kept: %w", err)
	}
	return out, nil
}

// StatMountFiles answers each file's current version under a mount folder, so a client can say
// which files a publish replaces and guard each write with its version (agni issue 2006).
func (s *WorkspaceService) StatMountFiles(ctx context.Context, req *webapi.StatMountFilesRequest) (*webapi.StatMountFilesResponse, error) {
	if s.writer == nil {
		return nil, fmt.Errorf("%w: this host publishes into no mount", ErrFailedPrecondition)
	}
	folder, err := ParseArtifactURI(req.GetUri())
	if err != nil {
		return nil, err
	}
	paths := make([]string, 0, len(req.GetPaths()))
	for _, p := range req.GetPaths() {
		clean, err := mounts.CleanPath(p)
		if err != nil || clean == "" || clean != p {
			return nil, fmt.Errorf("%w: %q isn't a clean path under the folder", ErrInvalidPath, p)
		}
		paths = append(paths, path.Join(folder.Path, clean))
	}
	versions, err := s.writer.StatFiles(ctx, folder.Mount, paths)
	if err != nil {
		return nil, err
	}
	resp := &webapi.StatMountFilesResponse{MaxBytes: s.projects.designFilesMax()}
	for i, p := range req.GetPaths() {
		resp.Files = append(resp.Files, &webapi.MountFileVersion{Path: p, Version: versions[i]})
	}
	return resp, nil
}

// ListMountWrites lists the audit records of the writes into a mount, newest first (agni issue
// 1910).
func (s *WorkspaceService) ListMountWrites(ctx context.Context, req *webapi.ListMountWritesRequest) (*webapi.ListMountWritesResponse, error) {
	if s.writer == nil {
		return nil, fmt.Errorf("%w: this host publishes into no mount", ErrFailedPrecondition)
	}
	if req.GetMount() == "" {
		return nil, fmt.Errorf("%w: name a mount", ErrInvalidArgument)
	}
	ws, err := s.writer.ListWrites(ctx, req.GetMount())
	if err != nil {
		return nil, err
	}
	return &webapi.ListMountWritesResponse{Writes: ws}, nil
}
