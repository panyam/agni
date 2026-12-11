//go:build !js && !wasip1

package otelexport

import (
	"context"
	"errors"
	"time"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// Outlets are where Start sends the metrics and spans.
type Outlets struct {
	// Push sends them over OTLP/HTTP to where the standard variables say (agni issue 2145).
	Push bool
	// Tap streams them to the clients connected to its Handler, metrics every TapInterval, or every
	// minute when it is zero (agni issue 2352).
	Tap         *Tap
	TapInterval time.Duration
}

// Start makes an Exporter whose metrics and spans go to out. Push sends them over OTLP/HTTP, to where the standard
// variables say: OTEL_EXPORTER_OTLP_ENDPOINT, or its _METRICS_ and _TRACES_ forms, with their
// headers, protocol and timeout. OTEL_TRACES_SAMPLER picks which requests trace, every one by
// default, and OTEL_METRIC_EXPORT_INTERVAL how often metrics go. OTEL_RESOURCE_ATTRIBUTES and
// OTEL_SERVICE_NAME add to the resource, which names the service agni-serve and its version.
//
// out says where the metrics and spans go. shutdown flushes what is pending and stops every exporter.
func Start(ctx context.Context, version string, out Outlets) (e *Exporter, shutdown func(context.Context) error, err error) {
	res, err := resource.Merge(resource.Default(), resource.NewSchemaless(
		semconv.ServiceName("agni-serve"), semconv.ServiceVersion(version)))
	if err != nil {
		return nil, nil, err
	}
	// The environment's resource comes last, so an operator's OTEL_SERVICE_NAME wins.
	if env, err := resource.New(ctx, resource.WithFromEnv()); err == nil {
		if merged, err := resource.Merge(res, env); err == nil {
			res = merged
		}
	}
	var mopts []sdkmetric.Option
	var topts []sdktrace.TracerProviderOption
	var stops []func(context.Context) error
	stop := func(ctx context.Context) error {
		var errs []error
		for _, s := range stops {
			errs = append(errs, s(ctx))
		}
		return errors.Join(errs...)
	}
	if out.Push {
		mexp, err := otlpmetrichttp.New(ctx)
		if err != nil {
			return nil, nil, errors.Join(err, stop(ctx))
		}
		stops = append(stops, mexp.Shutdown)
		texp, err := otlptracehttp.New(ctx)
		if err != nil {
			return nil, nil, errors.Join(err, stop(ctx))
		}
		stops = append(stops, texp.Shutdown)
		mopts = append(mopts, sdkmetric.WithReader(sdkmetric.NewPeriodicReader(mexp)))
		topts = append(topts, sdktrace.WithBatcher(texp))
	}
	if out.Tap != nil {
		reader, spans, err := out.Tap.outlets(ctx, out.TapInterval)
		if err != nil {
			return nil, nil, errors.Join(err, stop(ctx))
		}
		mopts = append(mopts, sdkmetric.WithReader(reader))
		topts = append(topts, sdktrace.WithSpanProcessor(spans))
	}
	mp := sdkmetric.NewMeterProvider(append(mopts, sdkmetric.WithResource(res))...)
	tp := sdktrace.NewTracerProvider(append(topts, sdktrace.WithResource(res))...)
	e, err = New(mp, tp)
	if err != nil {
		return nil, nil, errors.Join(err, mp.Shutdown(ctx), tp.Shutdown(ctx))
	}
	return e, func(ctx context.Context) error { return errors.Join(tp.Shutdown(ctx), mp.Shutdown(ctx)) }, nil
}
