package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/pprof"
	"time"
)

// checkPprofAddr refuses a --pprof address off this machine (agni issue 1966). A heap profile names
// the design data a server holds, and the endpoint asks nobody who they are, so it binds to loopback
// alone. An operator reaches it on a pod with kubectl port-forward or an ssh tunnel.
func checkPprofAddr(addr string) error {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return fmt.Errorf("--pprof %q: %w", addr, err)
	}
	if host == "localhost" {
		return nil
	}
	if ip := net.ParseIP(host); ip != nil && ip.IsLoopback() {
		return nil
	}
	return fmt.Errorf("--pprof %q: the profiles answer anyone who reaches them, so bind to loopback, such as localhost:6060 or 127.0.0.1:6060", addr)
}

// servePprof serves Go's runtime profiles at /debug/pprof/ on addr, on a listener of its own, until
// ctx ends. It returns the address it bound. The profile handlers stay off the API's mux, so --auth
// never has to know about them.
func servePprof(ctx context.Context, addr string, spawn func(func()), log io.Writer) (string, error) {
	if err := checkPprofAddr(addr); err != nil {
		return "", err
	}
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", fmt.Errorf("--pprof: %w", err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/debug/pprof/", pprof.Index)
	mux.HandleFunc("/debug/pprof/cmdline", pprof.Cmdline)
	mux.HandleFunc("/debug/pprof/profile", pprof.Profile)
	mux.HandleFunc("/debug/pprof/symbol", pprof.Symbol)
	mux.HandleFunc("/debug/pprof/trace", pprof.Trace)
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	spawn(func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(log, "--pprof: %v\n", err)
		}
	})
	spawn(func() {
		<-ctx.Done()
		_ = srv.Close()
	})
	return ln.Addr().String(), nil
}
