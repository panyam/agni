// devingress stands in for the chart's ingress on one machine, for make dev (agni issue 2729). It
// sends each write rpc in server.WriteProcedures and each webhook in server.HookPaths to the agni
// serve process run as --role ingest, and everything else to the one run as --role serve, as the
// chart's ingress routes them to the ingest and serve pods.
//
//	go run ./tools/devingress --addr :8080 --serve http://127.0.0.1:8081 --ingest http://127.0.0.1:8082
//
// It reads the same lists the serve role and the chart's tests read, so a new write rpc reaches
// ingest here with no edit. Each answer carries X-Agni-Dev-Route, ingest or serve. A process that
// isn't answering, such as one devloop is restarting, gets a 502 that names it.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"time"

	"github.com/panyam/agni/internal/server"
)

const (
	toServe  = "serve"
	toIngest = "ingest"
)

// routeHeader names the process that answered.
const routeHeader = "X-Agni-Dev-Route"

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	serveURL := flag.String("serve", "http://127.0.0.1:8081", "the agni serve run as --role serve")
	ingestURL := flag.String("ingest", "http://127.0.0.1:8082", "the agni serve run as --role ingest")
	flag.Parse()
	serve, err := url.Parse(*serveURL)
	if err != nil {
		log.Fatalf("devingress: --serve: %v", err)
	}
	ingest, err := url.Parse(*ingestURL)
	if err != nil {
		log.Fatalf("devingress: --ingest: %v", err)
	}
	log.Printf("devingress: %s, writes and hooks to %s, the rest to %s", *addr, ingest, serve)
	// A request gets a bound on its headers and none on its body or answer, since an answer can be a
	// stream that stays open, as the chart's ingress allows.
	srv := &http.Server{Addr: *addr, Handler: newHandler(serve, ingest), ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

// route says which process answers path.
func route(path string) string {
	if slices.Contains(server.WriteProcedures, path) || slices.Contains(server.HookPaths, path) {
		return toIngest
	}
	return toServe
}

func newHandler(serve, ingest *url.URL) http.Handler {
	proxies := map[string]http.Handler{toServe: proxy(toServe, serve), toIngest: proxy(toIngest, ingest)}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		to := route(r.URL.Path)
		w.Header().Set(routeHeader, to)
		proxies[to].ServeHTTP(w, r)
	})
}

// proxy streams each answer as it comes, so a Connect server stream or an event stream reaches the
// browser at once, and sets X-Forwarded-For, -Host and -Proto as an ingress does.
func proxy(name string, target *url.URL) http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.SetXForwarded()
			r.Out.Host = r.In.Host
		},
		FlushInterval: -1,
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			http.Error(w, fmt.Sprintf("devingress: %s at %s isn't answering (devloop may be restarting it): %v", name, target.Host, err), http.StatusBadGateway)
		},
	}
}
