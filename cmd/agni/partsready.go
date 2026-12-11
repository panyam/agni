package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
	"github.com/panyam/agni/service"
)

// readyEveryDefault is how often a serve role checks its stored designs' parts for /readyz.
const readyEveryDefault = 5 * time.Second

// partsReady keeps a serve role's /readyz at 503 until every stored design is prepared for this
// build, so a rolling upgrade keeps the old pods serving while the new ingest prepares (agni issue
// 2373). A design with no files has nothing to prepare, and one whose preparation failed has nothing
// more coming. After wait it passes anyway, with a note naming how many designs were left, so one
// broken design can't hold a rollout.
type partsReady struct {
	mu          sync.Mutex
	ready       bool
	left, total int
	version     string
}

// watchParts starts the check on ctx through spawn, and answers the state /readyz reads. A wait of
// zero or less is ready at once.
func watchParts(ctx context.Context, spawn func(func()), manifests service.ManifestStore,
	names func(context.Context) ([]string, error),
	stored func(context.Context, string) (*webapi.Design, []*webapi.Artifact, error),
	wait, every time.Duration, version string, log io.Writer) *partsReady {
	r := &partsReady{version: version, left: -1}
	if wait <= 0 {
		r.ready = true
		return r
	}
	if every <= 0 {
		every = readyEveryDefault
	}
	deadline := time.Now().Add(wait)
	spawn(func() {
		for {
			left, total, err := unprepared(ctx, manifests, names, stored)
			r.mu.Lock()
			if err == nil {
				r.left, r.total = left, total
			}
			if err == nil && left == 0 {
				r.ready = true
			} else if time.Now().After(deadline) {
				r.ready = true
				fmt.Fprintf(log, "note: /readyz passes after --ready-wait %s with %d of %d designs not prepared by %s\n", wait, r.left, r.total, version)
			}
			done := r.ready
			r.mu.Unlock()
			if done {
				return
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(every):
			}
		}
	})
	return r
}

// unprepared counts the stored designs with files whose parts this build hasn't settled.
func unprepared(ctx context.Context, manifests service.ManifestStore, names func(context.Context) ([]string, error),
	stored func(context.Context, string) (*webapi.Design, []*webapi.Artifact, error)) (left, total int, err error) {
	all, err := names(ctx)
	if err != nil {
		return 0, 0, err
	}
	for _, name := range all {
		total++
		rec, _, err := stored(ctx, name)
		if err != nil {
			return 0, 0, err
		}
		if rec.GetEntryUri() == "" {
			continue
		}
		m, _, err := manifests.Get(ctx, name)
		if err != nil {
			return 0, 0, err
		}
		if !service.PartsSettled(m) {
			left++
		}
	}
	return left, total, nil
}

// handler answers 503 with how many designs are left until the parts are ready, and next after.
func (r *partsReady) handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		r.mu.Lock()
		ready, left, total := r.ready, r.left, r.total
		r.mu.Unlock()
		if ready {
			next.ServeHTTP(w, req)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusServiceUnavailable)
		if left < 0 {
			io.WriteString(w, "waiting for parts: checking the stored designs\n")
			return
		}
		fmt.Fprintf(w, "waiting for parts: %d of %d designs not prepared by %s\n", left, total, r.version)
	})
}
