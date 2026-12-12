package main

import (
	"context"
	"io"
	"net"
	"net/http"
	"testing"
	"time"

	skhttp "github.com/panyam/servicekit/http"
)

// A pod stopped mid-request, as a rolling upgrade stops the old ones, finishes the requests it has
// rather than cancel them, so a reader opening a board then sees no error (agni issue 2373). The
// platform-chart exercise's upgrade step caught Ingest answering "canceled" on a stopping pod.
func TestAStoppingServerFinishesItsInFlightRequests(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	started, cancelled := make(chan struct{}), make(chan error, 1)
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		close(started)
		select {
		case <-time.After(300 * time.Millisecond):
			cancelled <- nil
			io.WriteString(w, "done")
		case <-r.Context().Done():
			cancelled <- r.Context().Err()
		}
	})}
	stop, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- skhttp.ListenAndServeGraceful(srv, gracefulOptions(viewerOpts{listener: ln, stop: stop})...) }()

	answered := make(chan string, 1)
	go func() {
		resp, err := http.Get("http://" + ln.Addr().String() + "/")
		if err != nil {
			answered <- err.Error()
			return
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		answered <- string(b)
	}()
	<-started
	cancel()
	if err := <-cancelled; err != nil {
		t.Errorf("the in-flight request's context ended with %v when the server stopped; want it to finish", err)
	}
	if got := <-answered; got != "done" {
		t.Errorf("the in-flight request answered %q; want done", got)
	}
	if err := <-done; err != nil {
		t.Errorf("ListenAndServeGraceful = %v; want a clean drain", err)
	}
}
