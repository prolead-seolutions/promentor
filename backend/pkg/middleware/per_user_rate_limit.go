package middleware

import (
	"net/http"
	"sync"
	"time"

	"promentor/pkg/respond"
)

const numShards = 256

// shardedUserLimiter divides the user map across numShards independent mutexes,
// reducing lock contention by ~numShards× compared to a single global mutex.
// Fix #4: replaces the single-mutex in-memory rate limiter.
type shardedUserLimiter struct {
	shards [numShards]limiterShard
	limit  int
	window time.Duration
}

type limiterShard struct {
	mu      sync.Mutex
	history map[string][]time.Time
}

func shardIndex(userID string) uint8 {
	// Simple FNV-1a hash to pick shard, avoids importing crypto.
	var h uint32 = 2166136261
	for i := 0; i < len(userID); i++ {
		h ^= uint32(userID[i])
		h *= 16777619
	}
	return uint8(h & (numShards - 1))
}

// NewPerUserRateLimiter creates a middleware that restricts requests per authenticated user.
// Uses sharded buckets to minimise lock contention under high concurrency.
func NewPerUserRateLimiter(limit int, window time.Duration) func(http.Handler) http.Handler {
	l := &shardedUserLimiter{limit: limit, window: window}
	for i := range l.shards {
		l.shards[i].history = make(map[string][]time.Time)
	}

	// Periodic cleanup goroutine: walks all shards every 5 minutes.
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			now := time.Now()
			for i := range l.shards {
				sh := &l.shards[i]
				sh.mu.Lock()
				for uid, timestamps := range sh.history {
					var valid []time.Time
					for _, ts := range timestamps {
						if now.Sub(ts) < l.window {
							valid = append(valid, ts)
						}
					}
					if len(valid) == 0 {
						delete(sh.history, uid)
					} else {
						sh.history[uid] = valid
					}
				}
				sh.mu.Unlock()
			}
		}
	}()

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userID, ok := UserIDFromCtx(r)
			if !ok || userID == "" {
				userID = r.RemoteAddr
			}

			sh := &l.shards[shardIndex(userID)]
			sh.mu.Lock()
			now := time.Now()
			cutoff := now.Add(-l.window)

			var recent []time.Time
			for _, ts := range sh.history[userID] {
				if ts.After(cutoff) {
					recent = append(recent, ts)
				}
			}

			if len(recent) >= l.limit {
				sh.mu.Unlock()
				respond.Error(w, http.StatusTooManyRequests, "rate limit exceeded: too many attempts, please try again later")
				return
			}

			sh.history[userID] = append(recent, now)
			sh.mu.Unlock()

			next.ServeHTTP(w, r)
		})
	}
}
