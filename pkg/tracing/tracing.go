package tracing

import (
	"context"
	"log"
	"sync"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/jaeger"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

var (
	tracerProvider *sdktrace.TracerProvider
	tracerOnce     sync.Once
)

type TracerInterface interface {
	Start(ctx context.Context, name string) (context.Context, Span)
}

type Span interface {
	End()
}

type otelTracer struct {
	tr oteltrace.Tracer
}

type otelSpan struct {
	span oteltrace.Span
}

func (t *otelTracer) Start(ctx context.Context, name string) (context.Context, Span) {
	ctx, span := t.tr.Start(ctx, name)
	return ctx, &otelSpan{span: span}
}

func (s *otelSpan) End() {
	s.span.End()
}

var globalTracer TracerInterface = &otelTracer{tr: otel.Tracer("app-tracer")}

func Tracer() TracerInterface {
	return globalTracer
}

func InitTracer(serviceName, jaegerEndpoint string) func(ctx context.Context) error {
	tracerOnce.Do(func() {
		endpoint := jaegerEndpoint
		exp, err := jaeger.New(jaeger.WithCollectorEndpoint(jaeger.WithEndpoint(endpoint)))
		if err != nil {
			log.Fatalf("failed to create Jaeger exporter: %v", err)
		}
		resource := resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(serviceName),
		)
		tracerProvider = sdktrace.NewTracerProvider(
			sdktrace.WithBatcher(exp),
			sdktrace.WithResource(resource),
		)
		otel.SetTracerProvider(tracerProvider)
		globalTracer = &otelTracer{tr: otel.Tracer(serviceName)}
	})
	return func(ctx context.Context) error {
		if tracerProvider != nil {
			return tracerProvider.Shutdown(ctx)
		}
		return nil
	}
}
