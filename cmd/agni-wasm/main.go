//go:build js && wasm

// agni-wasm is the engine as WebAssembly, for a browser to run with no server (agni issue 178). It
// serves the same Connect API `agni serve` does, composed by internal/wasmengine, and runs in a Web
// Worker so a check that takes seconds never blocks the page.
//
// The host is goapplib's wasmhost (agni issue 863). It exports globalThis.agni.{http, mount, add,
// unmount} as Promises, keeps every mount under one root fs.FS, and rebuilds the engine after each
// mount change, so no service holds a project tree that has since been replaced. The page adds a
// design's files the first time a request names it (agni issue 853), so it uses `add`.
//
// The engine also keeps every parsed design, drawing and board in the origin's private file system
// (wasmhost.BrowserCache). Every worker of the page shares that store, and a reload keeps it. So a
// second lane, a lane's replacement or the next visit restores a design rather than reading it again
// (agni issue 911).
package main

import (
	"context"
	"runtime/debug"
	"strings"
	"syscall/js"

	"github.com/panyam/agni/internal/wasmengine"
	"github.com/panyam/goapplib/storage/mounts"
	"github.com/panyam/goapplib/wasmhost"
	"github.com/panyam/goapplib/wasmhost/httphost"
)

// The collector's automatic cycles are OFF (agni issue 1010). Instead the engine collects between
// requests, between the files a read opens, and after each layer it loads
// (wasmengine.Options.CollectBetweenRequests). Go's wasm port has one thread and no asynchronous
// preemption. So a concurrent cycle runs beside a request and slows it until the cycle ends. Two
// such cycles cost 5 s of a 7.8 s Jetson check. With them gone the check took 2.6 s, and a forced
// collection over the same heap takes 20 to 57 ms. In Chromium, Run checks on Jetson went from 2926
// to 1173 ms on one worker and from 4780 to 2397 ms over two lanes. Collecting between requests
// alone left a read's garbage in place until the layer ended. That raised the serve worker after a
// read from 355 to 623 MB, and the two-lane peak from 873 to 1154 MB (`make wasm-bench`).
// Collecting between its files too brought them to 335 and 858 MB. Changing GOGC instead only moves
// where a cycle runs. GOGC 200 and 400 took 6.2 and 8.7 s, and GOGC=off under a GOMEMLIMIT of 700
// MiB took 12.7 s.
//
// Before that the collector ran at Go's default GOGC of 100 on purpose (agni issue 988). Wasm
// memory never shrinks, so a lower GOGC looked like a way to hold a worker near its live heap. In
// Node it works. A Jetson check run peaks at 1020 MB at GOGC 50, against 1364 MB at 100. In
// Chromium it saved 130 MB on a first visit's jobs worker and nothing on a reloaded page's (1609
// and 1614 MB, a peak Node does not show), and it cost 14% on Run checks. GOGC 35 and 25 peaked
// higher than 100 in wasm (1619 and 1506 MB), and so did a GOMEMLIMIT of 700 to 900 MiB (1325 to
// 1738 MB). `make wasm-layers` with GOGC or GOMEMLIMIT set and `make wasm-bench` measure it again.
//
// One collection at the right moment does lower the peak. The engine collects after its DesignCache
// reads or restores each layer (service.DesignCache.AfterLoad, agni issue 1000). That took the same
// check from 1343 to 805 MB on a first visit. The rules then reuse the memory the board's parse
// freed rather than growing past it.
func main() {
	debug.SetGCPercent(-1)
	httphost.ServeRebuild(wasmengine.Namespace, wasmengine.BuildWith(wasmengine.Options{Store: wasmhost.BrowserCache(), CollectBetweenRequests: true, Specs: pageSpecs(), Relay: pageRelay()}))
}

// pageSpecs fetches a datasheet folder's snapshot from the host that served the page, the server or
// the static site (agni issue 2542). The worker script's own address names that host and its base.
// A 404 means the host has no snapshot of the folder, so the run leaves it out and says so.
func pageSpecs() wasmengine.SpecsFetcher {
	base := wasmengine.AppBase(js.Global().Get("location").Get("href").String())
	if base == "" {
		return nil
	}
	return func(ctx context.Context, u mounts.URI) ([]byte, error) {
		b, err := wasmhost.Fetch(ctx, base+wasmengine.SpecsPath(u))
		if err != nil && strings.Contains(err.Error(), "status 404") {
			return nil, wasmengine.ErrNoSpecs
		}
		return b, err
	}
}

// pageRelay fetches a datasheet service's snapshot through the host that served the page, which
// relays it for a project naming the service by URL (agni issue 2684). A 404 means the host relays
// nothing for it, as on a static site, so the run leaves the URL out and says so.
func pageRelay() wasmengine.RelayFetcher {
	base := wasmengine.AppBase(js.Global().Get("location").Get("href").String())
	if base == "" {
		return nil
	}
	return func(ctx context.Context, project, serviceURL string) ([]byte, error) {
		b, err := wasmhost.Fetch(ctx, base+wasmengine.SpecsRelayPath(project, serviceURL))
		if err != nil && strings.Contains(err.Error(), "status 404") {
			return nil, wasmengine.ErrNoSpecs
		}
		return b, err
	}
}
