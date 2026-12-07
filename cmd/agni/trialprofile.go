package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"sync"
	"time"

	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/feedback"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/memwatch"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
)

// profileDesign measures what serving the design named by arg costs a server (agni issue 2123). It
// starts the server `agni serve` runs, on a loopback port in this process, and opens the design as
// the viewer does on the server engine. It measures one viewer on a server that has read nothing.
// With viewers above 0 it then measures that many viewers at once on the warm server, and as many
// again on a fresh one, and one viewer on a server that restores the design from an answers store
// another server filled.
// profileOptions are the profile's flags. noWarmSeeds runs its server as `agni serve --warm-seeds=false`
// does, which the Helm chart's pods do.
type profileOptions struct {
	viewers     int
	noWarmSeeds bool
}

func profileDesign(ctx context.Context, arg string, o profileOptions) (*feedback.Profile, error) {
	viewers := o.viewers
	ws, err := workspace()
	if err != nil {
		return nil, err
	}
	src, err := newDesignResolver(ws).Resolve(ctx, arg)
	if err != nil {
		return nil, err
	}
	u, err := mounts.ParseURI(src.NetlistURI)
	if err != nil {
		return nil, err
	}
	m, ok := mountset.Find(ws.Mounts(), u.Mount)
	if !ok {
		return nil, fmt.Errorf("%s resolved to mount %q, which this run has no root for", arg, u.Mount)
	}
	def := &webapi.Snapshot{Uri: src.NetlistURI}
	mem := memwatch.Start()
	defer mem.Stop()
	p := &feedback.Profile{SeedsOff: o.noWarmSeeds}

	srv, err := startProfileServer(m, o.noWarmSeeds)
	if err != nil {
		return nil, err
	}
	p.IdleLive, p.IdlePeak = memwatch.Live(), mem.Reset()
	idle := p.IdleLive
	v := &profileViewer{srv: srv, def: def, id: "profile-1"}
	v.walk(ctx, func(step feedback.ViewerStep, c stepCost, err error) {
		s := feedback.ProfileStep{Step: step, Status: feedback.StatusOK, Duration: c.took, Answer: c.answer, Built: c.built, Restored: c.restored, Kept: c.kept}
		switch {
		case errors.Is(err, errStepSkipped):
			s.Status = feedback.StatusSkipped
		case err != nil:
			s.Status, s.Error = feedback.StatusFailed, profileErrorKind(err)
		}
		s.Live, s.Peak = memwatch.Live()-idle, mem.Reset()
		p.Steps = append(p.Steps, s)
	})
	if files, err := srv.designFiles(ctx, def.GetUri()); err == nil {
		for _, f := range files {
			if f.GetBoard() {
				p.Inputs.BoardFiles++
				p.Inputs.BoardBytes += f.GetSize()
			} else {
				p.Inputs.DesignFiles++
				p.Inputs.DesignBytes += f.GetSize()
			}
		}
	}
	if viewers > 0 {
		p.Viewers = append(p.Viewers, viewersAtOnce(ctx, srv, def, feedback.Warm, viewers, idle, mem))
	}
	srv.stop()

	if viewers > 0 {
		// A cold run starts from a server that has read nothing, with what the first one held returned
		// to the OS, so its peak is its own.
		debug.FreeOSMemory()
		cold, err := startProfileServer(m, o.noWarmSeeds)
		if err != nil {
			return nil, err
		}
		idle := memwatch.Live()
		mem.Reset()
		p.Viewers = append(p.Viewers, viewersAtOnce(ctx, cold, def, feedback.Cold, viewers, idle, mem))
		cold.stop()
	}

	if viewers > 0 {
		restored, err := restoredRun(ctx, m, def, o.noWarmSeeds, mem)
		if err != nil {
			return nil, err
		}
		p.Viewers = append(p.Viewers, restored)
	}

	p.MaxRSS = maxRSS()
	// The shape is counted last, through the CLI's own loader, so reading it costs no step above.
	loader := newLoader()
	if d, err := loader.ReadDesign(localOf(src.NetlistURI)); err == nil {
		for _, n := range d.GetNets() {
			p.Pins += len(n.GetConnections())
		}
	}
	if src.BoardURI != "" {
		if b, err := loader.BoardGeometry(localOf(src.BoardURI)); err == nil && b != nil {
			p.Board = boardShape(b)
		}
	}
	return p, nil
}

// restoredRun measures one viewer on a fresh server whose --answers-store another server filled, as
// a replica opens a design another replica prepared (agni issue 1827). A first server over a
// throwaway store opens the design to fill it, unmeasured.
func restoredRun(ctx context.Context, m mounts.Mount, def *webapi.Snapshot, noWarmSeeds bool, mem *memwatch.Watch) (feedback.ViewerRun, error) {
	dir, err := os.MkdirTemp("", "agni-profile-answers-")
	if err != nil {
		return feedback.ViewerRun{}, err
	}
	defer os.RemoveAll(dir)
	answers, err := storeurl.OpenAnswers(ctx, "file:///"+filepath.ToSlash(dir))
	if err != nil {
		return feedback.ViewerRun{}, err
	}
	// The store lives as long as this run, so any version names its entries.
	version := answersVersion()
	if version == "" {
		version = "profile"
	}
	o := viewerOpts{noWarmSeeds: noWarmSeeds, answers: answers, answersVersion: version}
	filler, err := startServing(m, o)
	if err != nil {
		return feedback.ViewerRun{}, err
	}
	(&profileViewer{srv: filler, def: def, id: "profile-fill"}).walk(ctx, func(feedback.ViewerStep, stepCost, error) {})
	filler.stop()
	debug.FreeOSMemory()
	srv, err := startServing(m, o)
	if err != nil {
		return feedback.ViewerRun{}, err
	}
	defer srv.stop()
	idle := memwatch.Live()
	mem.Reset()
	return viewersAtOnce(ctx, srv, def, feedback.Restored, 1, idle, mem), nil
}

// viewersAtOnce has n viewers open the design at the same moment, each under its own snapshot, and
// measures the run.
func viewersAtOnce(ctx context.Context, srv *profileServer, def *webapi.Snapshot, warmth feedback.Warmth, n int, idle int64, mem *memwatch.Watch) feedback.ViewerRun {
	run := feedback.ViewerRun{Warmth: warmth, Viewers: n}
	start := time.Now()
	var wg sync.WaitGroup
	var mu sync.Mutex
	for i := range n {
		wg.Add(1)
		go func() {
			defer wg.Done()
			v := &profileViewer{srv: srv, def: def, id: fmt.Sprintf("profile-%s-%d", warmth, i+1)}
			failed := false
			var built, restored int
			v.walk(ctx, func(_ feedback.ViewerStep, c stepCost, err error) {
				failed = failed || (err != nil && !errors.Is(err, errStepSkipped))
				built, restored = built+c.built, restored+c.restored
			})
			mu.Lock()
			if failed {
				run.Failed++
			}
			run.Built, run.Restored = run.Built+built, run.Restored+restored
			mu.Unlock()
		}()
	}
	wg.Wait()
	run.Duration = time.Since(start)
	run.Live, run.Peak = memwatch.Live()-idle, mem.Reset()
	return run
}

// profileServer is runViewer on a loopback listener in this process.
type profileServer struct {
	url  string
	stop func()
	// noWarmSeeds marks a server that builds a seed only when a page asks, so a server-engine viewer
	// never causes one.
	noWarmSeeds bool
}

// startProfileServer starts the server `agni serve` runs, serving m alone, with serve's own cache
// defaults, and returns once it answers.
func startProfileServer(m mounts.Mount, noWarmSeeds bool) (*profileServer, error) {
	return startServing(m, viewerOpts{noWarmSeeds: noWarmSeeds})
}

// startServing is startProfileServer with more of serve's options, such as --diagnostics in a test.
// It serves the API alone, m alone, with serve's cache defaults.
func startServing(m mounts.Mount, o viewerOpts) (*profileServer, error) {
	noWarmSeeds := o.noWarmSeeds
	o.apiOnly, o.extraMounts, o.designCache, o.designBytes = true, []mounts.Mount{m}, defaultDesignCache, designCacheBytes(-1)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	cmd := rootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	done := make(chan error, 1)
	go func() {
		o.listener = ln
		done <- runViewer(cmd, o)
	}()
	s := &profileServer{url: "http://" + ln.Addr().String(), noWarmSeeds: noWarmSeeds}
	var once sync.Once
	s.stop = func() { once.Do(func() { ln.Close(); <-done }) }
	client := http.Client{Timeout: time.Second}
	for range 400 {
		select {
		case err := <-done:
			return nil, fmt.Errorf("the profile's server stopped before answering: %w", err)
		default:
		}
		if resp, err := client.Get(s.url + "/healthz"); err == nil {
			resp.Body.Close()
			return s, nil
		}
		time.Sleep(25 * time.Millisecond)
	}
	s.stop()
	return nil, errors.New("the profile's server never answered")
}

// stepCost is what one step's requests cost, as the client sees them.
type stepCost struct {
	took                  time.Duration
	answer                int64
	built, restored, kept int
}

// call sends req to the Connect procedure as binary protobuf, as the viewer does, and asks for its
// timing. It decodes the answer into out, or only counts its bytes when out is nil, so a large answer
// costs this process nothing to measure.
func (s *profileServer) call(ctx context.Context, procedure string, req, out proto.Message, c *stepCost) error {
	body, err := proto.Marshal(req)
	if err != nil {
		return err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodPost, s.url+"/agni.v1.webapi."+procedure, bytes.NewReader(body))
	if err != nil {
		return err
	}
	r.Header.Set("Content-Type", "application/proto")
	r.Header.Set(server.TimingHeader, "1")
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		var e struct{ Code string }
		_ = json.NewDecoder(resp.Body).Decode(&e)
		return &profileError{code: e.Code}
	}
	var n int64
	if out == nil {
		n, err = io.Copy(io.Discard, resp.Body)
	} else {
		var raw []byte
		raw, err = io.ReadAll(resp.Body)
		n = int64(len(raw))
		if err == nil {
			err = proto.Unmarshal(raw, out)
		}
	}
	if err != nil {
		return err
	}
	c.answer += n
	var t webapi.RequestTiming
	if protojson.Unmarshal([]byte(resp.Header.Get(server.TimingHeader)), &t) == nil {
		for _, l := range t.GetLookups() {
			switch l.GetSource() {
			case "built", "uncached":
				c.built++
			case "store":
				c.restored++
			case "memory":
				c.kept++
			}
		}
	}
	return nil
}

// seed fetches the design's browser-engine seed, waiting for its build. A build that cannot name its
// version answers 204 and builds none, which is a skipped step.
func (s *profileServer) seed(ctx context.Context, uri string, c *stepCost) error {
	u, err := mounts.ParseURI(uri)
	if err != nil {
		return err
	}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+"/seed/"+u.Mount+"/"+u.Path, nil)
	if err != nil {
		return err
	}
	resp, err := http.DefaultClient.Do(r)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNoContent:
		return errStepSkipped
	case http.StatusOK:
		n, err := io.Copy(io.Discard, resp.Body)
		c.answer += n
		return err
	case http.StatusNotFound:
		return &profileError{code: "not_found"}
	}
	return &profileError{code: "internal"}
}

// designFiles lists the files the design's analysis reads, with their sizes.
func (s *profileServer) designFiles(ctx context.Context, uri string) ([]*webapi.DesignFile, error) {
	var resp webapi.ListDesignFilesResponse
	err := s.call(ctx, "WorkspaceService/ListDesignFiles", &webapi.ListDesignFilesRequest{Uri: uri}, &resp, &stepCost{})
	return resp.GetFiles(), err
}

// profileViewer is one viewer opening the design under its own snapshot.
type profileViewer struct {
	srv *profileServer
	def *webapi.Snapshot
	id  string
}

// errStepSkipped marks a step the design gave nothing to do, such as the board's on a design with
// none.
var errStepSkipped = errors.New("skipped")

// walk opens the design as the viewer does on the server engine, and reports each step as it ends.
// A step that fails is reported and the walk goes on where it can.
func (v *profileViewer) walk(ctx context.Context, report func(feedback.ViewerStep, stepCost, error)) {
	step := func(s feedback.ViewerStep, run func(c *stepCost) error) {
		var c stepCost
		start := time.Now()
		err := run(&c)
		c.took = time.Since(start)
		report(s, c, err)
	}
	var snap string
	var summary webapi.GetSummaryResponse
	step(feedback.ViewOpen, func(c *stepCost) error {
		var s webapi.Snapshot
		if err := v.srv.call(ctx, "SnapshotService/Ingest", &webapi.IngestRequest{Snapshot: v.def, SnapshotId: v.id}, &s, c); err != nil {
			return err
		}
		snap = s.GetName()
		return v.srv.call(ctx, "DesignViewService/GetSummary", &webapi.GetSummaryRequest{Snapshot: snap}, &summary, c)
	})
	// A server warms the design's seed once a request names it, apart from the request. Asking for
	// the seed waits for that build, so its cost is measured here rather than inside a later step.
	step(feedback.ViewSeed, func(c *stepCost) error {
		if snap == "" || v.srv.noWarmSeeds {
			return errStepSkipped
		}
		return v.srv.seed(ctx, v.def.GetUri(), c)
	})
	hasBoard := false
	step(feedback.ViewSheets, func(c *stepCost) error {
		if snap == "" {
			return errStepSkipped
		}
		for _, sh := range summary.GetSheets() {
			if sh.GetId() == "board" {
				hasBoard = true
				continue
			}
			if err := v.srv.call(ctx, "DesignViewService/GetSheet", &webapi.GetSheetRequest{Snapshot: snap, Sheet: sh.GetId()}, nil, c); err != nil {
				return err
			}
		}
		return nil
	})
	step(feedback.ViewBoard, func(c *stepCost) error {
		if !hasBoard {
			return errStepSkipped
		}
		return v.srv.call(ctx, "SnapshotService/Ingest", &webapi.IngestRequest{Snapshot: v.def, SnapshotId: v.id, ReadBoard: true}, nil, c)
	})
	step(feedback.ViewLayers, func(c *stepCost) error {
		if !hasBoard {
			return errStepSkipped
		}
		var cat webapi.GetBoardCatalogResponse
		if err := v.srv.call(ctx, "DesignViewService/GetBoardCatalog", &webapi.GetBoardCatalogRequest{Snapshot: snap}, &cat, c); err != nil {
			return err
		}
		layers := make([]string, 0, len(cat.GetBoardLayers()))
		for _, l := range cat.GetBoardLayers() {
			layers = append(layers, l.GetName())
		}
		return v.srv.call(ctx, "DesignViewService/GetBoardLayers", &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: layers}, nil, c)
	})
	step(feedback.ViewCheck, func(c *stepCost) error {
		if snap == "" {
			return errStepSkipped
		}
		return v.srv.call(ctx, "CheckService/CheckDesign", &webapi.CheckDesignRequest{Snapshot: snap}, nil, c)
	})
}

// profileError is a request the server refused, by its Connect code alone, since the message names
// files and entities.
type profileError struct{ code string }

func (e *profileError) Error() string { return "the server answered " + e.code }

// profileErrorKind reduces a step's error to the report's vocabulary.
func profileErrorKind(err error) feedback.ErrorKind {
	var pe *profileError
	if !errors.As(err, &pe) {
		return feedback.ClassifyError(err)
	}
	switch pe.code {
	case "not_found":
		return feedback.ErrorNotFound
	case "invalid_argument", "failed_precondition":
		return feedback.ErrorInvalidArgument
	case "unavailable", "resource_exhausted":
		return feedback.ErrorUnavailable
	case "deadline_exceeded", "canceled":
		return feedback.ErrorTimeout
	}
	return feedback.ErrorInternal
}
