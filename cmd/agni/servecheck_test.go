package main

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runServeCheck runs agni serve --config <yml> --check and returns what it printed and its error.
func runServeCheck(t *testing.T, yml string) (string, error) {
	t.Helper()
	t.Setenv("AGNI_CONFIG_DIR", t.TempDir())
	path := filepath.Join(t.TempDir(), "serve.yaml")
	if err := os.WriteFile(path, []byte(yml), 0o600); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	cmd := rootCmd()
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"serve", "--config", path, "--check"})
	err := cmd.Execute()
	return out.String(), err
}

// fakeIssuer serves a discovery document naming its own URL as the issuer.
func fakeIssuer(t *testing.T) *httptest.Server {
	t.Helper()
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/t1/v2.0/.well-known/openid-configuration" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"issuer":"` + srv.URL + `/t1/v2.0"}`))
	}))
	t.Cleanup(srv.Close)
	return srv
}

// --check reads the issuer's discovery document, says so, and names an issuer it can't read
// (agni issue 2269). A store in a folder has nothing to reach and is skipped.
func TestServeCheckNamesAnIssuerItCannotRead(t *testing.T) {
	issuer := fakeIssuer(t).URL + "/t1/v2.0"
	store := "file:///" + strings.TrimPrefix(filepath.ToSlash(t.TempDir()), "/")
	signin := "\n  signin: {client_id: app, allow: [group:g], issuer: %s}\n"

	out, err := runServeCheck(t, "store: "+store+"\nazure:"+strings.ReplaceAll(signin, "%s", issuer))
	if err != nil {
		t.Fatalf("--check with a live issuer: %v\n%s", err, out)
	}
	for _, want := range []string{"ok    issuer", "skip  store", "all 2 checks passed"} {
		if !strings.Contains(out, want) {
			t.Errorf("--check printed\n%s\nwant a line with %q", out, want)
		}
	}

	wrong := strings.Replace(issuer, "/t1/", "/t2/", 1)
	out, err = runServeCheck(t, "store: "+store+"\nazure:"+strings.ReplaceAll(signin, "%s", wrong))
	if err == nil || !strings.Contains(err.Error(), "1 of 2 checks failed") {
		t.Errorf("--check with an issuer that answers 404: err = %v; want 1 of 2 failed", err)
	}
	if !strings.Contains(out, "FAIL  issuer         "+wrong+": discovery answered 404") {
		t.Errorf("--check printed\n%s\nwant the issuer's FAIL line", out)
	}
}

// --check writes a probe to each bucket the server writes, lists each design container, and names
// the one it can't reach (agni issue 2269). Azurite has no roles, so a container that isn't there
// stands in for one the identity has no role on.
func TestServeCheckNamesAContainerItCannotReach(t *testing.T) {
	endpoint, c := azurite(t)
	t.Setenv("AZURE_STORAGE_KEY", azuriteKey)
	agni := newBlobContainer(t, c, false)
	designs := newBlobContainer(t, c, false)
	cache := t.TempDir()
	cfg := func(answers string) string {
		return "uploads_cache: " + cache + "\nazure:\n  storage:\n    account: " + azuriteAccount + "\n    endpoint: \"" + endpoint + "\"\n" +
			"    uploads: " + agni + "/uploads\n    answers: " + answers + "\n" +
			"    designs: [{name: boards, container: " + designs + "}]\n"
	}

	out, err := runServeCheck(t, cfg(agni+"/answers"))
	if err != nil {
		t.Fatalf("--check over Azurite: %v\n%s", err, out)
	}
	for _, want := range []string{"ok    uploads", "ok    answers", "ok    mount boards", "ok    uploads cache", "held, limit", "all 4 checks passed"} {
		if !strings.Contains(out, want) {
			t.Errorf("--check printed\n%s\nwant a line with %q", out, want)
		}
	}

	out, err = runServeCheck(t, cfg("cmissing/answers"))
	if err == nil || !strings.Contains(err.Error(), "1 of 4 checks failed") {
		t.Errorf("--check with no answers container: err = %v; want 1 of 4 failed\n%s", err, out)
	}
	if !strings.Contains(out, "FAIL  answers        azblob://"+azuriteAccount+"/cmissing/answers: ") {
		t.Errorf("--check printed\n%s\nwant the answers container's FAIL line", out)
	}

	// A bound past the volume's free space would let the claim fill before a trim ran.
	out, _ = runServeCheck(t, "uploads_cache_max_bytes: 4611686018427387904\n"+cfg(agni+"/answers"))
	if !strings.Contains(out, "FAIL  uploads cache") || !strings.Contains(out, "lower --cache-uploads-max-bytes") {
		t.Errorf("--check with a cache bound past the volume printed\n%s\nwant the uploads cache's FAIL line", out)
	}

	t.Setenv("AZURE_STORAGE_KEY", strings.Repeat("A", 86)+"==")
	out, _ = runServeCheck(t, cfg(agni+"/answers"))
	if n := strings.Count(out, "FAIL"); n != 3 {
		t.Errorf("--check with the wrong account key printed\n%s\nwant 3 FAIL lines, got %d", out, n)
	}
}

// --check pings a postgres:// store and names one whose role doesn't exist.
func TestServeCheckNamesAPostgresRoleThatIsMissing(t *testing.T) {
	pg := os.Getenv("AGNI_TEST_POSTGRES")
	if pg == "" {
		t.Skip("AGNI_TEST_POSTGRES is unset; run make test-stores")
	}
	out, err := runServeCheck(t, "store: "+pg+"\n")
	if err != nil || !strings.Contains(out, "ok    store") {
		t.Fatalf("--check over %s: %v\n%s", redactURL(pg), err, out)
	}
	missing := strings.Replace(pg, "://", "://nosuchrole@", 1)
	if i := strings.Index(pg, "@"); i >= 0 {
		missing = "postgres://nosuchrole" + pg[i:]
	}
	out, err = runServeCheck(t, "store: "+missing+"\n")
	if err == nil || !strings.Contains(out, "FAIL  store") || !strings.Contains(out, "nosuchrole") {
		t.Errorf("--check with a missing role: err = %v; want a store FAIL line naming it\n%s", err, out)
	}
}

// --check lists each S3 mount through the bucket driver's Check, as it does a Blob Storage one, and
// names a missing bucket and a prefix with nothing under it (agni issue 2293).
func TestServeCheckNamesAnS3MountItCannotList(t *testing.T) {
	endpoint, c := fakeS3(t)
	putS3(t, c, "boards/gw/gateway.kicad_sch", []byte("(kicad_sch)"))
	t.Setenv("AWS_ACCESS_KEY_ID", "AKIAFAKE")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "fake-secret")
	t.Setenv("AWS_REGION", "us-east-1")
	store := "file:///" + strings.TrimPrefix(filepath.ToSlash(t.TempDir()), "/")
	out, err := runServeCheck(t, "store: "+store+"\ns3_endpoint: "+endpoint+"\nbootstrap:\n  mounts:\n"+
		"    - {id: boards, source: s3://designs/boards}\n"+
		"    - {id: typo, source: s3://designs/bords}\n"+
		"    - {id: gone, source: s3://nosuchbucket/boards}\n"+
		"    - {id: theirs, source: s3://designs/boards, connection: aws}\n")
	if err == nil || !strings.Contains(err.Error(), "2 of 5 checks failed") {
		t.Errorf("--check over three S3 mounts, two of them wrong: err = %v; want 2 of 5 failed\n%s", err, out)
	}
	for _, want := range []string{"ok    mount boards", "FAIL  mount typo", "FAIL  mount gone", "skip  mount theirs", "signs as the connection aws"} {
		if !strings.Contains(out, want) {
			t.Errorf("--check printed\n%s\nwant a line with %q", out, want)
		}
	}
}

// --check names each deprecated key a config uses with its replacement, and each key --role serve
// skips, and --strict fails on them, so a pipeline can check a config before a rollout (agni issue
// 2376).
func TestServeCheckWarnsOfDeprecatedAndSkippedKeys(t *testing.T) {
	t.Setenv("AGNI_CONFIG_DIR", t.TempDir())
	dir := t.TempDir()
	slash := strings.TrimPrefix(filepath.ToSlash(dir), "/")
	path := filepath.Join(dir, "serve.yaml")
	yml := "store: sqlite:///" + slash + "/agni.db\nuploads: file:///" + slash + "/files\nanswers_store: file:///" + slash + "/answers\nuploads_cache: /" + slash + "/cache\npoll: 5m\n"
	if err := os.WriteFile(path, []byte(yml), 0o600); err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (string, error) {
		var out strings.Builder
		cmd := rootCmd()
		cmd.SetOut(&out)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(append([]string{"serve", "--check", "--role", "serve", "--config", path}, args...))
		err := cmd.Execute()
		return out.String(), err
	}
	out, err := run()
	if err != nil {
		t.Fatalf("serve --check = %v; want warnings without failing\n%s", err, out)
	}
	for _, want := range []string{"WARN", "--uploads-cache", "--cache-uploads-dir", "poll"} {
		if !strings.Contains(out, want) {
			t.Errorf("serve --check printed\n%s\nwant it to name %s", out, want)
		}
	}
	if out, err := run("--strict"); err == nil || !strings.Contains(err.Error(), "--strict") {
		t.Errorf("serve --check --strict = %v; want it to fail on the warnings\n%s", err, out)
	}
}
