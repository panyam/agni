package storeurl

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/fsouza/fake-gcs-server/fakestorage"
	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
	"github.com/panyam/goapplib/storage/blobs"
	azdrv "github.com/panyam/goapplib/storage/drivers/azblob"
	"github.com/panyam/goapplib/storage/mounts"

	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/service"
)

// azuriteKey is Azurite's well-known account key, for its account devstoreaccount1.
const azuriteKey = "Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw=="

// answersKey is a key of the shape service.DesignCache writes, 64 lowercase hex digits.
var answersKey = strings.Repeat("ab", 32)

// roundTrip puts two values under one key and reads back the second, and checks a missing key and a
// key that would name a path outside are refused.
func roundTrip(t *testing.T, a Answers) {
	t.Helper()
	ctx := context.Background()
	if _, err := a.Get(ctx, answersKey); err == nil {
		t.Fatal("Get of a key never put answered, want an error")
	}
	for _, v := range []string{"first", "second"} {
		if err := a.Put(ctx, answersKey, []byte(v)); err != nil {
			t.Fatalf("Put %s: %v", v, err)
		}
	}
	got, err := a.Get(ctx, answersKey)
	if err != nil || !bytes.Equal(got, []byte("second")) {
		t.Fatalf("Get = %q, %v; want the second value put", got, err)
	}
	for _, bad := range []string{"../" + answersKey[3:], strings.ToUpper(answersKey), answersKey[:10]} {
		if err := a.Put(ctx, bad, []byte("x")); err == nil {
			t.Errorf("Put under %q was taken; want it refused as no answers key", bad)
		}
	}
}

// --answers-store over a folder keeps each entry as a file under it (agni issue 2045).
func TestAnswersKeepToAFolder(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "not-yet")
	a, err := OpenAnswers(context.Background(), fileurl.FromPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, a)
	if m, _ := filepath.Glob(filepath.Join(dir, "ab", "*")); len(m) != 1 || filepath.Base(m[0]) != answersKey {
		t.Errorf("the folder holds %v under ab/; want the one entry and no temporary file", m)
	}
}

// --answers-store over an S3 bucket keeps each entry as an object under the prefix (agni issue
// 2045).
func TestAnswersKeepToAnS3Bucket(t *testing.T) {
	srv := httptest.NewServer(gofakes3.New(s3mem.New()).Server())
	t.Cleanup(srv.Close)
	c := awss3.New(awss3.Options{Region: "us-east-1", BaseEndpoint: aws.String(srv.URL), UsePathStyle: true, Credentials: aws.AnonymousCredentials{}})
	if _, err := c.CreateBucket(context.Background(), &awss3.CreateBucketInput{Bucket: aws.String("answers")}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAFAKE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fake-secret")
	t.Setenv("AWS_REGION", "us-east-1")
	a, err := OpenAnswers(context.Background(), "s3://answers/agni", WithEndpoints(srv.URL, ""))
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, a)
	if _, err := c.HeadObject(context.Background(), &awss3.HeadObjectInput{Bucket: aws.String("answers"), Key: aws.String("agni/ab/" + answersKey)}); err != nil {
		t.Errorf("the bucket holds no object at agni/ab/%s: %v", answersKey, err)
	}
}

// A bare path, an unknown scheme and a bucket with no name are refused, and an empty value opens
// nothing.
func TestAnswersRefuseABadURL(t *testing.T) {
	for _, v := range []string{"/srv/agni/answers", "ftp://host/answers", "s3:///prefix", "azblob://account"} {
		if _, err := OpenAnswers(context.Background(), v); err == nil || !strings.Contains(err.Error(), "--answers-store") {
			t.Errorf("OpenAnswers(%q) = %v; want a refusal naming --answers-store", v, err)
		}
	}
	if a, err := OpenAnswers(context.Background(), ""); a != nil || err != nil {
		t.Errorf("OpenAnswers(\"\") = %v, %v; want nothing", a, err)
	}
}

// --answers-store over a GCS bucket keeps each entry as an object under the prefix, against the fake
// GCS server the bucket mount tests use (agni issue 2084).
func TestAnswersKeepToAGCSBucket(t *testing.T) {
	gcs, err := fakestorage.NewServerWithOptions(fakestorage.Options{Scheme: "http", Host: "127.0.0.1", Port: 0})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(gcs.Stop)
	gcs.CreateBucketWithOpts(fakestorage.CreateBucketOpts{Name: "answers"})
	a, err := OpenAnswers(context.Background(), "gs://answers/agni", WithEndpoints("", gcs.URL()+"/storage/v1/"))
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, a)
	obj, err := gcs.GetObject("answers", "agni/ab/"+answersKey)
	if err != nil || string(obj.Content) != "second" {
		t.Errorf("the bucket holds %q at agni/ab/%s, %v; want the second value put", obj.Content, answersKey, err)
	}
}

// --answers-store over an Azure Blob Storage container keeps each entry as a blob under the prefix,
// against Azurite at AZURITE_BLOB_URL, which hack/test_stores.sh starts (agni issue 2084). Without
// it the test is skipped.
func TestAnswersKeepToABlobContainer(t *testing.T) {
	endpoint := os.Getenv("AZURITE_BLOB_URL")
	if endpoint == "" {
		t.Skip("AZURITE_BLOB_URL is unset; run hack/test_stores.sh")
	}
	const account = "devstoreaccount1"
	t.Setenv("AZURE_STORAGE_KEY", azuriteKey)
	c, err := azdrv.NewClient(account, azdrv.SharedKey{Account: account, Key: azuriteKey}, azdrv.WithEndpoint(endpoint))
	if err != nil {
		t.Fatal(err)
	}
	raw := make([]byte, 6)
	_, _ = rand.Read(raw)
	name := "answers" + hex.EncodeToString(raw)
	if _, err := c.CreateContainer(context.Background(), name, nil); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = c.DeleteContainer(context.Background(), name, nil) })
	a, err := OpenAnswers(context.Background(), "azblob://"+account+"/"+name+"/agni", WithAzBlobEndpoint(endpoint))
	if err != nil {
		t.Fatal(err)
	}
	roundTrip(t, a)
	r, err := c.DownloadStream(context.Background(), name, "agni/ab/"+answersKey, nil)
	if err != nil {
		t.Fatalf("the container holds no blob at agni/ab/%s: %v", answersKey, err)
	}
	defer r.Body.Close()
	if got, err := io.ReadAll(r.Body); err != nil || string(got) != "second" {
		t.Errorf("the blob at agni/ab/%s holds %q, %v; want the second value put", answersKey, got, err)
	}
}

// With WithPartsCache, a bucket's parts keep their local copies past close, so a store opened again
// on the same folder serves a part it held before with no bucket read. The sweep still removes a
// local copy that nothing names (agni issue 2277).
func TestPartsKeepTheirLocalCopyInThePartsCache(t *testing.T) {
	ctx := context.Background()
	var gets atomic.Int64
	fake := gofakes3.New(s3mem.New()).Server()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet || r.Method == http.MethodHead {
			gets.Add(1)
		}
		fake.ServeHTTP(w, r)
	}))
	t.Cleanup(srv.Close)
	c := awss3.New(awss3.Options{Region: "us-east-1", BaseEndpoint: aws.String(srv.URL), UsePathStyle: true, Credentials: aws.AnonymousCredentials{}})
	if _, err := c.CreateBucket(ctx, &awss3.CreateBucketInput{Bucket: aws.String("answers")}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAFAKE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fake-secret")
	t.Setenv("AWS_REGION", "us-east-1")
	cache := t.TempDir()
	open := func() (blobs.Store, func() error) {
		t.Helper()
		s, closeParts, err := OpenParts(ctx, "s3://answers/agni", WithEndpoints(srv.URL, ""), WithPartsCache(cache))
		if err != nil {
			t.Fatal(err)
		}
		return s, closeParts
	}

	first, closeFirst := open()
	h, err := first.Put(ctx, strings.NewReader("a part"))
	if err != nil {
		t.Fatal(err)
	}
	if err := closeFirst(); err != nil {
		t.Fatal(err)
	}

	again, closeAgain := open()
	defer closeAgain()
	gets.Store(0)
	rc, err := again.Open(ctx, h)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(rc)
	rc.Close()
	if string(b) != "a part" {
		t.Fatalf("the reopened store read %q, want the part it held", b)
	}
	if n := gets.Load(); n != 0 {
		t.Errorf("reading a part the parts cache held read the bucket %d times, want none", n)
	}

	copies := func() []string {
		var files []string
		_ = filepath.WalkDir(filepath.Join(cache, "blobs"), func(p string, d os.DirEntry, err error) error {
			if err == nil && d.Type().IsRegular() {
				files = append(files, p)
			}
			return nil
		})
		return files
	}
	if n := len(copies()); n != 1 {
		t.Fatalf("before the sweep, the parts cache holds %d copies, want the one part", n)
	}
	if _, err := again.Sweep(ctx, 0); err != nil {
		t.Fatal(err)
	}
	if files := copies(); len(files) != 0 {
		t.Errorf("after a sweep that names nothing, the parts cache holds %v, want no copy", files)
	}
}

// --parts-cache fronts a bucket alone, so a file:// or empty --answers-store refuses it.
func TestPartsRefuseAPartsCacheWithNoBucket(t *testing.T) {
	for _, value := range []string{"", "file:///" + filepath.ToSlash(t.TempDir())} {
		if _, _, err := OpenParts(context.Background(), value, WithPartsCache(t.TempDir())); err == nil || !strings.Contains(err.Error(), "only a bucket") {
			t.Errorf("OpenParts(%q) with a parts cache answered %v, want a refusal naming the bucket", value, err)
		}
	}
}

// A file:// answers store guards a write on the version a reader saw, across two stores opened on
// one folder, as two servers would (agni issue 2265). The second writer of a version is refused.
func TestAFolderAnswersStoreRefusesAStaleVersion(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	open := func() service.VersionedBlobStore {
		a, err := OpenAnswers(ctx, "file:///"+filepath.ToSlash(dir))
		if err != nil {
			t.Fatal(err)
		}
		vs, ok := a.(service.VersionedBlobStore)
		if !ok {
			t.Fatalf("a file:// answers store is %T, which keeps no versions", a)
		}
		return vs
	}
	one, two := open(), open()
	key := strings.Repeat("ab", 32)
	v0, err := one.PutIfVersion(ctx, key, []byte("first"), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := two.PutIfVersion(ctx, key, []byte("again"), ""); !errors.Is(err, mounts.ErrConflict) {
		t.Errorf("a create over a key that exists = %v; want ErrConflict", err)
	}
	b, v, err := two.GetVersion(ctx, key)
	if err != nil || string(b) != "first" || v != v0 {
		t.Fatalf("GetVersion = %q, %q, %v; want first at %q", b, v, err, v0)
	}
	if _, err := one.PutIfVersion(ctx, key, []byte("one's"), v); err != nil {
		t.Fatal(err)
	}
	if _, err := two.PutIfVersion(ctx, key, []byte("two's"), v); !errors.Is(err, mounts.ErrConflict) {
		t.Errorf("a write on the version another store already wrote past = %v; want ErrConflict", err)
	}
	if b, _, _ := one.GetVersion(ctx, key); string(b) != "one's" {
		t.Errorf("the key holds %q; want the first writer's", b)
	}
}
