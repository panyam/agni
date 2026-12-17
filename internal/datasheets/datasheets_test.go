package datasheets

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/panyam/agni/internal/paramtest"

	"github.com/panyam/agni/core/param"
	"github.com/panyam/agni/internal/datasheets/agnidstest"
	"github.com/panyam/agni/internal/fileurl"
)

// agnids is the binary TestMain builds from the datasheet module, so these tests run the real child.
var agnids string

func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "agnids-")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if agnids, err = agnidstest.Build(dir); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

const lm1117 = "../../core/param/testdata/lm1117.textproto"

// folder writes a corpus holding LM1117 with the given device class.
func folder(t *testing.T, class string) string {
	t.Helper()
	b, err := os.ReadFile(lm1117)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	spec := strings.Replace(string(b), `device_class: "ldo"`, fmt.Sprintf("device_class: %q", class), 1)
	if spec == string(b) && class != "ldo" {
		t.Fatal("the fixture's device_class line moved")
	}
	if err := os.WriteFile(filepath.Join(dir, "lm1117.textproto"), []byte(spec), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func lookup(t *testing.T, p param.ParamProvider, mpn string) string {
	t.Helper()
	if err := p.(param.Prefetcher).Prefetch(context.Background(), []string{mpn}); err != nil {
		t.Fatal(err)
	}
	return p.Lookup(mpn).GetDeviceClass()
}

func TestAFileURIStartsALocalServiceAndReadsItAsAClient(t *testing.T) {
	pool := NewPool(Options{Agnids: agnids})
	t.Cleanup(func() { _ = pool.Close() })
	r, err := pool.Open(context.Background(), fileurl.FromPath(folder(t, "ldo")))
	if err != nil {
		t.Fatal(err)
	}
	if got := lookup(t, r, "LM1117"); got != "ldo" {
		t.Fatalf("LM1117's class = %q, want ldo", got)
	}
}

// A folder's service answers a lookup it was not told to prefetch, since it runs on this machine, so
// a read classes parts through it (param.Immediate). The same service named by its http:// address
// answers only what was prefetched, as a team's corpus across a network does (agni issue 2501).
func TestOnlyAFoldersServiceAnswersOnLookup(t *testing.T) {
	pool := NewPool(Options{Agnids: agnids})
	t.Cleanup(func() { _ = pool.Close() })
	r, err := pool.Open(context.Background(), fileurl.FromPath(folder(t, "ldo")))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := r.(param.Immediate); !ok {
		t.Fatalf("%T is not param.Immediate", r)
	}
	if got := r.Lookup("LM1117").GetDeviceClass(); got != "ldo" {
		t.Fatalf("LM1117's class before a prefetch = %q, want ldo", got)
	}
	remote, err := pool.Open(context.Background(), pool.children[0].url)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := remote.(param.Immediate); ok {
		t.Fatalf("the http:// service %T is param.Immediate", remote)
	}
	if got := remote.Lookup("LM1117"); got != nil {
		t.Fatalf("the http:// service answered before a prefetch: %v", got.GetMpn())
	}
}

func TestOneFolderNamedTwiceSharesOneChild(t *testing.T) {
	pool := NewPool(Options{Agnids: agnids})
	t.Cleanup(func() { _ = pool.Close() })
	dir := folder(t, "ldo")
	a, err := pool.Open(context.Background(), fileurl.FromPath(dir))
	if err != nil {
		t.Fatal(err)
	}
	b, err := pool.Open(context.Background(), fileurl.FromPath(dir)+"/")
	if err != nil {
		t.Fatal(err)
	}
	if a != b || len(pool.children) != 1 {
		t.Fatalf("same client %v, %d children; want one shared client and one child", a == b, len(pool.children))
	}
}

func TestARelativeFileURIResolvesAgainstTheBase(t *testing.T) {
	dir := folder(t, "ldo")
	pool := NewPool(Options{Agnids: agnids, Base: filepath.Dir(dir)})
	t.Cleanup(func() { _ = pool.Close() })
	r, err := pool.Open(context.Background(), "file://./"+filepath.Base(dir))
	if err != nil {
		t.Fatal(err)
	}
	if got := lookup(t, r, "LM1117"); got != "ldo" {
		t.Fatalf("LM1117's class = %q, want ldo", got)
	}
}

func TestTheFirstServiceThatSeedsAPartAnswersForIt(t *testing.T) {
	pool := NewPool(Options{Agnids: agnids})
	t.Cleanup(func() { _ = pool.Close() })
	over, under := folder(t, "regulator"), folder(t, "ldo")
	p, err := pool.Layer(context.Background(), param.CorpusProject, []string{fileurl.FromPath(over), fileurl.FromPath(under)})
	if err != nil {
		t.Fatal(err)
	}
	if got := lookup(t, p, "LM1117"); got != "regulator" {
		t.Fatalf("LM1117's class = %q, want the first folder's regulator", got)
	}
	if got := p.(param.CorpusNamer).CorpusOf(p.Lookup("LM1117")); got != param.CorpusProject {
		t.Fatalf("CorpusOf = %q, want %q", got, param.CorpusProject)
	}
}

// A project's two folders merge by parameter, so a value only the second states still answers
// (agni issue 2706).
func TestALaterServiceFillsAValueTheFirstLacks(t *testing.T) {
	pool := NewPool(Options{Agnids: agnids})
	t.Cleanup(func() { _ = pool.Close() })
	over, under := folder(t, "regulator"), folder(t, "ldo")
	extra := `parameters { symbol: "UVLO" limit_kind: LIMIT_KIND_CHARACTERISTIC value { typ: 2.4 } unit: "V" prov { doc_ref: "snos412q" page: 5 method: "hand" confidence: 1 } }`
	f, err := os.OpenFile(filepath.Join(under, "lm1117.textproto"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteString("\n" + extra + "\n"); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()
	p, err := pool.Layer(context.Background(), param.CorpusProject, []string{fileurl.FromPath(over), fileurl.FromPath(under)})
	if err != nil {
		t.Fatal(err)
	}
	if got := lookup(t, p, "LM1117"); got != "regulator" {
		t.Fatalf("LM1117's class = %q, want the first folder's regulator", got)
	}
	if !param.StatedSymbols(p.Lookup("LM1117"))["UVLO"] {
		t.Error("the second folder's UVLO is missing, so the first folder hid it")
	}
	if n := len(p.Lookup("LM1117").GetParameters()); n != 8 {
		t.Errorf("the merged LM1117 has %d rows, want the first folder's 7 and UVLO", n)
	}
}

func TestCloseStopsTheLocalService(t *testing.T) {
	pool := NewPool(Options{Agnids: agnids})
	if _, err := pool.Open(context.Background(), fileurl.FromPath(folder(t, "ldo"))); err != nil {
		t.Fatal(err)
	}
	url := pool.children[0].url
	if resp, err := http.Get(url + "/healthz"); err != nil {
		t.Fatalf("the control: the running service didn't answer: %v", err)
	} else {
		_ = resp.Body.Close()
	}
	start := time.Now()
	if err := pool.Close(); err != nil {
		t.Fatal(err)
	}
	// Under the 5 s kill, so the child stopped because its stdin closed.
	if took := time.Since(start); took > 3*time.Second {
		t.Fatalf("Close took %s; the child didn't stop when its stdin closed", took)
	}
	client := http.Client{Timeout: 2 * time.Second}
	if resp, err := client.Get(url + "/healthz"); err == nil {
		_ = resp.Body.Close()
		t.Fatalf("%s still answers after Close", url)
	}
	if _, err := pool.Open(context.Background(), fileurl.FromPath(folder(t, "ldo"))); err == nil {
		t.Fatal("a closed pool opened a service")
	}
}

func TestAFolderThatDoesNotLoadFailsAtOpenNamingTheFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "broken.textproto"), []byte("mpn: \"X\"\nnot_a_field: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	pool := NewPool(Options{Agnids: agnids})
	t.Cleanup(func() { _ = pool.Close() })
	_, err := pool.Open(context.Background(), fileurl.FromPath(dir))
	if err == nil || !strings.Contains(err.Error(), "broken.textproto") {
		t.Fatalf("err = %v, want one naming broken.textproto", err)
	}
}

func TestAURIThatIsNotAServiceIsRefused(t *testing.T) {
	pool := NewPool(Options{Agnids: agnids})
	for _, uri := range []string{"params", "s3://bucket/corpus", "http://", fileurl.FromPath(filepath.Join(t.TempDir(), "absent"))} {
		if _, err := pool.Open(context.Background(), uri); err == nil {
			t.Errorf("Open(%q) succeeded", uri)
		}
	}
}

func TestFindAgnidsTriesTheFlagThenTheEnvironmentThenThePath(t *testing.T) {
	exe := func(dir string) string {
		p := filepath.Join(dir, ExeName("agnids", runtime.GOOS))
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	flag, env, path := exe(t.TempDir()), exe(t.TempDir()), exe(t.TempDir())
	t.Setenv("PATH", filepath.Dir(path))
	t.Setenv(EnvAgnids, env)
	if got, err := FindAgnids(flag); err != nil || got != flag {
		t.Errorf("with a flag: %q, %v; want %q", got, err, flag)
	}
	if got, err := FindAgnids(""); err != nil || got != env {
		t.Errorf("with the environment: %q, %v; want %q", got, err, env)
	}
	t.Setenv(EnvAgnids, "")
	if got, err := FindAgnids(""); err != nil || got != path {
		t.Errorf("on the PATH: %q, %v; want %q", got, err, path)
	}
	t.Setenv("PATH", t.TempDir())
	if _, err := FindAgnids(""); err == nil || !strings.Contains(err.Error(), "make agnids") {
		t.Errorf("with none: %v, want an error saying how to build one", err)
	}
}

// Windows runs agnids.exe and never a bare agnids, and Go reports no execute bit for either (agni
// issue 2582). Elsewhere the execute bit decides. The modes are given, not read off a file, so every
// case runs on every OS (agni issue 2585).
func TestAWindowsExecutableIsKnownByItsExeSuffix(t *testing.T) {
	cases := []struct {
		name string
		info os.FileInfo
		goos string
		want bool
	}{
		{"agnids.exe", fakeInfo{mode: 0o666}, "windows", true},
		{"agnids", fakeInfo{mode: 0o666}, "windows", false},
		{"agnids", fakeInfo{mode: 0o755}, "linux", true},
		{"agnids", fakeInfo{mode: 0o644}, "linux", false},
		{"bin.exe", fakeInfo{mode: 0o777 | os.ModeDir}, "windows", false},
	}
	for _, c := range cases {
		if got := executable(c.name, c.info, c.goos); got != c.want {
			t.Errorf("executable(%s, %v) on %s = %v, want %v", c.name, c.info.Mode(), c.goos, got, c.want)
		}
	}
	if len(cases) != 5 {
		t.Fatalf("ran %d cases, want 5", len(cases))
	}
	if got := ExeName("agnids", "windows"); got != "agnids.exe" {
		t.Errorf("ExeName on windows = %q, want agnids.exe", got)
	}
	if got := ExeName("agnids", "darwin"); got != "agnids" {
		t.Errorf("ExeName on darwin = %q, want agnids", got)
	}
}

// fakeInfo is an os.FileInfo with a mode, for executable's cases.
type fakeInfo struct{ mode os.FileMode }

func (f fakeInfo) Name() string       { return "" }
func (f fakeInfo) Size() int64        { return 0 }
func (f fakeInfo) Mode() os.FileMode  { return f.mode }
func (f fakeInfo) ModTime() time.Time { return time.Time{} }
func (f fakeInfo) IsDir() bool        { return f.mode.IsDir() }
func (f fakeInfo) Sys() any           { return nil }

// A folder's service answers every maker's entry for a part number it was not told to prefetch, as its
// Lookup answers the first (agni issue 2503). Its embedded Remote alone answers none.
func TestAFoldersServiceAnswersEveryMakersEntryOnLookup(t *testing.T) {
	two := "mpn: \"2N7002\"\nmanufacturer: \"onsemi\"\ndevice_class: \"nmos\"\n"
	fsys := fstest.MapFS{
		"a.textproto": {Data: []byte(two)},
		"b.textproto": {Data: []byte(strings.Replace(two, "onsemi", "Nexperia", 1))},
	}
	d, err := paramtest.NewFolder(fsys)
	if err != nil {
		t.Fatal(err)
	}
	remote := param.NewRemote(d, time.Minute)
	if got := remote.Candidates("2N7002"); len(got) != 0 {
		t.Fatalf("the Remote before any fetch answers %d entries; want none (the control)", len(got))
	}
	if got := (onMachine{Remote: remote}).Candidates("2N7002"); len(got) != 2 {
		t.Errorf("the folder's service answers %d entries; want both makers'", len(got))
	}
}
