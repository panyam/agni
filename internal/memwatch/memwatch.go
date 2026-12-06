// Package memwatch reads a Go process's memory the way a pod's limit sees it, for `agni trial
// --profile` and `agni serve --diagnostics` (agni issue 2123).
package memwatch

import (
	"runtime"
	"runtime/metrics"
	"sync"
	"time"
)

// Live collects garbage and returns the heap left, what the process keeps between requests.
func Live() int64 {
	runtime.GC()
	s := []metrics.Sample{{Name: "/gc/heap/live:bytes"}}
	metrics.Read(s)
	return int64(s[0].Value.Uint64()) // #nosec G115 -- a byte count of this process's heap, far below 2^63
}

// HeldFromOS is the memory the runtime has mapped, less what it has returned to the OS.
func HeldFromOS() int64 {
	s := []metrics.Sample{{Name: "/memory/classes/total:bytes"}, {Name: "/memory/classes/heap/released:bytes"}}
	metrics.Read(s)
	return int64(s[0].Value.Uint64()) - int64(s[1].Value.Uint64()) // #nosec G115 -- byte counts of this process's memory, far below 2^63
}

// Watch samples HeldFromOS every 10 ms and keeps the most it saw since the last Reset. That is the
// process's resident size as the runtime knows it, which a pod's memory limit is measured against.
type Watch struct {
	mu   sync.Mutex
	peak int64
	done chan struct{}
	wg   sync.WaitGroup
}

// Start starts sampling. Stop ends it.
func Start() *Watch {
	w := &Watch{done: make(chan struct{})}
	w.peak = HeldFromOS()
	w.wg.Add(1)
	go func() {
		defer w.wg.Done()
		t := time.NewTicker(10 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-w.done:
				return
			case <-t.C:
				w.sample()
			}
		}
	}()
	return w
}

func (w *Watch) sample() {
	n := HeldFromOS()
	w.mu.Lock()
	w.peak = max(w.peak, n)
	w.mu.Unlock()
}

// Reset returns the most memory held since the last Reset, and starts again from what is held now.
func (w *Watch) Reset() int64 {
	w.sample()
	w.mu.Lock()
	defer w.mu.Unlock()
	p := w.peak
	w.peak = HeldFromOS()
	return p
}

// Stop ends the sampling and waits for it.
func (w *Watch) Stop() {
	close(w.done)
	w.wg.Wait()
}
