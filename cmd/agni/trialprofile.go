package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/panyam/goapplib/compress"
	"github.com/panyam/goapplib/immutable"
	"github.com/panyam/goapplib/storage/blobs"
	"github.com/panyam/goapplib/storage/mounts"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/panyam/agni/feedback"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/internal/memwatch"
	"github.com/panyam/agni/internal/server"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/mountset"
	"github.com/panyam/agni/service"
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
	// boardParts runs every server as `agni serve --parts` does (agni issues 2237 and 2240).
	boardParts bool
	// roles adds a run of the design through an ingest process and a serve process apart (agni
	// issue 2265).
	roles bool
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
	p := &feedback.Profile{SeedsOff: o.noWarmSeeds, BoardPartsOn: o.boardParts}
	// The board is read once before any server runs, through the CLI's own loader, so the heap it
	// adds is the board's alone.
	if src.BoardURI != "" {
		if b, err := newLoader().BoardGeometry(localOf(src.BoardURI)); err == nil && b != nil {
			p.Board = boardShape(b)
			p.BoardSize = &feedback.BoardSize{Proto: int64(proto.Size(b))}
			// The heap is what letting the board go frees, measured across two collections with
			// nothing between them, so little else can move.
			held := memwatch.Live()
			runtime.KeepAlive(b)
			b = nil
			p.BoardSize.Heap = max(held-memwatch.Live(), 0)
		}
		mem.Reset()
	}

	srv, err := startServing(m, viewerOpts{noWarmSeeds: o.noWarmSeeds, parts: o.boardParts})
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
		s.Live, s.Peak = srv.live(idle), mem.Reset()
		p.Steps = append(p.Steps, s)
		if step == feedback.ViewLayers {
			p.HeldDrawn = heldByKind(srv.cache(), srv.answers.Load(), srv.partStore())
		}
	})
	p.Held = heldByKind(srv.cache(), srv.answers.Load(), srv.partStore())
	if inv, err := srv.inventory(ctx, def); err == nil {
		p.Layers, p.Sheets, p.Measure = inv.layers, inv.sheets, inv.measure
	}
	if files, err := srv.designFiles(ctx, def.GetUri()); err == nil {
		p.Inputs = countInputs(files, src.BoardURI)
	}
	// What the profile asked for itself above is not a viewer's, so the next run's peak starts here.
	mem.Reset()
	if viewers > 0 {
		p.Viewers = append(p.Viewers, viewersAtOnce(ctx, srv, def, feedback.Warm, viewers, idle, mem))
	}
	srv.stop()

	if viewers > 0 {
		// A cold run starts from a server that has read nothing, with what the first one held returned
		// to the OS, so its peak is its own.
		debug.FreeOSMemory()
		cold, err := startServing(m, viewerOpts{noWarmSeeds: o.noWarmSeeds, parts: o.boardParts})
		if err != nil {
			return nil, err
		}
		idle := memwatch.Live()
		mem.Reset()
		p.Viewers = append(p.Viewers, viewersAtOnce(ctx, cold, def, feedback.Cold, viewers, idle, mem))
		cold.stop()
	}

	if viewers > 0 {
		restored, err := restoredRun(ctx, m, def, viewerOpts{noWarmSeeds: o.noWarmSeeds, parts: o.boardParts}, mem)
		if err != nil {
			return nil, err
		}
		p.Viewers = append(p.Viewers, restored)
	}

	if o.roles {
		if p.Roles, err = rolesRun(ctx, filepath.Dir(localOf(src.NetlistURI))); err != nil {
			return nil, fmt.Errorf("--roles: %w", err)
		}
	}

	p.MaxRSS = maxRSS()
	// The shape is counted last, through the CLI's own loader, so reading it costs no step above.
	loader := newLoader()
	if d, err := loader.ReadDesign(localOf(src.NetlistURI)); err == nil {
		for _, n := range d.GetNets() {
			p.Pins += len(n.GetConnections())
		}
	}
	if p.BoardSize != nil {
		p.BoardSize.File = p.Inputs.BoardBytes
	}
	return p, nil
}

// countInputs sorts a design's files into the board and the rest. A file that holds both, as an
// IPC-2581 file does, is flagged as no board file, since the design reads it. It counts as the board
// too when it is the file the board is read from (agni issue 2198).
func countInputs(files []*webapi.DesignFile, boardURI string) feedback.Inputs {
	var in feedback.Inputs
	flagged := false
	for _, f := range files {
		if f.GetBoard() {
			flagged = true
			in.BoardFiles++
			in.BoardBytes += f.GetSize()
		} else {
			in.DesignFiles++
			in.DesignBytes += f.GetSize()
		}
	}
	if flagged || boardURI == "" {
		return in
	}
	u, err := mounts.ParseURI(boardURI)
	if err != nil {
		return in
	}
	for _, f := range files {
		if f.GetPath() == u.Path {
			in.BoardFiles++
			in.BoardBytes += f.GetSize()
		}
	}
	return in
}

// heldByKind is what c holds, for the report, and then the compressed answers, once the cache has
// finished writing any brotli copy it started.
func heldByKind(c *service.DesignCache, answers *immutable.Cache, parts service.PartStore) []feedback.HeldKind {
	var out []feedback.HeldKind
	for _, h := range c.HeldByKind() {
		out = append(out, feedback.HeldKind{Kind: feedback.CacheKindOf(h.Kind), Entries: h.Entries, Bytes: h.Bytes})
	}
	if answers != nil {
		answers.Wait()
		bytes, n := answers.Held()
		out = append(out, feedback.HeldKind{Kind: feedback.CompressedAnswers, Entries: n, Bytes: bytes})
	}
	// Only a store in memory holds anything. A folder's parts are on disk.
	if m, ok := parts.(*blobs.Memory); ok && m.Held() > 0 {
		out = append(out, feedback.HeldKind{Kind: feedback.BoardParts, Entries: m.Count(), Bytes: m.Held()})
	}
	return out
}

// designInventory is the board's packed layers and the schematic's drawn sheets, by place rather
// than by name.
type designInventory struct {
	layers  []feedback.LayerSize
	sheets  []feedback.SheetSize
	measure *feedback.MeasureLoad
}

// inventory sizes the design's sheets and the board's layers, under a snapshot of its own. It runs
// after the measured steps, on a server that already keeps everything it asks for.
func (s *profileServer) inventory(ctx context.Context, def *webapi.Snapshot) (designInventory, error) {
	var inv designInventory
	var c stepCost
	var snap webapi.Snapshot
	if err := s.call(ctx, "SnapshotService/Ingest", &webapi.IngestRequest{Snapshot: def, SnapshotId: "profile-inventory"}, &snap, &c); err != nil {
		return inv, err
	}
	var summary webapi.GetSummaryResponse
	if err := s.call(ctx, "DesignViewService/GetSummary", &webapi.GetSummaryRequest{Snapshot: snap.GetName()}, &summary, &c); err != nil {
		return inv, err
	}
	hasBoard := false
	for i, sh := range summary.GetSheets() {
		if sh.GetId() == "board" {
			hasBoard = true
			continue
		}
		var sheet webapi.GetSheetResponse
		var sc stepCost
		if err := s.call(ctx, "DesignViewService/GetSheet", &webapi.GetSheetRequest{Snapshot: snap.GetName(), Sheet: sh.GetId()}, &sheet, &sc); err != nil {
			return inv, err
		}
		inv.sheets = append(inv.sheets, feedback.SheetSize{Sheet: i + 1, Bytes: sc.answer, Parts: sheetParts(sheet.GetPacked())})
	}
	if !hasBoard {
		return inv, nil
	}
	var cat webapi.GetBoardCatalogResponse
	if err := s.call(ctx, "DesignViewService/GetBoardCatalog", &webapi.GetBoardCatalogRequest{Snapshot: snap.GetName()}, &cat, &c); err != nil {
		return inv, err
	}
	inv.layers = layerSizes(cat.GetBoardLayers(), cat.GetLayerStats())
	// Measure reads the features of every layer the board's rows name, as the viewer asks for them
	// (agni issue 2181). Pours and Zones hide groups of the copper layers and name no layer of their own.
	var layers []string
	for _, r := range cat.GetBoardLayers() {
		if r.GetKind() != "pours" && r.GetKind() != "zones" {
			layers = append(layers, r.GetName())
		}
	}
	var features webapi.GetBoardFeaturesResponse
	if err := s.call(ctx, "DesignViewService/GetBoardFeatures", &webapi.GetBoardFeaturesRequest{GeometryKey: cat.GetGeometryKey(), Layers: layers}, &features, &c); err != nil {
		return inv, err
	}
	inv.measure = measureLoad(&features)
	return inv, nil
}

// sheetParts counts the parts a packed sheet draws, as the distinct ref-des its keys name.
func sheetParts(sh *geom.PackedSheet) int {
	const words = 7 // (primitive, ref_des, net, net_id, pin, bus_id, placement)
	rec := sh.GetKeyColumns().GetRecords()
	seen := map[uint32]bool{}
	for i := 0; i+4*words <= len(rec); i += 4 * words {
		if r := binary.LittleEndian.Uint32(rec[i+4:]); r != 0 {
			seen[r] = true
		}
	}
	return len(seen)
}

// layerSizes gives each board row with a chunk of its own its chunk's stats, under a label from its
// kind and place (feedback.BoardLayerLabels), since a row's own name is its designer's. What no row
// hides is the "other" chunk.
func layerSizes(rows []*geom.BoardLayerRow, stats map[string]*geom.PayloadStats) []feedback.LayerSize {
	var kinds, sides []string
	for _, r := range rows {
		kinds, sides = append(kinds, r.GetKind()), append(sides, r.GetSide())
	}
	labels := feedback.BoardLayerLabels(kinds, sides)
	var out []feedback.LayerSize
	add := func(label feedback.LayerLabel, st *geom.PayloadStats) {
		out = append(out, feedback.LayerSize{Layer: label, Bytes: st.GetBytes(), Vertices: st.GetVertices(), Primitives: st.GetPrimitives(), Labels: st.GetLabels()})
	}
	for i, r := range rows {
		if st, ok := stats[r.GetName()]; ok {
			add(labels[i], st)
		}
	}
	if st, ok := stats["(other)"]; ok {
		add("other", st)
	}
	return out
}

// restoredRun measures one viewer on a fresh server whose --answers-store another server filled, as
// a replica opens a design another replica prepared (agni issue 1827). A first server over a
// throwaway store opens the design to fill it, unmeasured.
func restoredRun(ctx context.Context, m mounts.Mount, def *webapi.Snapshot, base viewerOpts, mem *memwatch.Watch) (feedback.ViewerRun, error) {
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
	o := viewerOpts{noWarmSeeds: base.noWarmSeeds, parts: base.parts, answers: answers, answersVersion: version, partsURL: "file:///" + filepath.ToSlash(dir)}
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
	run.Live, run.Peak = srv.live(idle), mem.Reset()
	return run
}

// profileServer is runViewer on a loopback listener in this process.
type profileServer struct {
	url  string
	stop func()
	// held and answers are the server's design cache and its cache of compressed answers, which
	// runViewer hands over as it starts.
	held    atomic.Pointer[service.DesignCache]
	answers atomic.Pointer[immutable.Cache]
	// parts is the server's store of board parts (agni issue 2237).
	parts atomic.Pointer[service.PartStore]
	// stage is the server's compression stage (agni issue 2258).
	stage atomic.Pointer[compress.Stage]
	// noWarmSeeds marks a server that builds a seed only when a page asks, so a server-engine viewer
	// never causes one.
	noWarmSeeds bool
}

// partStore is the server's store of board parts, or nil before runViewer hands it over.
func (s *profileServer) partStore() service.PartStore {
	if p := s.parts.Load(); p != nil {
		return *p
	}
	return nil
}

// startServing starts the server `agni serve` runs with o, such as --parts or --diagnostics in
// a test, and returns once it answers. It serves the API alone, m alone, with serve's cache defaults.
func startServing(m mounts.Mount, o viewerOpts) (*profileServer, error) {
	noWarmSeeds := o.noWarmSeeds
	o.apiOnly, o.extraMounts, o.designCache, o.designBytes = true, []mounts.Mount{m}, defaultDesignCache, designCacheBytes(-1)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	s := &profileServer{url: "http://" + ln.Addr().String(), noWarmSeeds: noWarmSeeds}
	o.onCaches = func(c *service.DesignCache, a *immutable.Cache) { s.held.Store(c); s.answers.Store(a) }
	o.onParts = func(p service.PartStore) { s.parts.Store(&p) }
	o.onStage = func(st *compress.Stage) { s.stage.Store(st) }
	cmd := rootCmd()
	cmd.SetOut(io.Discard)
	cmd.SetErr(io.Discard)
	stop, shut := context.WithCancel(context.Background())
	o.listener, o.stop = ln, stop
	done := make(chan error, 1)
	go func() { done <- runViewer(cmd, o) }()
	var once sync.Once
	s.stop = func() { once.Do(func() { shut(); <-done }) }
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

// live is the server's live heap above idle, read once its compression stage holds no encoder (agni
// issue 2258). A worker keeps its encoder for the stage's idle spell after a copy, about 4 MiB on
// Glasgow, so a reading inside that spell holds an encoder the server's own --diagnostics line, read
// a second later, no longer does. The wait gives up after quietWait and reads anyway.
func (s *profileServer) live(idle int64) int64 {
	if st := s.stage.Load(); st != nil {
		for deadline := time.Now().Add(quietWait); st.Stats().Held > 0 && time.Now().Before(deadline); {
			time.Sleep(20 * time.Millisecond)
		}
	}
	return memwatch.Live() - idle
}

// quietWait bounds how long live waits for the stage to let its encoders go. The stage's idle spell
// is a second.
const quietWait = 3 * time.Second

// cache is the server's design cache, or nil before it started.
func (s *profileServer) cache() *service.DesignCache { return s.held.Load() }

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
	return s.send(r, out, c)
}

// getCall is call as a Connect GET, as the viewer sends the rpcs it marks free of side effects, such
// as GetBoardLayers. The server keeps those answers, and their brotli copies, in its cache of
// compressed answers, which a POST never reaches (agni issue 2207).
func (s *profileServer) getCall(ctx context.Context, procedure string, req, out proto.Message, c *stepCost) error {
	body, err := proto.Marshal(req)
	if err != nil {
		return err
	}
	q := url.Values{"connect": {"v1"}, "encoding": {"proto"}, "base64": {"1"}, "message": {base64.RawURLEncoding.EncodeToString(body)}}
	r, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+"/agni.v1.webapi."+procedure+"?"+q.Encode(), nil)
	if err != nil {
		return err
	}
	return s.send(r, out, c)
}

// send sends r, asking for its timing, and decodes the answer into out, or only counts its bytes
// when out is nil.
func (s *profileServer) send(r *http.Request, out proto.Message, c *stepCost) error {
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
	// noCheck ends the walk before its check, for a run that measures viewing apart (agni issue
	// 2265).
	noCheck bool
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
		return v.srv.getCall(ctx, "DesignViewService/GetBoardLayers", &webapi.GetBoardLayersRequest{GeometryKey: cat.GetGeometryKey(), Layers: layers}, nil, c)
	})
	if v.noCheck {
		return
	}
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
