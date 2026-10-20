package middleware

import (
	"hash/fnv"
	"net/http"
	"strconv"
)

// ABTestMiddleware evaluates an experiment variant based on user ID or remote address
// and attaches `X-Experiment-Variant` response header.
func ABTestMiddleware(experimentName string, variantAPercent int) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromCtx(r)
			if !ok || userID == "" {
				userID = r.RemoteAddr
			}

			h := fnv.New32a()
			_, _ = h.Write([]byte(experimentName + ":" + userID))
			bucket := int(h.Sum32() % 100)

			variant := "variant_b"
			if bucket < variantAPercent {
				variant = "variant_a"
			}

			w.Header().Set("X-Experiment-Name", experimentName)
			w.Header().Set("X-Experiment-Variant", variant)
			w.Header().Set("X-Experiment-Bucket", strconv.Itoa(bucket))

			next.ServeHTTP(w, r)
		})
	}
}
