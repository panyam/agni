package main

import (
	"context"
	"time"

	"github.com/panyam/agni/internal/records"
	"github.com/panyam/agni/service"
)

// packWrites hears each write to a store whose records change what a design reads under: a project,
// a series, a library or a rule set (agni issue 2476). Writes that come close together are heard as
// one.
type packWrites struct{ c chan struct{} }

func newPackWrites() *packWrites { return &packWrites{c: make(chan struct{}, 1)} }

func (w *packWrites) heard() {
	if w == nil {
		return
	}
	select {
	case w.c <- struct{}{}:
	default:
	}
}

// hearing wraps r so each write that succeeds is heard by w.
func (w *packWrites) hearing(r records.Store) records.Store {
	if w == nil {
		return r
	}
	return heardRecords{Store: r, w: w}
}

type heardRecords struct {
	records.Store
	w *packWrites
}

func (h heardRecords) wrote(err error) error {
	if err == nil {
		h.w.heard()
	}
	return err
}

func (h heardRecords) Put(ctx context.Context, key string, body []byte) error {
	return h.wrote(h.Store.Put(ctx, key, body))
}

func (h heardRecords) Create(ctx context.Context, key string, body []byte) error {
	return h.wrote(h.Store.Create(ctx, key, body))
}

func (h heardRecords) Delete(ctx context.Context, key string) error {
	return h.wrote(h.Store.Delete(ctx, key))
}

func (h heardRecords) DeleteDir(ctx context.Context, dir string) error {
	return h.wrote(h.Store.DeleteDir(ctx, dir))
}

func (h heardRecords) Replace(ctx context.Context, key string, body []byte, ver records.Version) error {
	return h.wrote(h.Store.Replace(ctx, key, body, ver))
}

// recheckQuiet is how long recheckParts waits after a write for the next one, so a push that writes
// a library, a rule set and a project rechecks the designs once.
const recheckQuiet = 500 * time.Millisecond

// recheckParts runs on a role that prepares designs. After each write w hears, and a quiet spell, it
// queues every stored design whose parts were made under other packs than it reads under now. It
// logs one line per design it queued, and one for an error, which leaves the server serving.
func recheckParts(ctx context.Context, prep *service.Preparer, names func(context.Context) ([]string, error), w *packWrites, log *serveLog) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-w.c:
		}
		for quiet := false; !quiet; {
			select {
			case <-ctx.Done():
				return
			case <-w.c:
			case <-time.After(recheckQuiet):
				quiet = true
			}
		}
		all, err := names(ctx)
		if err == nil {
			var queued []string
			queued, err = prep.Recheck(ctx, all)
			for _, name := range queued {
				log.Printf("preparing %s again, as a pack it reads under changed", name)
			}
		}
		if err != nil && ctx.Err() == nil {
			log.Printf("note: rechecking stored designs after a pack changed: %v", err)
		}
	}
}

// watchCorpus asks a --params-url corpus its generation every interval, on a role that prepares
// designs, and tells w when it moved, so a publish makes the parts that follow the corpus again, such
// as a board's class layer, without waiting for a request (agni issue 2501). An unreachable corpus
// is logged once until it answers again, and the server keeps serving.
func watchCorpus(ctx context.Context, corpus interface {
	Refresh(context.Context) (bool, error)
}, interval time.Duration, w *packWrites, log *serveLog) {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	down := false
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
		moved, err := corpus.Refresh(ctx)
		switch {
		case err != nil && !down && ctx.Err() == nil:
			log.Printf("note: asking the datasheet corpus its generation: %v", err)
			down = true
		case err == nil:
			down = false
			if moved {
				w.heard()
			}
		}
	}
}
