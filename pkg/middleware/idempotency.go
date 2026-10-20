package middleware

import (
	"bytes"
	"net/http"
	"sync"
	"time"

	"promentor/pkg/respond"
)

type cachedResponse struct {
	status      int
	header      http.Header
	body        []byte
	inProgress  bool
	completedAt time.Time
}

type IdempotencyStore struct {
	mu      sync.RWMutex
	entries map[string]*cachedResponse
	ttl     time.Duration
}

func NewIdempotencyStore(ttl time.Duration) *IdempotencyStore {
	store := &IdempotencyStore{
		entries: make(map[string]*cachedResponse),
		ttl:     ttl,
	}

	go func() {
		ticker := time.NewTicker(10 * time.Minute)
		for range ticker.C {
			now := time.Now()
			store.mu.Lock()
			for k, v := range store.entries {
				if !v.inProgress && now.Sub(v.completedAt) > store.ttl {
					delete(store.entries, k)
				}
			}
			store.mu.Unlock()
		}
	}()

	return store
}

var defaultIdempotencyStore = NewIdempotencyStore(24 * time.Hour)

type responseRecorder struct {
	http.ResponseWriter
	status int
	body   bytes.Buffer
}

func (r *responseRecorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *responseRecorder) Write(b []byte) (int, error) {
	r.body.Write(b)
	return r.ResponseWriter.Write(b)
}

// Idempotency returns a middleware that guarantees idempotency for mutating requests carrying an Idempotency-Key header.
func Idempotency(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost && r.Method != http.MethodPut && r.Method != http.MethodPatch {
			next.ServeHTTP(w, r)
			return
		}

		key := r.Header.Get("Idempotency-Key")
		if key == "" {
			next.ServeHTTP(w, r)
			return
		}

		store := defaultIdempotencyStore

		store.mu.Lock()
		cached, exists := store.entries[key]
		if exists {
			if cached.inProgress {
				store.mu.Unlock()
				respond.Error(w, http.StatusConflict, "a request with this idempotency key is currently being processed")
				return
			}

			// Replay cached response
			store.mu.Unlock()
			w.Header().Set("X-Cache", "HIT-IDEMPOTENT")
			for k, v := range cached.header {
				w.Header()[k] = v
			}
			w.WriteHeader(cached.status)
			_, _ = w.Write(cached.body)
			return
		}

		// Mark as in-progress
		entry := &cachedResponse{inProgress: true}
		store.entries[key] = entry
		store.mu.Unlock()

		rec := &responseRecorder{
			ResponseWriter: w,
			status:         http.StatusOK,
		}

		next.ServeHTTP(rec, r)

		store.mu.Lock()
		entry.status = rec.status
		entry.header = rec.Header().Clone()
		entry.body = rec.body.Bytes()
		entry.inProgress = false
		entry.completedAt = time.Now()
		store.mu.Unlock()
	})
}
