package telemetry

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"time"

	"promentor/pkg/logger"

	"go.uber.org/zap"
)

type contextKey string

const (
	TraceIDKey contextKey = "traceID"
	SpanIDKey  contextKey = "spanID"
)

// Span represents a telemetry trace span.
type Span struct {
	TraceID   string
	SpanID    string
	Name      string
	StartTime time.Time
}

// GenerateID produces a random hex string of given byte length.
func GenerateID(bytesLen int) string {
	b := make([]byte, bytesLen)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// StartSpan creates a new child span within context.
func StartSpan(ctx context.Context, name string) (context.Context, *Span) {
	traceID, ok := ctx.Value(TraceIDKey).(string)
	if !ok || traceID == "" {
		traceID = GenerateID(16)
	}
	spanID := GenerateID(8)

	span := &Span{
		TraceID:   traceID,
		SpanID:    spanID,
		Name:      name,
		StartTime: time.Now().UTC(),
	}

	childCtx := context.WithValue(ctx, TraceIDKey, traceID)
	childCtx = context.WithValue(childCtx, SpanIDKey, spanID)
	return childCtx, span
}

// End finishes the span and logs the structured duration span.
func (s *Span) End() {
	duration := time.Since(s.StartTime)
	if logger.Log != nil {
		logger.Log.Info("🔍 [TELEMETRY SPAN]",
			zap.String("trace_id", s.TraceID),
			zap.String("span_id", s.SpanID),
			zap.String("name", s.Name),
			zap.Duration("duration", duration),
		)
	}
}

// TraceIDFromCtx returns the current trace ID from context.
func TraceIDFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(TraceIDKey).(string); ok {
		return v
	}
	return ""
}

// OtelMiddleware extracts or creates W3C/ProMentor trace ID and attaches it to response.
func OtelMiddleware(serviceName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			traceID := r.Header.Get("X-Trace-ID")
			if traceID == "" {
				traceID = GenerateID(16)
			}

			ctx := context.WithValue(r.Context(), TraceIDKey, traceID)
			ctx, span := StartSpan(ctx, r.Method+" "+r.URL.Path)
			defer span.End()

			w.Header().Set("X-Trace-ID", traceID)
			w.Header().Set("X-Service-Name", serviceName)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
