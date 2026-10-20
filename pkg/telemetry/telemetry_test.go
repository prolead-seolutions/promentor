package telemetry_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"promentor/pkg/telemetry"
)

func TestTraceSpanContext(t *testing.T) {
	ctx := context.Background()
	childCtx, span := telemetry.StartSpan(ctx, "test_operation")
	defer span.End()

	traceID := telemetry.TraceIDFromCtx(childCtx)
	if traceID == "" {
		t.Error("expected valid trace ID in context")
	}
	if span.TraceID != traceID {
		t.Errorf("span trace ID %s != context trace ID %s", span.TraceID, traceID)
	}
}

func TestOtelMiddleware(t *testing.T) {
	middleware := telemetry.OtelMiddleware("promentor-test")
	handler := middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		traceID := telemetry.TraceIDFromCtx(r.Context())
		if traceID == "" {
			t.Error("expected trace ID in request context")
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/api/v1/health", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	respTraceID := rr.Header().Get("X-Trace-ID")
	if respTraceID == "" {
		t.Error("expected X-Trace-ID header in response")
	}
	if rr.Header().Get("X-Service-Name") != "promentor-test" {
		t.Errorf("unexpected service name header: %s", rr.Header().Get("X-Service-Name"))
	}
}
