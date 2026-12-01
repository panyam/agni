package mountset

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/panyam/goapplib/storage/connections"
	"github.com/panyam/goapplib/storage/drivers/azblob"
	"github.com/panyam/goapplib/storage/mounts"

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
	case mounts.KindGitHub:
		if t.gh != nil {
			return t.gh
		}
	}
	return nil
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
	m, ok := t.Find(name)
	if !ok {
		return service.MountWriteResult{}, fmt.Errorf("%w: no mount %q", service.ErrNotFound, name)
	}
	w := t.writer(m.Kind)
	if w == nil || t.Fixed(name) {
		return service.MountWriteResult{}, fmt.Errorf("%w: agni can't publish into the %s mount %q; it writes into azblob:// and github:// mounts", service.ErrFailedPrecondition, m.Kind, name)
	}
	if !t.mayWrite(ctx, m.Source) {
		who := service.CallerFrom(ctx).Subject
		if who == "" {
			who = "a caller who isn't signed in"
		}
		return service.MountWriteResult{}, fmt.Errorf("%w: %s may not publish into %s; an operator grants it with --grant-write %s=<pattern>", service.ErrPermissionDenied, who, m.Source, m.Source)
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
		if _, err := w.Put(ctx, live, creds, mounts.PutRequest{Path: f.Path, Data: f.Data, IfMatch: mounts.AnyVersion, Message: message}); err != nil {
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
	if p := commonDir(append(slices.Clone(res.Written), res.Deleted...)); p != "" && m.Kind == mounts.KindAzBlob {
		res.Changed = strings.TrimSuffix(m.Source, "/") + "/" + p
	}
	return res, nil
}

// writeCredentials are what a write into m signs with: the mount's connection, or, for a Blob
// Storage mount with none, the server itself (azblob.DefaultCredentials), the identity its
// --uploads signs with. That identity is the one holding the role on the container when agni is its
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
