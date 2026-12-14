package storeurl

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/panyam/goapplib/storage/blobs"
	azdrv "github.com/panyam/goapplib/storage/drivers/azblob"
	gcsdrv "github.com/panyam/goapplib/storage/drivers/gcs"
	s3drv "github.com/panyam/goapplib/storage/drivers/s3"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/goapplib/storage/mounts/folder"
	"golang.org/x/oauth2/google"
)

// answersSchemes are the --answers-store schemes this build knows, the same as --uploads'.
var answersSchemes = uploadsSchemes

// Answers keeps a server's prepared answers by key, for service.DesignCache's persistent tier (agni
// issue 2045). It has service.BlobStore's shape. Get of a key it does not hold is an error, and Put
// replaces what a key held. A key is 64 lowercase hex digits, and the entry sits at
// <first two digits>/<key> under the folder or prefix.
type Answers interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Put(ctx context.Context, key string, b []byte) error
}

// OpenAnswers opens --answers-store: file:///srv/agni/answers keeps the answers as files in that
// folder, created if absent, and s3://<bucket>/<prefix>, gs://<bucket>/<prefix> or
// azblob://<account>/<container>/<prefix> keeps them as objects under the prefix. A bucket signs in
// as --uploads does, with the server's own credentials, and WithEndpoints and WithAzBlobEndpoint
// point it at another API. An empty value returns nil, which keeps nothing.
func OpenAnswers(ctx context.Context, value string, opts ...Option) (Answers, error) {
	if value == "" {
		return nil, nil
	}
	var o options
	for _, f := range opts {
		f(&o)
	}
	ls, err := openLive(ctx, "answers-store", "answers", value, o)
	if err != nil {
		return nil, err
	}
	if ls.dir != "" {
		return answersDir{dir: ls.dir, drv: ls.drv, m: ls.m}, nil
	}
	return &answersBucket{drv: ls.drv, m: ls.m, creds: ls.creds}, nil
}

// liveStore is a store a flag names by URL, opened as a live mount: a folder, through goapplib's
// folder driver with WithLocks, or a bucket prefix, through its bucket driver. dir is the folder's
// path, "" for a bucket.
type liveStore struct {
	m     mounts.Mount
	creds mounts.Credentials
	drv   mounts.Writer
	dir   string
}

// openLive opens the store flag names: file:///path or a bare path, created if absent, or
// s3://<bucket>/<prefix>, gs://<bucket>/<prefix> or azblob://<account>/<container>/<prefix>. A bucket
// signs in as --uploads does, with the server's own credentials, and o's endpoints point it at
// another API. name names the mount.
func openLive(ctx context.Context, flag, name, value string, o options) (*liveStore, error) {
	scheme, rest, _ := strings.Cut(value, "://")
	var m mounts.Mount
	var creds mounts.Credentials
	var drv mounts.Writer
	switch scheme {
	case "s3", "gs", "azblob":
		if bucket, _, _ := strings.Cut(rest, "/"); bucket == "" || strings.ContainsAny(rest, "?#") {
			return nil, fmt.Errorf("--%s %q names no bucket; write it as %s://<bucket>/<prefix>", flag, value, scheme)
		}
		m = mounts.Mount{Name: name, Source: strings.TrimSuffix(value, "/"), Mode: mounts.ModeLive}
	default:
		dir, err := folderOf(flag, value, answersSchemes)
		if err != nil {
			return nil, err
		}
		if err := os.MkdirAll(dir, 0o750); err != nil {
			return nil, fmt.Errorf("--%s %q: %w", flag, value, err)
		}
		return &liveStore{dir: dir, drv: folder.New(folder.WithLocks()), m: mounts.Mount{Name: name, Kind: mounts.KindFolder, Source: dir, Mode: mounts.ModeLive}}, nil
	}
	switch scheme {
	case "s3":
		var so []s3drv.Option
		if o.s3Endpoint != "" {
			so = append(so, s3drv.WithEndpoint(o.s3Endpoint))
		}
		m.Kind, creds, drv = mounts.KindS3, mounts.AWSCredentials{DefaultChain: true}, s3drv.New(nil, so...)
	case "gs":
		var gopts []gcsdrv.Option
		if o.gcsEndpoint != "" {
			gopts = append(gopts, gcsdrv.WithEndpoint(o.gcsEndpoint))
		}
		// Application Default Credentials sign the requests, with write access, since the server
		// writes. A fake at --gcs-endpoint takes no token.
		if ts, err := google.DefaultTokenSource(ctx, gcsReadWrite); err == nil {
			creds = mounts.Bearer(ts)
		} else if o.gcsEndpoint == "" {
			return nil, fmt.Errorf("--%s %q: no Application Default Credentials: %w", flag, value, err)
		}
		m.Kind, drv = mounts.KindGCS, gcsdrv.New(nil, gopts...)
	case "azblob":
		_, after, _ := strings.Cut(rest, "/")
		if cont, _, _ := strings.Cut(after, "/"); cont == "" {
			return nil, fmt.Errorf("--%s %q names no container; write it as azblob://<account>/<container>/<prefix>", flag, value)
		}
		var aopts []azdrv.Option
		if o.azblobEndpoint != "" {
			aopts = append(aopts, azdrv.WithEndpoint(o.azblobEndpoint))
		}
		account, _, _ := strings.Cut(rest, "/")
		c, err := azdrv.DefaultCredentials(account)
		if err != nil {
			return nil, fmt.Errorf("--%s %q: %w", flag, value, err)
		}
		m.Kind, creds, drv = mounts.KindAzBlob, c, azdrv.New(nil, aopts...)
	}
	return &liveStore{m: m, creds: creds, drv: drv}, nil
}

// answerPath is where key's entry sits under the folder or prefix. It refuses anything but 64
// lowercase hex digits, so a key never names a path outside.
func answerPath(key string) (string, error) {
	if len(key) != 64 || strings.Trim(key, "0123456789abcdef") != "" {
		return "", fmt.Errorf("%q is not an answers key", key)
	}
	return key[:2] + "/" + key, nil
}

// answersDir keeps the answers as files under a folder. Its guarded writes go through goapplib's
// folder driver with WithLocks, so two servers over one folder can't both pass a version check
// (agni issue 2265).
type answersDir struct {
	dir string
	drv mounts.Writer
	m   mounts.Mount
}

func (d answersDir) Get(_ context.Context, key string) ([]byte, error) {
	p, err := answerPath(key)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(filepath.Join(d.dir, filepath.FromSlash(p))) // #nosec G304 -- answerPath allows only hex digits under the folder
}

// GetVersion implements service.VersionedBlobStore. A folder's version is the SHA-256 of a file's
// contents, as goapplib's folder driver names it, so one read gives the bytes and their version.
// Opening the file once matters on Windows, where a rename over a file another reader holds open
// fails, so every extra open is a chance to fail a concurrent write (agni issue 2265).
func (d answersDir) GetVersion(ctx context.Context, key string) ([]byte, string, error) {
	b, err := d.Get(ctx, key)
	if err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(b)
	return b, "sha256:" + hex.EncodeToString(sum[:]), nil
}

// PutIfVersion implements service.VersionedBlobStore.
func (d answersDir) PutIfVersion(ctx context.Context, key string, b []byte, version string) (string, error) {
	return putIfVersion(ctx, d.drv, d.m, nil, key, b, version)
}

// Put writes the entry to a temporary file beside it and renames it into place, so a reader never
// sees half an entry.
func (d answersDir) Put(_ context.Context, key string, b []byte) error {
	p, err := answerPath(key)
	if err != nil {
		return err
	}
	dst := filepath.Join(d.dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(dst), key+".*")
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		os.Remove(f.Name())
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return err
	}
	if err := os.Rename(f.Name(), dst); err != nil {
		os.Remove(f.Name())
		return err
	}
	return nil
}

// answersBucket keeps the answers as objects under a bucket prefix, through the bucket driver's live
// mount, which reads and writes one object at a time.
type answersBucket struct {
	drv   mounts.Writer
	m     mounts.Mount
	creds mounts.Credentials
}

func (b *answersBucket) Get(ctx context.Context, key string) ([]byte, error) {
	p, err := answerPath(key)
	if err != nil {
		return nil, err
	}
	fsys, err := b.drv.Open(ctx, b.m, b.creds)
	if err != nil {
		return nil, err
	}
	return fs.ReadFile(fsys, p)
}

// GetVersion implements service.VersionedBlobStore, with the object's ETag as its version.
func (b *answersBucket) GetVersion(ctx context.Context, key string) ([]byte, string, error) {
	return getVersion(ctx, b.drv, b.m, b.creds, key, b.Get)
}

// PutIfVersion implements service.VersionedBlobStore, through the bucket's own precondition on the
// ETag.
func (b *answersBucket) PutIfVersion(ctx context.Context, key string, data []byte, version string) (string, error) {
	return putIfVersion(ctx, b.drv, b.m, b.creds, key, data, version)
}

// getVersion reads key and the version it was at. A write between the read and its version would
// pair new bytes with an old version, so it reads the version on both sides of the bytes and tries
// again until they agree.
func getVersion(ctx context.Context, drv mounts.Writer, m mounts.Mount, creds mounts.Credentials, key string, read func(context.Context, string) ([]byte, error)) ([]byte, string, error) {
	p, err := answerPath(key)
	if err != nil {
		return nil, "", err
	}
	for {
		before, err := drv.Stat(ctx, m, creds, p)
		if err != nil {
			return nil, "", err
		}
		b, err := read(ctx, key)
		if err != nil {
			return nil, "", err
		}
		after, err := drv.Stat(ctx, m, creds, p)
		if err != nil {
			return nil, "", err
		}
		if before == after {
			return b, string(after), nil
		}
		if err := ctx.Err(); err != nil {
			return nil, "", err
		}
	}
}

// putIfVersion writes key only while it is at version, "" meaning it doesn't exist yet. A key that
// moved returns an error wrapping mounts.ErrConflict.
func putIfVersion(ctx context.Context, drv mounts.Writer, m mounts.Mount, creds mounts.Credentials, key string, data []byte, version string) (string, error) {
	p, err := answerPath(key)
	if err != nil {
		return "", err
	}
	res, err := drv.Put(ctx, m, creds, mounts.PutRequest{Path: p, Data: data, IfMatch: mounts.FileVersion(version)})
	if err != nil {
		return "", err
	}
	return string(res.File), nil
}

func (b *answersBucket) Put(ctx context.Context, key string, data []byte) error {
	p, err := answerPath(key)
	if err != nil {
		return err
	}
	_, err = b.drv.Put(ctx, b.m, b.creds, mounts.PutRequest{Path: p, Data: data, IfMatch: mounts.AnyVersion})
	return err
}

// OpenParts opens the store a server keeps its board parts in (agni issue 2237), beside its
// --answers-store. For file:///srv/agni/answers the parts sit in /srv/agni/answers/parts, so a
// restart serves them again. For a bucket they sit under <prefix>/parts, with a copy in a folder of
// this server's own, so a part goes out as a file. An empty value keeps them in a fresh folder of
// the system's temp space, which only this process reads. The parts never live in memory.
//
// close removes what only this process can read: the temp folder for an empty value, or a bucket's
// local copy in a temp folder. It keeps a file:// store's parts, and a bucket's local copy in the
// folder WithPartsCache names, which a restart then serves from (agni issue 2277). WithPartsCache
// with any other value is refused.
func OpenParts(ctx context.Context, value string, opts ...Option) (store blobs.Store, close func() error, err error) {
	var o options
	for _, f := range opts {
		f(&o)
	}
	keep := func() error { return nil }
	scheme, _, _ := strings.Cut(value, "://")
	bucket := scheme == "s3" || scheme == "gs" || scheme == "azblob"
	if o.partsCache != "" && !bucket {
		return nil, nil, fmt.Errorf("--parts-cache %q: only a bucket --answers-store has a local copy of its parts to keep, and --answers-store is %q", o.partsCache, value)
	}
	switch {
	case value == "":
		tmp, err := os.MkdirTemp("", "agni-parts-")
		if err != nil {
			return nil, nil, fmt.Errorf("board parts: %w", err)
		}
		d, err := blobs.NewDir(filepath.Join(tmp, "blobs"))
		if err != nil {
			os.RemoveAll(tmp)
			return nil, nil, fmt.Errorf("board parts: %w", err)
		}
		return d, func() error { return os.RemoveAll(tmp) }, nil
	case bucket:
		remote, err := remoteBlobs(ctx, "--answers-store", strings.TrimSuffix(value, "/")+"/parts", o)
		if err != nil {
			return nil, nil, err
		}
		dir, drop := o.partsCache, keep
		if strings.Contains(dir, "://") {
			if dir, err = folderOf("parts-cache", dir, map[string]string{"file": ""}); err != nil {
				return nil, nil, err
			}
		}
		if dir == "" {
			tmp, err := os.MkdirTemp("", "agni-parts-")
			if err != nil {
				return nil, nil, fmt.Errorf("board parts: %w", err)
			}
			dir, drop = tmp, func() error { return os.RemoveAll(tmp) }
		}
		local, err := blobs.NewDir(filepath.Join(dir, "blobs"))
		if err != nil {
			_ = drop()
			return nil, nil, fmt.Errorf("board parts: %w", err)
		}
		return blobs.NewCached(remote, local), drop, nil
	}
	dir, err := folderOf("answers-store", value, answersSchemes)
	if err != nil {
		return nil, nil, err
	}
	d, err := blobs.NewDir(filepath.Join(dir, "parts", "blobs"))
	if err != nil {
		return nil, nil, fmt.Errorf("--answers-store %q: %w", value, err)
	}
	return d, keep, nil
}
