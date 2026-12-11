package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/panyam/agni/gen/go/agni/v1/webapi/webapiconnect"
)

// The proxy streams a write's body to ingest as it arrives, so an upload costs the serve replica no
// memory for the whole body (agni issue 2372). Ingest reads the first chunk while the client still
// holds the rest back; a proxy that held the body would wait for all of it first.
func TestServeOnlyStreamsAWriteToIngest(t *testing.T) {
	first := make(chan struct{})
	ingest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 5)
		if _, err := io.ReadFull(r.Body, buf); err != nil || string(buf) != "first" {
			t.Errorf("ingest read %q, %v; want the first chunk", buf, err)
		}
		close(first)
		rest, _ := io.ReadAll(r.Body)
		if string(rest) != "second" {
			t.Errorf("ingest read the rest as %q; want second", rest)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer ingest.Close()
	u, _ := url.Parse(ingest.URL)
	serve := httptest.NewServer(ServeOnly(http.NotFoundHandler(), u))
	defer serve.Close()

	body, send := io.Pipe()
	done := make(chan *http.Response, 1)
	go func() {
		resp, err := http.Post(serve.URL+webapiconnect.SnapshotServiceUploadBlobsProcedure, "application/proto", body)
		if err != nil {
			t.Error(err)
			done <- nil
			return
		}
		done <- resp
	}()
	if _, err := send.Write([]byte("first")); err != nil {
		t.Fatal(err)
	}
	select {
	case <-first:
	case <-time.After(5 * time.Second):
		t.Fatal("ingest saw no byte of the write before the client finished it; the proxy holds the body")
	}
	send.Write([]byte("second"))
	send.Close()
	if resp := <-done; resp == nil || resp.StatusCode != http.StatusOK {
		t.Errorf("the write through the serve replica = %v; want ingest's 200", resp)
	}
}

// A path that is neither a write nor a webhook goes to the serve replica's own handler.
func TestServeOnlyServesReadsItself(t *testing.T) {
	ingest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("a read reached ingest: %s", r.URL.Path)
	}))
	defer ingest.Close()
	u, _ := url.Parse(ingest.URL)
	serve := httptest.NewServer(ServeOnly(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusTeapot) }), u))
	defer serve.Close()
	resp, err := http.Post(serve.URL+webapiconnect.DesignServiceGetDesignProcedure, "application/json", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusTeapot {
		t.Errorf("GetDesign through ServeOnly = %d; want the serve replica's own handler", resp.StatusCode)
	}
}
