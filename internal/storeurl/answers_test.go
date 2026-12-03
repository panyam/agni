package storeurl

import (
	"bytes"
	"context"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/johannesboyne/gofakes3"
	"github.com/johannesboyne/gofakes3/backend/s3mem"
)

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
	a, err := OpenAnswers(context.Background(), fileURL(dir))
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
