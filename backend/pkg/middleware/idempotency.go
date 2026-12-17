package middleware

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"promentor/pkg/cache"
	"promentor/pkg/respond"
)

type cachedResponse struct {
	status      int
	header      http.Header
	body        []byte
	inProgress  bool
	completedAt time.Time
}

type cachedPayloadDTO struct {
	Status int                 `json:"status"`
	Header map[string][]string `json:"header"`
	BodyB64 string             `json:"body_b64"`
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
// It uses distributed Redis caching across backend nodes when available, with an automatic in-memory fallback.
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

		callerScope, ok := UserIDFromCtx(r)
		if !ok || callerScope == "" {
			callerScope = r.RemoteAddr
		}
		scopedKey := fmt.Sprintf("%s:%s:%s:%s", callerScope, r.Method, r.URL.Path, key)
		redisKey := "idemp:" + scopedKey
		cacheStore := cache.Default()

		// Distributed Redis path
		if cacheStore != nil && cacheStore.IsRedis() {
			val, exists := cacheStore.Get(r.Context(), redisKey)
			if exists {
				if val == "IN_PROGRESS" {
					respond.Error(w, http.StatusConflict, "a request with this idempotency key is currently being processed")
					return
				}

				var dto cachedPayloadDTO
				if err := json.Unmarshal([]byte(val), &dto); err == nil {
					bodyBytes, _ := base64.StdEncoding.DecodeString(dto.BodyB64)
					w.Header().Set("X-Cache", "HIT-IDEMPOTENT")
					for k, vv := range dto.Header {
						for _, v := range vv {
							w.Header().Add(k, v)
						}
					}
					w.WriteHeader(dto.Status)
					_, _ = w.Write(bodyBytes)
					return
				}
			}

			// Mark in-progress lock in Redis (2 min TTL)
			_ = cacheStore.Set(r.Context(), redisKey, "IN_PROGRESS", 2*time.Minute)

			rec := &responseRecorder{
				ResponseWriter: w,
				status:         http.StatusOK,
			}
			next.ServeHTTP(rec, r)

			// Store completed response if not server error, otherwise clear lock for retry
			if rec.status < http.StatusInternalServerError {
				dto := cachedPayloadDTO{
					Status:  rec.status,
					Header:  rec.Header().Clone(),
					BodyB64: base64.StdEncoding.EncodeToString(rec.body.Bytes()),
				}
				if payloadBytes, err := json.Marshal(dto); err == nil {
					_ = cacheStore.Set(r.Context(), redisKey, string(payloadBytes), 24*time.Hour)
				}
			} else {
				_ = cacheStore.Delete(r.Context(), redisKey)
			}
			return
		}

		// In-Memory local fallback
		store := defaultIdempotencyStore

		store.mu.Lock()
		cached, exists := store.entries[scopedKey]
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
		store.entries[scopedKey] = entry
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
