package main

import (
	"fmt"
	"os/signal"
	"sync/atomic"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/panyam/agni/internal/otelexport"
)

// telemetryCmd is `agni telemetry`, for a server's OpenTelemetry output (agni issue 2352).
func telemetryCmd() *cobra.Command {
	c := &cobra.Command{
		Use:   "telemetry",
		Short: "Work with a server's OpenTelemetry output",
	}
	c.AddCommand(telemetryTapCmd())
	return c
}

func telemetryTapCmd() *cobra.Command {
	var server, to string
	c := &cobra.Command{
		Use:   "tap",
		Short: "Relay a server's tap into a local OpenTelemetry collector",
		Long: `tap connects to the tap a server serves with agni serve --telemetry, and posts each metric export
and span batch it streams to the OTLP/HTTP collector --to names, as a server with --otel would. Run it
beside a collector the server cannot reach, such as grafana/otel-lgtm on a laptop. It reconnects when
the server restarts, and runs until interrupted. Nothing streamed names a design.`,
		Example: `  docker run -p 3000:3000 -p 4318:4318 grafana/otel-lgtm
  agni telemetry tap --server http://localhost:9464 --to http://localhost:4318`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if server == "" {
				return fmt.Errorf("--server names the tap's address, such as http://localhost:9464")
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), syscall.SIGINT, syscall.SIGTERM)
			defer stop()
			var metrics, traces atomic.Int64
			log := cmd.ErrOrStderr()
			err := otelexport.Relay(ctx, server, to, nil, func() {
				fmt.Fprintf(log, "tapping %s into %s\n", server, to)
			}, func(kind byte) {
				if kind == otelexport.FrameMetrics {
					metrics.Add(1)
				} else {
					traces.Add(1)
				}
			})
			fmt.Fprintf(log, "relayed %d metric exports and %d span batches\n", metrics.Load(), traces.Load())
			return err
		},
	}
	c.Flags().StringVar(&server, "server", "", "the tap's base URL, as agni serve --telemetry serves it, such as http://localhost:9464")
	c.Flags().StringVar(&to, "to", "http://localhost:4318", "the OTLP/HTTP collector's base URL; each export goes to /v1/metrics or /v1/traces under it")
	return c
}
