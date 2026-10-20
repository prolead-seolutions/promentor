package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
)

const (
	RequestIDHeader     = "X-Request-ID"
	CorrelationIDHeader = "X-Correlation-ID"
)

const RequestIDKey contextKey = "requestID"

func generateRandomID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// CorrelationID ensures every request has a unique Request-ID and Correlation-ID,
// propagating it across context and response headers for distributed tracing and logging.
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

		ctx := context.WithValue(r.Context(), RequestIDKey, reqID)

		w.Header().Set(RequestIDHeader, reqID)
		w.Header().Set(CorrelationIDHeader, corrID)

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
