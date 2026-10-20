package middleware

import (
	"fmt"
	"net/http"
)

// CacheControl returns a middleware that sets the Cache-Control response header
// with the given max-age in seconds for successful GET requests.
func CacheControl(maxAgeSeconds int) func(http.Handler) http.Handler {
	headerVal := fmt.Sprintf("public, max-age=%d, stale-while-revalidate=%d", maxAgeSeconds, maxAgeSeconds/2)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				w.Header().Set("Cache-Control", headerVal)
			}
			next.ServeHTTP(w, r)
		})
	}
}
