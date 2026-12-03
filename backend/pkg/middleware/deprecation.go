// Package middleware provides HTTP middlewares including deprecation and sunset headers.
package middleware

import (
	"net/http"
	"time"
)

// DeprecationHeaders returns a middleware that attaches RFC 8594 / draft Deprecation and Sunset headers.
func DeprecationHeaders(deprecationDate string, sunsetDate time.Time) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if deprecationDate != "" {
				w.Header().Set("Deprecation", deprecationDate)
			}
			if !sunsetDate.IsZero() {
				w.Header().Set("Sunset", sunsetDate.UTC().Format(http.TimeFormat))
			}
			next.ServeHTTP(w, r)
		})
	}
}
