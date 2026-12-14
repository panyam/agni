package storeurl

import (
	"context"
	"io/fs"

	"github.com/panyam/goapplib/storage/mounts"
)

// Corpus is a datasheet corpus a flag names by URL (agni issue 2481): published PartSpecs, their
// corpus.index.json, and the workbench's drafts and derived files. A folder, file:///path or a bare
// path, serves one machine. A bucket prefix, s3://, gs:// or azblob://, lets a workbench write it and
// any number of read servers read it, each through the same live mount, so a read sees what the last
// write left.
//
// Its writes are guarded: Put and Delete take the version Stat gave, or mounts.AnyVersion, and a
// version another writer has moved since returns mounts.ErrConflict. The folder driver holds a lock
// across the check and the write, so two processes over one folder can't both pass it.
type Corpus struct {
	live  *liveStore
	value string
}

// OpenCorpus opens the corpus value names, for the flag named flag in errors. A folder is created if
// absent. A bucket signs in as --uploads does, and WithEndpoints and WithAzBlobEndpoint point it at
// another API.
func OpenCorpus(ctx context.Context, flag, value string, opts ...Option) (*Corpus, error) {
	var o options
	for _, f := range opts {
		f(&o)
	}
	ls, err := openLive(ctx, flag, "corpus", value, o)
	if err != nil {
		return nil, err
	}
	return &Corpus{live: ls, value: value}, nil
}

// FS is the corpus's files as they stand. Each Open reads the latest, so one FS serves for the
// life of the process.
func (c *Corpus) FS(ctx context.Context) (fs.FS, error) {
	return c.live.drv.Open(ctx, c.live.m, c.live.creds)
}

// Stat is the version of the file at p, for a guarded Put or Delete. A missing file is
// mounts.ErrNotFound.
func (c *Corpus) Stat(ctx context.Context, p string) (mounts.FileVersion, error) {
	return c.live.drv.Stat(ctx, c.live.m, c.live.creds, p)
}

// Put writes data at p, if p is still at ifMatch: "" when p must not exist yet, mounts.AnyVersion to
// write regardless. It returns the file's new version.
func (c *Corpus) Put(ctx context.Context, p string, data []byte, ifMatch mounts.FileVersion) (mounts.FileVersion, error) {
	r, err := c.live.drv.Put(ctx, c.live.m, c.live.creds, mounts.PutRequest{Path: p, Data: data, IfMatch: ifMatch})
	if err != nil {
		return "", err
	}
	return r.File, nil
}

// Delete removes the file at p, if it is still at ifMatch, or whatever is there under
// mounts.AnyVersion.
func (c *Corpus) Delete(ctx context.Context, p string, ifMatch mounts.FileVersion) error {
	_, err := c.live.drv.Delete(ctx, c.live.m, c.live.creds, mounts.DeleteRequest{Path: p, IfMatch: ifMatch})
	return err
}

// Dir is the corpus's folder on this machine, or "" for a bucket.
func (c *Corpus) Dir() string { return c.live.dir }

// String is the URL the corpus was opened from.
func (c *Corpus) String() string { return c.value }
