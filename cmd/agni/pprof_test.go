package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
)

func TestPprofBindsToLoopbackAlone(t *testing.T) {
	for _, c := range []struct {
		addr string
		ok   bool
	}{
		{"localhost:6060", true},
		{"127.0.0.1:6060", true},
		{"[::1]:6060", true},
		{":6060", false},
		{"0.0.0.0:6060", false},
		{"10.0.0.5:6060", false},
		{"pod.example:6060", false},
		{"localhost", false},
	} {
		if err := checkPprofAddr(c.addr); (err == nil) != c.ok {
			t.Errorf("checkPprofAddr(%q) = %v, want ok=%v", c.addr, err, c.ok)
		}
	}
}

func TestPprofServesTheHeapProfileUntilItsContextEnds(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	spawn := func(run func()) {
		wg.Add(1)
		go func() { defer wg.Done(); run() }()
	}
	bound, err := servePprof(ctx, "127.0.0.1:0", spawn, newServeLog(io.Discard))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := http.Get("http://" + bound + "/debug/pprof/heap?debug=1")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(body), "heap profile") {
		t.Errorf("GET /debug/pprof/heap = %d, %.60q; want a heap profile", resp.StatusCode, body)
	}
	stop()
	wg.Wait()
	if _, err := http.Get("http://" + bound + "/debug/pprof/"); err == nil {
		t.Error("the profiles still answer after the server's context ended")
	}
	if serveCmd().Flags().Lookup("pprof") == nil {
		t.Error("serve has no --pprof flag")
	}
}
