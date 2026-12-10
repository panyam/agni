package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"time"

	"connectrpc.com/connect"
	"gopkg.in/yaml.v3"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// rolesExecutable is the agni binary a roles run starts. A test points it at the test binary, which
// runs the CLI when AGNI_TEST_RUN_CLI is set.
var rolesExecutable = os.Executable

// rolesPrepareLimit is how long the ingest process may take to prepare the design.
const rolesPrepareLimit = 15 * time.Minute

// rolesRun profiles the design as two agni serve processes over one set of stores, as a deployment
// that splits ingest from serving would run them (agni issue 2265). The ingest process takes the
// design through --ingest-mount, as a customer's drop arrives, and prepares its parts. Once every
// part is done it stops, and a serve process starts over the same stores with no mount at all, so
// it can only read what ingest wrote. A viewer walks the stored design on it. Each process writes
// its own --diagnostics file, so neither's heap or garbage reaches the other's numbers.
//
// folder is the design's folder. It is copied into a mount of its own, so the ingest process
// proposes this design and nothing beside it.
func rolesRun(ctx context.Context, folder string) (*feedback.RolesRun, error) {
	exe, err := rolesExecutable()
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp("", "agni-roles-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	// A design that extends its project's project.yaml needs the project in the mount, so the mount
	// is the folder its extends names, read in place. A design with no project is copied into a mount
	// of its own, so the ingest process proposes it and nothing beside it.
	decl := designYAMLIn(folder)
	drop := ""
	if decl.Extends != "" {
		drop = filepath.Dir(filepath.Join(folder, filepath.FromSlash(decl.Extends)))
	}
	if drop == "" {
		drop = filepath.Join(dir, "drop")
		if err := copyFolder(folder, filepath.Join(drop, "design")); err != nil {
			return nil, err
		}
	}
	url := func(name string) string { return "file:///" + filepath.ToSlash(filepath.Join(dir, name)) }
	stores := []string{
		"serve", "--api-only", "--warm-seeds=false", "--diagnostics-interval", "1s",
		"--store", url("store"), "--uploads", url("uploads"), "--answers-store", url("answers"),
		"--answers-version", "trial-roles",
	}
	run := &feedback.RolesRun{}

	// --ingest-mount looks at the mount as the server starts, so the time runs from its launch.
	start := time.Now()
	ingest, err := startRole(ctx, exe, filepath.Join(dir, "ingest.jsonl"), append(stores, "--mount", "drop="+drop, "--ingest-mount", "drop"))
	if err != nil {
		return nil, err
	}
	designs, err := waitPrepared(ctx, ingest)
	run.PrepareTook, run.Designs = time.Since(start), len(designs)
	ingest.stop()
	if err != nil {
		return nil, fmt.Errorf("the ingest process: %w", err)
	}
	walked := designs[0]
	if decl.Name != "" && slices.Contains(designs, "designs/"+decl.Name) {
		walked = "designs/" + decl.Name
	}
	if run.Ingest, err = ingest.read(); err != nil {
		return nil, err
	}

	serve, err := startRole(ctx, exe, filepath.Join(dir, "serve.jsonl"), stores)
	if err != nil {
		return nil, err
	}
	record := func(step feedback.ViewerStep, c stepCost, err error) {
		s := feedback.ProfileStep{Step: step, Status: feedback.StatusOK, Duration: c.took, Answer: c.answer, Built: c.built, Restored: c.restored, Kept: c.kept}
		switch {
		case errors.Is(err, errStepSkipped):
			s.Status = feedback.StatusSkipped
		case err != nil:
			s.Status, s.Error = feedback.StatusFailed, profileErrorKind(err)
		}
		run.ServeSteps = append(run.ServeSteps, s)
	}
	// The viewer's walk first, without its check, so what viewing costs reads apart from what a
	// check adds: a check still builds the engine's model from the board (agni issue 2302).
	srv := &profileServer{url: serve.url, noWarmSeeds: true}
	(&profileViewer{srv: srv, def: &webapi.Snapshot{Design: walked}, id: "roles-1", noCheck: true}).walk(ctx, record)
	// Let the serve process write an interval line after the walk's last request.
	time.Sleep(1500 * time.Millisecond)
	if run.ServeViewing, err = serve.read(); err != nil {
		serve.stop()
		return nil, err
	}
	var c stepCost
	checkStart := time.Now()
	var snap webapi.Snapshot
	err = srv.call(ctx, "SnapshotService/Ingest", &webapi.IngestRequest{Snapshot: &webapi.Snapshot{Design: walked}, SnapshotId: "roles-check"}, &snap, &c)
	if err == nil {
		err = srv.call(ctx, "CheckService/CheckDesign", &webapi.CheckDesignRequest{Snapshot: snap.GetName()}, nil, &c)
	}
	c.took = time.Since(checkStart)
	record(feedback.ViewCheck, c, err)
	time.Sleep(1500 * time.Millisecond)
	serve.stop()
	if run.Serve, err = serve.read(); err != nil {
		return nil, err
	}
	return run, nil
}

// roleProcess is one agni serve process of a roles run.
type roleProcess struct {
	url  string
	diag string
	cmd  *exec.Cmd
}

// startRole starts agni serve with args on a free loopback port, writing its diagnostics to diag,
// and returns once it answers.
func startRole(ctx context.Context, exe, diag string, args []string) (*roleProcess, error) {
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	addr := "127.0.0.1:" + port
	cmd := exec.CommandContext(ctx, exe, append(append([]string{}, args...), "--addr", addr, "--diagnostics", diag)...) // #nosec G204 -- this binary, with arguments this function builds
	log, err := os.Create(diag + ".log")                                                                                // #nosec G304 -- diag is under the run's own temp folder
	if err != nil {
		return nil, err
	}
	cmd.Stdout, cmd.Stderr = log, log
	cmd.Env = append(os.Environ(), "HOME="+filepath.Dir(diag), "XDG_CONFIG_HOME="+filepath.Dir(diag))
	if err := cmd.Start(); err != nil {
		log.Close()
		return nil, err
	}
	p := &roleProcess{url: "http://" + addr, diag: diag, cmd: cmd}
	deadline := time.Now().Add(time.Minute)
	for {
		if resp, err := http.Get(p.url + "/"); err == nil {
			resp.Body.Close()
			return p, nil
		}
		if time.Now().After(deadline) || cmd.ProcessState != nil {
			p.stop()
			b, _ := os.ReadFile(diag + ".log") // #nosec G304 -- diag is under the run's own temp folder
			return nil, fmt.Errorf("agni serve didn't answer on %s within a minute: %s", addr, lastLine(string(b)))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// stop asks the process to stop, as a pod is, and kills it if it hasn't within ten seconds.
func (p *roleProcess) stop() {
	_ = p.cmd.Process.Signal(os.Interrupt)
	done := make(chan struct{})
	go func() {
		_ = p.cmd.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		_ = p.cmd.Process.Kill()
		<-done
	}
}

// read sums the process's --diagnostics lines.
func (p *roleProcess) read() (feedback.ProcessRun, error) {
	f, err := os.Open(p.diag)
	if err != nil {
		return feedback.ProcessRun{}, err
	}
	defer f.Close()
	return feedback.ReadDiagnostics(f)
}

// rolesAddLimit is how long the ingest process may take to add a first design. One that adds none
// by then refused the folder, and its log's last line says why.
const rolesAddLimit = 2 * time.Minute

// waitPrepared waits until the process has added at least one design and every design's parts are
// done, and answers the designs' names.
func waitPrepared(ctx context.Context, p *roleProcess) ([]string, error) {
	designs := webapiconnect.NewDesignServiceClient(http.DefaultClient, p.url)
	start := time.Now()
	for {
		names, done, err := prepared(ctx, designs)
		if err != nil {
			return nil, err
		}
		if done {
			return names, nil
		}
		if len(names) == 0 && time.Since(start) > rolesAddLimit {
			b, _ := os.ReadFile(p.diag + ".log") // #nosec G304 -- diag is under the run's own temp folder
			return nil, fmt.Errorf("it added no design within %s: %s", rolesAddLimit, lastLine(string(b)))
		}
		if time.Since(start) > rolesPrepareLimit {
			return nil, fmt.Errorf("its designs weren't prepared within %s", rolesPrepareLimit)
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(250 * time.Millisecond):
		}
	}
}

// prepared answers the server's designs, and whether each has a manifest whose every producer is
// done, with no build running. A failed build is an error.
func prepared(ctx context.Context, designs webapiconnect.DesignServiceClient) ([]string, bool, error) {
	list, err := designs.ListDesigns(ctx, connect.NewRequest(&webapi.ListDesignsRequest{}))
	if err != nil {
		return nil, false, err
	}
	var names []string
	for _, d := range list.Msg.GetDesigns() {
		names = append(names, d.GetName())
	}
	if len(names) == 0 {
		return nil, false, nil
	}
	for _, name := range names {
		m, err := designs.GetPartsManifest(ctx, connect.NewRequest(&webapi.GetPartsManifestRequest{Name: name + "/partsManifest"}))
		if err != nil {
			return nil, false, err
		}
		if len(m.Msg.GetEntries()) == 0 {
			return names, false, nil
		}
		for _, e := range m.Msg.GetEntries() {
			if e.GetState() == webapi.PartsState_PARTS_STATE_FAILED || e.GetBuilding().GetState() == webapi.PartsState_PARTS_STATE_FAILED {
				return nil, false, fmt.Errorf("a %s build failed", e.GetProducer())
			}
			if e.GetState() != webapi.PartsState_PARTS_STATE_DONE || e.GetBuilding() != nil {
				return names, false, nil
			}
		}
	}
	return names, true, nil
}

// copyFolder copies src's regular files and folders into dst, through an os.Root on each side so no
// link in either can lead outside them.
func copyFolder(src, dst string) error {
	if err := os.MkdirAll(dst, 0o750); err != nil {
		return err
	}
	from, err := os.OpenRoot(src)
	if err != nil {
		return err
	}
	defer from.Close()
	to, err := os.OpenRoot(dst)
	if err != nil {
		return err
	}
	defer to.Close()
	return fs.WalkDir(from.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return to.MkdirAll(p, 0o750)
		}
		if !d.Type().IsRegular() {
			return nil
		}
		b, err := from.ReadFile(p)
		if err != nil {
			return err
		}
		return to.WriteFile(p, b, 0o600)
	})
}

// lastLine is the last line of s, for an error that names why a process stopped.
func lastLine(s string) string {
	for len(s) > 0 && s[len(s)-1] == '\n' {
		s = s[:len(s)-1]
	}
	for i := len(s) - 1; i >= 0; i-- {
		if s[i] == '\n' {
			return s[i+1:]
		}
	}
	return s
}

// designYAML is what rolesRun reads of a design.yaml: the design's name and the project it extends.
type designYAML struct {
	Name    string `yaml:"name"`
	Extends string `yaml:"extends"`
}

// designYAMLIn reads folder's design.yaml, or none when it has none.
func designYAMLIn(folder string) designYAML {
	var d designYAML
	b, err := os.ReadFile(filepath.Join(folder, "design.yaml")) // #nosec G304 -- the design folder the user named
	if err == nil {
		_ = yaml.Unmarshal(b, &d)
	}
	return d
}
