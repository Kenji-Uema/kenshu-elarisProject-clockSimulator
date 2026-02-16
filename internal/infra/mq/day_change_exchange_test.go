package mq

import (
	"context"
	"testing"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func TestBuildPropagationHeadersWithTraceContext(t *testing.T) {
	prev := otel.GetTextMapPropagator()
	otel.SetTextMapPropagator(propagation.TraceContext{})
	t.Cleanup(func() { otel.SetTextMapPropagator(prev) })

	sc := trace.NewSpanContext(trace.SpanContextConfig{
		TraceID:    trace.TraceID{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1},
		SpanID:     trace.SpanID{2, 2, 2, 2, 2, 2, 2, 2},
		TraceFlags: trace.FlagsSampled,
		Remote:     false,
	})
	ctx := trace.ContextWithSpanContext(context.Background(), sc)

	headers := buildPropagationHeaders(ctx)
	if _, ok := headers["traceparent"]; !ok {
		t.Fatal("expected traceparent header to be injected")
	}
}

func TestBuildPropagationHeadersWithoutTraceContext(t *testing.T) {
	headers := buildPropagationHeaders(context.Background())
	if _, ok := headers["traceparent"]; ok {
		t.Fatal("expected no traceparent header without span context")
	}
}
