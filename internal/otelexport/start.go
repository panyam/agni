package otelexport

import (
	"context"
	"errors"

	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
)

// Start makes an Exporter that sends metrics and spans over OTLP/HTTP, to where the standard
// variables say: OTEL_EXPORTER_OTLP_ENDPOINT, or its _METRICS_ and _TRACES_ forms, with their
// headers, protocol and timeout. OTEL_TRACES_SAMPLER picks which requests trace, every one by
// default, and OTEL_METRIC_EXPORT_INTERVAL how often metrics go. OTEL_RESOURCE_ATTRIBUTES and
// OTEL_SERVICE_NAME add to the resource, which names the service agni-serve and its version.
//
// shutdown flushes what is pending and stops both exporters.
func Start(ctx context.Context, version string) (e *Exporter, shutdown func(context.Context) error, err error) {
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
	mexp, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return nil, nil, err
	}
	texp, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, nil, errors.Join(err, mexp.Shutdown(ctx))
	}
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithResource(res), sdkmetric.WithReader(sdkmetric.NewPeriodicReader(mexp)))
	tp := sdktrace.NewTracerProvider(sdktrace.WithResource(res), sdktrace.WithBatcher(texp))
	e, err = New(mp, tp)
	if err != nil {
		return nil, nil, errors.Join(err, mp.Shutdown(ctx), tp.Shutdown(ctx))
	}
	return e, func(ctx context.Context) error { return errors.Join(tp.Shutdown(ctx), mp.Shutdown(ctx)) }, nil
}
