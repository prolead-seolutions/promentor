package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"
)

const (
	RequestIDHeader     = "X-Request-ID"
	CorrelationIDHeader = "X-Correlation-ID"
	TraceParentHeader   = "traceparent"
)

const (
	RequestIDKey   contextKey = "requestID"
	TraceParentKey contextKey = "traceParent"
)

func generateRandomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func generateTraceparent() string {
	// W3C traceparent version 00: 00-{trace_id_32hex}-{parent_id_16hex}-{trace_flags_2hex}
	traceID := make([]byte, 16)
	parentID := make([]byte, 8)
	_, _ = rand.Read(traceID)
	_, _ = rand.Read(parentID)
	return fmt.Sprintf("00-%s-%s-01", hex.EncodeToString(traceID), hex.EncodeToString(parentID))
}

// CorrelationID ensures every request has a unique Request-ID, Correlation-ID, and W3C traceparent,
// propagating it across context and response headers for distributed tracing, APM, and logging.
func CorrelationID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := r.Header.Get(RequestIDHeader)
		if reqID == "" {
			reqID = generateRandomID()
		}

		corrID := r.Header.Get(CorrelationIDHeader)
		if corrID == "" {
			corrID = reqID
		}

		traceParent := strings.TrimSpace(r.Header.Get(TraceParentHeader))
		if traceParent == "" || len(traceParent) < 55 {
			traceParent = generateTraceparent()
		}

		ctx := context.WithValue(r.Context(), RequestIDKey, reqID)
		ctx = context.WithValue(ctx, TraceParentKey, traceParent)

		w.Header().Set(RequestIDHeader, reqID)
		w.Header().Set(CorrelationIDHeader, corrID)
		w.Header().Set(TraceParentHeader, traceParent)

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// RequestIDFromCtx retrieves the request ID from context if present.
func RequestIDFromCtx(ctx context.Context) string {
	if val, ok := ctx.Value(RequestIDKey).(string); ok {
		return val
	}
	return ""
}

// TraceParentFromCtx retrieves the W3C traceparent string from context if present.
func TraceParentFromCtx(ctx context.Context) string {
	if val, ok := ctx.Value(TraceParentKey).(string); ok {
		return val
	}
	return ""
}
