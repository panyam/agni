package main

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"slices"
	"testing"
	"time"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
	storepb "github.com/panyam/agni/gen/go/agni/v1/store"
	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
	"github.com/panyam/agni/internal/storeurl"
	"github.com/panyam/agni/service"
)

// workServer is a server with --store, --answers-store and parts over root, reading corpus, as a
// team's install runs. backfilled, when set, hears the start's backfill.
func workServer(t *testing.T, root string, corpus *corpusStub, backfilled func([]string)) *answersServer {
	t.Helper()
	answersDir := filepath.Join(root, "answers")
	return serveAnswers(t, viewerOpts{
		store: testStore(t, filepath.Join(root, "store")), uploadsDir: filepath.Join(root, "uploads"), uploadMaxBytes: 1 << 26,
		answers: openAnswers(t, answersDir), answersVersion: "test-1",
		parts: true, partsURL: "file:///" + filepath.ToSlash(answersDir), datasheets: []string{corpus.URL},
		backfilled: backfilled,
	})
}

// workRecords is the work list records in root's --store, opened as another process would.
func workRecords(t *testing.T, root string) *service.DatasheetWorkStore {
	t.Helper()
	recs, err := storeRecords(testStore(t, filepath.Join(root, "store")), service.DatasheetWorkKind)
	if err != nil {
		t.Fatal(err)
	}
	return service.DatasheetWorkIn(storeurl.ServiceRecords{Store: recs})
}

// recordedWork waits for design's work list record, which its preparation writes.
func recordedWork(t *testing.T, root, design string) *storepb.DatasheetWork {
	t.Helper()
	store := workRecords(t, root)
	deadline := time.Now().Add(60 * time.Second)
	for {
		w, err := store.Get(context.Background(), design)
		if err == nil {
			return w
		}
		if !errors.Is(err, service.ErrNotFound) {
			t.Fatal(err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s has no datasheet work record within 60s", design)
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// blockedOf maps each part in w to the rules its facts block.
func blockedOf(w *storepb.DatasheetWork) map[string][]string {
	out := map[string][]string{}
	for _, it := range w.GetItems() {
		mpn := it.GetDependency().GetMpn()
		for _, b := range it.GetBlocked() {
			if !slices.Contains(out[mpn], b) {
				out[mpn] = append(out[mpn], b)
			}
		}
	}
	return out
}

// Say a team pushes the gateway board to a server whose corpus has no specs. Preparing it runs the
// rules that read datasheet facts, and the server keeps what they asked for in --store: the MCU's
// supply rating, among others, which supply-exceeds-abs-max needs (agni issue 2578).
func TestAPreparedDesignRecordsItsDatasheetWork(t *testing.T) {
	root := t.TempDir()
	srv := workServer(t, root, newCorpusStub(t), nil)
	pushGateway(t, srv.url, "gw")

	w := recordedWork(t, root, "designs/gw")
	blocked := blockedOf(w)
	if len(blocked) < 3 {
		t.Fatalf("the gateway's work list names %d parts (%v); want its ICs, which the empty corpus has no spec for", len(blocked), blocked)
	}
	if !slices.Contains(blocked["ACME-MCU-G1"], "supply-exceeds-abs-max") {
		t.Errorf("ACME-MCU-G1 blocks %v; want supply-exceeds-abs-max, which needs its supply rating", blocked["ACME-MCU-G1"])
	}
	for _, it := range w.GetItems() {
		if !it.GetDependency().GetSpecAbsent() {
			t.Errorf("%s reads as having a spec, from a corpus with none", it.GetDependency().GetMpn())
		}
	}
	if w.GetSeries() == "" || w.GetRevision() != 1 || w.GetTitle() == "" {
		t.Errorf("the record names series %q, revision %d, title %q; want the design's", w.GetSeries(), w.GetRevision(), w.GetTitle())
	}
}

// A design prepared before work lists existed has no record. A server started over its store queues
// it, prepares it, and records its work list, and a restart after queues nothing (agni issue 2578).
func TestAServerListsTheDatasheetWorkOfAStoredDesignWithNone(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	corpus := newCorpusStub(t)
	srv := workServer(t, root, corpus, nil)
	pushGateway(t, srv.url, "gw")
	recordedWork(t, root, "designs/gw")
	srv.stop()

	recs, err := storeRecords(testStore(t, filepath.Join(root, "store")), service.DatasheetWorkKind)
	if err != nil {
		t.Fatal(err)
	}
	if err := recs.Delete(ctx, "gw"); err != nil {
		t.Fatal(err)
	}
	if _, err := workRecords(t, root).Get(ctx, "designs/gw"); !errors.Is(err, service.ErrNotFound) {
		t.Fatalf("after deleting the record, Get = %v; want not found, so the test starts from none", err)
	}

	start := func() (*answersServer, []string) {
		t.Helper()
		heard := make(chan []string, 1)
		srv := workServer(t, root, corpus, func(queued []string) { heard <- queued })
		select {
		case queued := <-heard:
			return srv, queued
		case <-time.After(60 * time.Second):
			t.Fatal("the start's backfill did not finish within 60s")
			return nil, nil
		}
	}
	again, queued := start()
	if !slices.Equal(queued, []string{"designs/gw"}) {
		t.Fatalf("the start queued %v; want the design with no work list", queued)
	}
	if w := recordedWork(t, root, "designs/gw"); len(w.GetItems()) == 0 {
		t.Error("the backfill recorded an empty work list; want the gateway's parts")
	}
	again.stop()
	if _, queued := start(); queued == nil || len(queued) != 0 {
		t.Errorf("a restart over a design with its work list queued %v; want nothing", queued)
	}
}

// workList answers ListDatasheetWork over Connect, as the workbench page asks it, mapping each part
// to the designs that place it.
func workList(t *testing.T, url string, all bool) map[string][]string {
	t.Helper()
	resp, err := webapiconnect.NewDesignServiceClient(http.DefaultClient, url).ListDatasheetWork(context.Background(), &webapi.ListDatasheetWorkRequest{AllRevisions: all, PageSize: 200})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for _, it := range resp.GetItems() {
		for _, d := range it.GetDesigns() {
			out[it.GetMpn()] = append(out[it.GetMpn()], d.GetName())
		}
	}
	return out
}

// Say a team pushes the gateway, then a second revision of it into the same series. The work list
// counts the second revision alone unless asked for all of them. A spec published to the corpus
// takes its part off the list at a later read, with no write to any design (agni issue 2578).
func TestTheDatasheetWorkListFollowsTheLatestRevisionAndTheCorpus(t *testing.T) {
	root := t.TempDir()
	corpus := newCorpusStub(t)
	srv := workServer(t, root, corpus, nil)
	pushGateway(t, srv.url, "gw")
	gw, err := webapiconnect.NewDesignServiceClient(http.DefaultClient, srv.url).GetDesign(context.Background(), &webapi.GetDesignRequest{Name: "designs/gw"})
	if err != nil {
		t.Fatal(err)
	}
	// The second revision's board has no stackup, so its files differ from the first's and the push
	// appends a revision rather than finding the series' latest unchanged.
	if out, err := runDesigns(t, srv.url, "push", filepath.Join(tutorialProject(t), "boards", "gw"), "--id", "gw2", "--series", gw.GetSeries(), "--no-project", "--yes"); err != nil {
		t.Fatalf("push: %v\n%s", err, out)
	}
	recordedWork(t, root, "designs/gw")
	recordedWork(t, root, "designs/gw2")

	latest := workList(t, srv.url, false)
	if len(latest) < 3 {
		t.Fatalf("the work list names %d parts (%v); want the gateway's ICs", len(latest), latest)
	}
	for mpn, ds := range latest {
		if !slices.Equal(ds, []string{"designs/gw2"}) {
			t.Errorf("%s is placed by %v; want only the latest revision, designs/gw2", mpn, ds)
		}
	}
	every := workList(t, srv.url, true)
	if ds := every["ACME-MCU-G1"]; !slices.Equal(ds, []string{"designs/gw", "designs/gw2"}) {
		t.Errorf("with all_revisions ACME-MCU-G1 is placed by %v; want both revisions", ds)
	}

	corpus.publish(&parampb.PartSpec{Mpn: "ACME-MCU-G1", Manufacturer: "Agni Tutorial Works"})
	deadline := time.Now().Add(6 * paramsMaxAge)
	for {
		after := workList(t, srv.url, false)
		if _, ok := after["ACME-MCU-G1"]; !ok {
			if len(after) != len(latest)-1 {
				t.Errorf("after the publish the list names %d parts (%v); want the %d before less ACME-MCU-G1", len(after), after, len(latest))
			}
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("ACME-MCU-G1 is still on the work list %v after its spec was published", 6*paramsMaxAge)
		}
		time.Sleep(200 * time.Millisecond)
	}
}
