package mountset

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"cloud.google.com/go/storage"
	"github.com/panyam/goapplib/storage/connections"
	"github.com/panyam/goapplib/storage/drivers/azblob"
	"github.com/panyam/goapplib/storage/mounts"
	"golang.org/x/oauth2/google"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
	"google.golang.org/protobuf/encoding/protojson"
)

// Publishing through agni (agni issue 1910). Say a hardware team keeps its boards in a Blob Storage
// container, and only agni's service identity holds a role on it. People publish through agni, and
// agni's sign-in decides who may: a write grant on the mount's source names them. agni writes with
// the mount's own connection, so nobody else needs a role on the storage, and records each write.

// writer is the driver that writes a mount of kind k, or nil when agni can't write one.
func (t *Table) writer(k mounts.Kind) mounts.Writer {
	switch k {
	case mounts.KindAzBlob:
		if t.az != nil {
			return t.az
		}
	case mounts.KindS3:
		if t.s3 != nil {
			return t.s3
		}
	case mounts.KindGCS:
		if t.gcs != nil {
			return t.gcs
		}
	case mounts.KindGitHub:
		if t.gh != nil {
			return t.gh
		}
	}
	return nil
}

// publishable is the mount named name and its writer, when the caller may publish into it.
func (t *Table) publishable(ctx context.Context, name string) (mounts.Mount, mounts.Writer, error) {
	m, ok := t.Find(name)
	if !ok {
		return m, nil, fmt.Errorf("%w: no mount %q", service.ErrNotFound, name)
	}
	w := t.writer(m.Kind)
	if w == nil || t.Fixed(name) {
		return m, nil, fmt.Errorf("%w: agni can't publish into the %s mount %q; it writes into azblob://, s3://, gs:// and github:// mounts", service.ErrFailedPrecondition, m.Kind, name)
	}
	if !t.mayWrite(ctx, m.Source) {
		who := service.CallerFrom(ctx).Subject
		if who == "" {
			who = "a caller who isn't signed in"
		}
		return m, nil, fmt.Errorf("%w: %s may not publish into %s; an operator grants it with --grant-write %s=<pattern>", service.ErrPermissionDenied, who, m.Source, m.Source)
	}
	return m, w, nil
}

// CanPublish reports whether WriteFiles into the mount named name would admit the caller.
func (t *Table) CanPublish(ctx context.Context, name string) bool {
	_, _, err := t.publishable(ctx, name)
	return err == nil
}

// StatFiles returns each path's current version in the mount named name, "" for a missing file.
func (t *Table) StatFiles(ctx context.Context, name string, paths []string) ([]string, error) {
	m, w, err := t.publishable(ctx, name)
	if err != nil {
		return nil, err
	}
	creds, err := t.writeCredentials(ctx, m)
	if err != nil {
		return nil, err
	}
	live := m
	live.Mode = mounts.ModeLive
	out := make([]string, len(paths))
	for i, p := range paths {
		v, err := w.Stat(ctx, live, creds, p)
		switch {
		case errors.Is(err, mounts.ErrNotFound):
		case err != nil:
			return nil, fmt.Errorf("reading %s: %w", p, Err(err))
		default:
			out[i] = string(v)
		}
	}
	return out, nil
}

// changed names the guarded files whose version no longer holds, checked before any is written, so
// a refused publish writes nothing.
func changed(ctx context.Context, w mounts.Writer, live mounts.Mount, creds mounts.Credentials, files []service.PublishFile) ([]string, error) {
	var out []string
	for _, f := range files {
		if f.IfMatch == "" && !f.IfAbsent {
			continue
		}
		v, err := w.Stat(ctx, live, creds, f.Path)
		if err != nil && !errors.Is(err, mounts.ErrNotFound) {
			return nil, fmt.Errorf("reading %s: %w", f.Path, Err(err))
		}
		if string(v) != f.IfMatch || (f.IfAbsent && v != "") {
			out = append(out, f.Path)
		}
	}
	return out, nil
}

// guard is the IfMatch a Put of f passes: f's version, "" for a file that must not exist, or any.
func guard(f service.PublishFile) mounts.FileVersion {
	switch {
	case f.IfAbsent:
		return ""
	case f.IfMatch != "":
		return mounts.FileVersion(f.IfMatch)
	}
	return mounts.AnyVersion
}

// mayWrite reports whether a write grant on source admits the caller, by their subject or a claim.
// goapplib's connections service matches the patterns, as it does for read grants. Holding only the
// write grants and no read check, it answers GrantedBySource for a caller a grant admits, and an
// error for anyone else.
func (t *Table) mayWrite(ctx context.Context, source string) bool {
	if t.writeGrants == nil || service.CallerFrom(ctx).Subject == "" {
		return false
	}
	got, err := t.writeGrants.CanRead(viewing(ctx), source)
	return err == nil && got == connections.GrantedBySource
}

// WriteFiles writes files and deletes deletes into the source of the mount named name, as the
// caller, through the mount's driver and connection. A snapshot mount is written through a live
// copy of itself, so the source changes and the designs that follow it then move. It returns the
// source a change notice would name for the folder.
func (t *Table) WriteFiles(ctx context.Context, name string, files []service.PublishFile, deletes []string, message string) (service.MountWriteResult, error) {
	m, w, err := t.publishable(ctx, name)
	if err != nil {
		return service.MountWriteResult{}, err
	}
	creds, err := t.writeCredentials(ctx, m)
	if err != nil {
		return service.MountWriteResult{}, err
	}
	live := m
	live.Mode = mounts.ModeLive
	var res service.MountWriteResult
	for _, f := range files {
		if int64(len(f.Data)) > t.limits.MaxBytes {
			return res, fmt.Errorf("%w: %s is %d bytes, over --mount-max-bytes", service.ErrResourceExhausted, f.Path, len(f.Data))
		}
	}
	stale, err := changed(ctx, w, live, creds, files)
	if err != nil {
		return res, err
	}
	if len(stale) > 0 {
		return res, fmt.Errorf("%w: %d files changed since they were read, and nothing was written: %s", service.ErrConflict, len(stale), strings.Join(stale, ", "))
	}
	for _, f := range files {
		if _, err := w.Put(ctx, live, creds, mounts.PutRequest{Path: f.Path, Data: f.Data, IfMatch: guard(f), Message: message}); err != nil {
			if errors.Is(err, mounts.ErrConflict) {
				// Someone wrote between the check and this write. The files before it are written.
				return res, fmt.Errorf("%w: %s changed while it was being written; %d files before it were written", service.ErrConflict, f.Path, len(res.Written))
			}
			return res, fmt.Errorf("writing %s: %w", f.Path, Err(err))
		}
		res.Written = append(res.Written, f.Path)
	}
	for _, p := range deletes {
		if _, err := w.Delete(ctx, live, creds, mounts.DeleteRequest{Path: p, IfMatch: mounts.AnyVersion, Message: message}); err != nil {
			if errors.Is(err, mounts.ErrNotFound) {
				continue
			}
			return res, fmt.Errorf("deleting %s: %w", p, Err(err))
		}
		res.Deleted = append(res.Deleted, p)
	}
	res.Changed = m.Source
	// A bucket's change names the folder, so only the mounts above it move. A GitHub source matches
	// by its repo alone.
	if p := commonDir(append(slices.Clone(res.Written), res.Deleted...)); p != "" && m.Kind != mounts.KindGitHub {
		res.Changed = strings.TrimSuffix(m.Source, "/") + "/" + p
	}
	return res, nil
}

// writeCredentials are what a write into m signs with: the mount's connection, or, for a bucket
// mount with none, the server itself, the identity its --uploads signs with. That identity is the one holding the role on the container when agni is its
// only writer.
func (t *Table) writeCredentials(ctx context.Context, m mounts.Mount) (mounts.Credentials, error) {
	switch {
	case m.Connection != "" && t.svc != nil:
		c, err := t.svc.Credentials(ctx, "", m.Connection)
		if err != nil {
			return nil, Err(err)
		}
		return c, nil
	case m.Kind == mounts.KindAzBlob:
		account, _, _ := strings.Cut(strings.TrimPrefix(m.Source, "azblob://"), "/")
		c, err := azblob.DefaultCredentials(account)
		if err != nil {
			return nil, Err(err)
		}
		return c, nil
	case m.Kind == mounts.KindS3:
		// The AWS default chain, as --uploads s3:// signs (agni issue 2005).
		return mounts.AWSCredentials{DefaultChain: true}, nil
	case m.Kind == mounts.KindGCS:
		// Application Default Credentials, as --uploads gs:// signs.
		ts, err := google.DefaultTokenSource(ctx, storage.ScopeReadWrite)
		if err != nil {
			return nil, fmt.Errorf("%w: Application Default Credentials: %v", service.ErrUnavailable, err)
		}
		return mounts.Bearer(ts), nil
	}
	return nil, nil
}

// commonDir is the folder every path sits in, "" for the mount's root.
func commonDir(paths []string) string {
	if len(paths) == 0 {
		return ""
	}
	dir := paths[0]
	if i := strings.LastIndex(dir, "/"); i >= 0 {
		dir = dir[:i]
	} else {
		return ""
	}
	for _, p := range paths[1:] {
		for dir != "" && !strings.HasPrefix(p, dir+"/") {
			if i := strings.LastIndex(dir, "/"); i >= 0 {
				dir = dir[:i]
			} else {
				dir = ""
			}
		}
	}
	return dir
}

// RecordWrite keeps rec as an audit record of a write, under <mount>/<time>-<n>.json, so a listing
// reads in time order.
func (t *Table) RecordWrite(ctx context.Context, rec *webapi.MountWrite) error {
	if t.writes == nil {
		return fmt.Errorf("%w: this server keeps no write records; start it with --store", service.ErrFailedPrecondition)
	}
	b, err := protojson.Marshal(rec)
	if err != nil {
		return err
	}
	stamp := time.Now().UTC().Format("20060102T150405.000000000Z")
	for n := 0; ; n++ {
		key := fmt.Sprintf("%s/%s-%d.json", rec.GetMount(), stamp, n)
		err := t.writes.Create(ctx, key, b)
		if err == nil || n > 100 {
			return err
		}
	}
}

// ListWrites returns the audit records of the writes into mount, newest first.
func (t *Table) ListWrites(ctx context.Context, mount string) ([]*webapi.MountWrite, error) {
	if t.writes == nil {
		return nil, fmt.Errorf("%w: this server keeps no write records; start it with --store", service.ErrFailedPrecondition)
	}
	ents, err := t.writes.List(ctx, mount)
	if err != nil {
		return nil, err
	}
	var out []*webapi.MountWrite
	for i := len(ents) - 1; i >= 0; i-- {
		if ents[i].Dir {
			continue
		}
		b, err := t.writes.Get(ctx, mount+"/"+ents[i].Name)
		if err != nil {
			continue
		}
		var rec webapi.MountWrite
		if protojson.Unmarshal(b, &rec) == nil {
			out = append(out, &rec)
		}
	}
	return out, nil
}

var _ service.MountWriter = (*Table)(nil)
