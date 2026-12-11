package main

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/panyam/agni/internal/otelexport"
)

// serveTelemetry serves tap's stream at otelexport.TapPath on addr, on a listener of its own, until
// ctx ends, and returns the address it bound (agni issue 2352). Like --pprof it stays off the API's
// mux. Unlike a profile, the stream names no design, so any address may be bound. An operator reaches
// a pod's with kubectl port-forward.
func serveTelemetry(ctx context.Context, addr string, tap *otelexport.Tap, spawn func(func()), log io.Writer) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", fmt.Errorf("--telemetry: %w", err)
	}
	mux := http.NewServeMux()
	mux.Handle(otelexport.TapPath, tap.Handler(ctx))
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	spawn(func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(log, "--telemetry: %v\n", err)
		}
	})
	spawn(func() {
		<-ctx.Done()
		_ = srv.Close()
	})
	return ln.Addr().String(), nil
}
