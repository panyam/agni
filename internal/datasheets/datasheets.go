// Package datasheets opens the datasheet services agni reads its facts from (agni issue 2523). agni
// reads no folder of PartSpecs itself. An http:// or https:// URI is a datasheet service someone runs,
// such as a team's read pods. A file:// URI is a folder on this machine, and agni starts `agnids
// params serve` over it as a child process and reads that as a client.
//
// The package imports nothing from the datasheet module (C34). It runs agnids as a program.
package datasheets

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/panyam/agni/core/param"
	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	"github.com/panyam/agni/internal/fileurl"
	"github.com/panyam/agni/internal/paramclient"
)

// EnvAgnids names the agnids binary a file:// datasheet service runs, when no flag names one.
const EnvAgnids = "AGNI_AGNIDS"

// startTimeout bounds how long a local service has to load its folder and say where it listens.
const startTimeout = 30 * time.Second

// FindAgnids returns the agnids binary a file:// service runs. It tries named, then $AGNI_AGNIDS,
// then an agnids beside the running binary, then the PATH. The error names every place it looked, so
// a person sees how to point agni at one.
func FindAgnids(named string) (string, error) {
	if named != "" {
		return checkExecutable(named)
	}
	if env := os.Getenv(EnvAgnids); env != "" {
		return checkExecutable(env)
	}
	looked := []string{"--agnids", "$" + EnvAgnids}
	if self, err := os.Executable(); err == nil {
		beside := filepath.Join(filepath.Dir(self), ExeName("agnids", runtime.GOOS))
		if p, err := checkExecutable(beside); err == nil {
			return p, nil
		}
		looked = append(looked, beside)
	}
	if p, err := exec.LookPath("agnids"); err == nil {
		return p, nil
	}
	looked = append(looked, "the PATH")
	return "", fmt.Errorf("a file:// datasheet service runs agnids, and none was found in %s; build it with `make agnids`", strings.Join(looked, ", "))
}

func checkExecutable(p string) (string, error) {
	info, err := os.Stat(p) // #nosec G703 -- the agnids binary the person named, or found beside agni or on the PATH
	if err != nil {
		return "", fmt.Errorf("agnids %s: %w", p, err)
	}
	if !executable(p, info, runtime.GOOS) {
		return "", fmt.Errorf("agnids %s is not an executable file", p)
	}
	return p, nil
}

// ExeName is the file name goos runs a program called name from. Windows runs only a file whose name
// ends in .exe (agni issue 2582).
func ExeName(name, goos string) string {
	if goos == "windows" {
		return name + ".exe"
	}
	return name
}

// executable reports whether goos would run the file at p. Windows has no execute bit, and Go reports
// every Windows file without one, so there the .exe suffix decides.
func executable(p string, info os.FileInfo, goos string) bool {
	if info.IsDir() {
		return false
	}
	if goos == "windows" {
		return strings.EqualFold(filepath.Ext(p), ".exe")
	}
	return info.Mode()&0o111 != 0
}

// Options configure a Pool.
type Options struct {
	// Agnids is the binary a file:// service runs. Empty asks FindAgnids at the first file:// URI, so
	// a run that names only http services never needs one.
	Agnids string
	// Token goes on every call to an http or https service. A local service takes none.
	Token string
	// MaxAge is how long a service's generation is trusted before it is asked again (param.NewRemote).
	MaxAge time.Duration
	// Base resolves a relative file:// path, such as a project's file://./params. Empty is the
	// working directory.
	Base string
	// Log receives a local service's output. Nil discards it, and the last lines still go in the
	// error when the service fails to start.
	Log io.Writer
}

// Service is one datasheet service a Pool opened. A folder's service is param.Immediate, and a service
// across a network is a plain *param.Remote.
type Service interface {
	param.SymbolPrefetcher
	Version() string
	Refresh(ctx context.Context) (bool, error)
}

// onMachine is the client of an agnids the pool started. Its Lookup fetches a part it was not told to
// prefetch, since the service answers at once from this machine, so a read classes the part as it did
// when agni read the folder itself.
type onMachine struct{ *param.Remote }

func (l onMachine) AnswersOnLookup() {}

func (l onMachine) Lookup(mpn string) *parampb.PartSpec {
	// A failed fetch answers nil here. The model's own Prefetch asks again and reports it.
	_ = l.Prefetch(context.Background(), []string{mpn})
	return l.Remote.Lookup(mpn)
}

// Candidates fetches as Lookup does, then answers every maker's entry for the part number (agni issue
// 2503). Without it the embedded Remote's would answer only what was prefetched, and a read would
// find no entry for a part Lookup finds.
func (l onMachine) Candidates(mpn string) []*parampb.PartSpec {
	_ = l.Prefetch(context.Background(), []string{mpn})
	return l.Remote.Candidates(mpn)
}

// Pool opens datasheet services and keeps one client per service, so every project and request that
// names the same URI shares one cache and, for a folder, one child process. Close stops the children.
// A Pool is safe for concurrent use.
type Pool struct {
	opts Options

	mu       sync.Mutex
	remotes  map[string]Service
	clients  map[string]*paramclient.Client
	children []*child
	closed   bool
}

// NewPool returns an empty Pool. It starts nothing until Open.
func NewPool(opts Options) *Pool {
	return &Pool{opts: opts, remotes: map[string]Service{}, clients: map[string]*paramclient.Client{}}
}

// Open returns the client for uri, starting a local service the first time a file:// folder is named.
// The service answers one generation call before Open returns, so a wrong URL or a folder that does
// not load fails here, by name.
func (p *Pool) Open(ctx context.Context, uri string) (Service, error) {
	key, local, err := p.normalize(uri)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, errors.New("datasheets: the pool is closed")
	}
	if r, ok := p.remotes[key]; ok {
		return r, nil
	}
	base, token := key, p.opts.Token
	if local != "" {
		c, err := p.start(ctx, local)
		if err != nil {
			return nil, fmt.Errorf("datasheets %s: %w", uri, err)
		}
		p.children = append(p.children, c)
		base, token = c.url, ""
	}
	client := paramclient.New(strings.TrimSuffix(base, "/"), token)
	if _, err := client.Generation(ctx); err != nil {
		return nil, fmt.Errorf("datasheets %s: %w", uri, err)
	}
	var r Service = param.NewRemote(client, p.opts.MaxAge)
	if local != "" {
		r = onMachine{r.(*param.Remote)}
	}
	p.remotes[key] = r
	p.clients[key] = client
	return r, nil
}

// List returns every spec the service at uri publishes, opening it as Open does, for a query of the
// corpus itself (agni issue 2523).
func (p *Pool) List(ctx context.Context, uri string) ([]*parampb.PartSpec, error) {
	if _, err := p.Open(ctx, uri); err != nil {
		return nil, err
	}
	key, _, err := p.normalize(uri)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	client := p.clients[key]
	p.mu.Unlock()
	specs, _, err := client.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("datasheets %s: %w", uri, err)
	}
	return specs, nil
}

// Layer opens every uri and layers them in order, so the first service that seeds a part answers for
// it, as a project's params/ folders did. It returns nil for no uris. Every layer reports name to a
// citation, since a citation says whose corpus it read and not which of its services.
func (p *Pool) Layer(ctx context.Context, name string, uris []string) (param.ParamProvider, error) {
	if len(uris) == 0 {
		return nil, nil
	}
	var out param.Layered
	for _, u := range uris {
		r, err := p.Open(ctx, u)
		if err != nil {
			return nil, err
		}
		out = append(out, param.Layer{Name: name, Provider: r})
	}
	if len(out) == 1 {
		return out[0].Provider, nil
	}
	return out, nil
}

// Close stops every local service the pool started and forgets every client. It returns the first
// error a child reports on its way out. A closed pool opens nothing more.
func (p *Pool) Close() error {
	p.mu.Lock()
	children := p.children
	p.children, p.remotes, p.clients, p.closed = nil, map[string]Service{}, map[string]*paramclient.Client{}, true
	p.mu.Unlock()
	var first error
	for _, c := range children {
		if err := c.stop(); err != nil && first == nil {
			first = err
		}
	}
	return first
}

// normalize returns the key a Pool keeps uri under and, for a file:// URI, the absolute folder.
func (p *Pool) normalize(uri string) (key, local string, err error) {
	uri = strings.TrimSpace(uri)
	u, err := url.Parse(uri)
	if err != nil {
		return "", "", fmt.Errorf("datasheets %q: %w", uri, err)
	}
	switch u.Scheme {
	case "http", "https":
		if u.Host == "" {
			return "", "", fmt.Errorf("datasheets %q names no host", uri)
		}
		return strings.TrimSuffix(uri, "/"), "", nil
	case "file":
		dir := FilePath(uri)
		if !filepath.IsAbs(dir) {
			base := p.opts.Base
			if base == "" {
				if base, err = os.Getwd(); err != nil {
					return "", "", err
				}
			}
			dir = filepath.Join(base, dir)
		}
		dir = filepath.Clean(dir)
		info, err := os.Stat(dir)
		if err != nil {
			return "", "", fmt.Errorf("datasheets %q: %w", uri, err)
		}
		if !info.IsDir() {
			return "", "", fmt.Errorf("datasheets %q is not a folder", uri)
		}
		return fileurl.FromPath(dir), dir, nil
	}
	return "", "", fmt.Errorf("datasheets %q: want an http://, https:// or file:// URI", uri)
}

// FilePath is the folder a file:// URI names, relative when the URI is, as in file://./params. It
// returns "" for any other URI.
func FilePath(uri string) string {
	rest, ok := strings.CutPrefix(strings.TrimSpace(uri), fileurl.Scheme)
	if !ok {
		return ""
	}
	return fileurl.Path(rest)
}

// IsFile reports whether uri names a folder on this machine.
func IsFile(uri string) bool { return strings.HasPrefix(strings.TrimSpace(uri), "file://") }

// listening matches the line agnids params serve prints once it listens.
var listening = regexp.MustCompile(`at (http://[^/\s]+)/`)

// child is one agnids params serve the pool started.
type child struct {
	url   string
	cmd   *exec.Cmd
	stdin io.WriteCloser
	done  chan error
}

// start runs agnids params serve over dir on a free port and waits for the line naming its address.
func (p *Pool) start(ctx context.Context, dir string) (*child, error) {
	bin := p.opts.Agnids
	if bin == "" {
		found, err := FindAgnids("")
		if err != nil {
			return nil, err
		}
		p.opts.Agnids, bin = found, found
	}
	return startChild(ctx, bin, dir, p.opts.Log)
}

// Start runs agnids params serve over dir on a free port and returns the URL it serves at, and a stop
// that ends it. A caller that needs a datasheet service by URL, such as a test naming one in a rule
// set, starts it this way. A Pool starts its own.
func Start(ctx context.Context, agnids, dir string) (url string, stop func() error, err error) {
	c, err := startChild(ctx, agnids, dir, nil)
	if err != nil {
		return "", nil, err
	}
	return c.url, c.stop, nil
}

func startChild(ctx context.Context, bin, dir string, log io.Writer) (*child, error) {
	// Not CommandContext: the child outlives the call that started it, and stops at Close or when
	// agni exits and its stdin closes.
	cmd := exec.Command(bin, "params", "serve", dir, "--addr", "127.0.0.1:0", "--exit-with-stdin") // #nosec G204 -- the agnids the person named, with arguments this function builds
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	c := &child{cmd: cmd, stdin: stdin, done: make(chan error, 1)}
	found := make(chan string, 1)
	tail := &lastLines{}
	go func() {
		sc := bufio.NewScanner(stderr)
		for sc.Scan() {
			line := sc.Text()
			tail.add(line)
			if log != nil {
				fmt.Fprintln(log, line)
			}
			if m := listening.FindStringSubmatch(line); m != nil {
				select {
				case found <- m[1]:
				default:
				}
			}
		}
		c.done <- cmd.Wait()
	}()
	timer := time.NewTimer(startTimeout)
	defer timer.Stop()
	select {
	case c.url = <-found:
		return c, nil
	case err := <-c.done:
		return nil, fmt.Errorf("agnids params serve %s exited before it listened: %v%s", dir, err, tail.String())
	case <-timer.C:
	case <-ctx.Done():
	}
	_ = c.stop()
	return nil, fmt.Errorf("agnids params serve %s did not say where it listens within %s%s", dir, startTimeout, tail.String())
}

// stop closes the child's stdin, which ends it, and kills it if it has not exited a few seconds later.
func (c *child) stop() error {
	_ = c.stdin.Close()
	select {
	case <-c.done:
		return nil
	case <-time.After(5 * time.Second):
	}
	_ = c.cmd.Process.Kill()
	<-c.done
	return nil
}

// lastLines keeps the last few lines of a child's output for an error.
type lastLines struct {
	mu    sync.Mutex
	lines []string
}

func (l *lastLines) add(s string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, s)
	if len(l.lines) > 8 {
		l.lines = l.lines[1:]
	}
}

func (l *lastLines) String() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.lines) == 0 {
		return ""
	}
	return ":\n  " + strings.Join(l.lines, "\n  ")
}
