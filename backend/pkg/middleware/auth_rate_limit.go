package middleware

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"promentor/pkg/respond"
)

type clientAttempt struct {
	count     int
	resetTime time.Time
}

// AuthRateLimiter provides granular rate limiting for sensitive endpoints like login and MFA.
type AuthRateLimiter struct {
	mu       sync.Mutex
	attempts map[string]*clientAttempt
	max      int
	window   time.Duration
}

// NewAuthRateLimiter creates a rate limiter with a maximum number of attempts per time window.
func NewAuthRateLimiter(max int, window time.Duration) *AuthRateLimiter {
	limiter := &AuthRateLimiter{
		attempts: make(map[string]*clientAttempt),
		max:      max,
		window:   window,
	}

	// Periodically prune stale entries
	go func() {
		ticker := time.NewTicker(window * 2)
		for range ticker.C {
			limiter.mu.Lock()
			now := time.Now()
			for k, v := range limiter.attempts {
				if now.After(v.resetTime) {
					delete(limiter.attempts, k)
				}
			}
			limiter.mu.Unlock()
		}
	}()

	return limiter
}

func (l *AuthRateLimiter) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := extractIP(r)

		l.mu.Lock()
		now := time.Now()
		entry, exists := l.attempts[ip]

		if !exists || now.After(entry.resetTime) {
			l.attempts[ip] = &clientAttempt{
				count:     1,
				resetTime: now.Add(l.window),
			}
			l.mu.Unlock()
			next.ServeHTTP(w, r)
			return
		}

		if entry.count >= l.max {
			l.mu.Unlock()
			w.Header().Set("Retry-After", "60")
			respond.JSON(w, http.StatusTooManyRequests, map[string]string{
				"error": "too many requests, please try again later",
			})
			return
		}

		entry.count++
		l.mu.Unlock()
		next.ServeHTTP(w, r)
	})
}

func extractIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return strings.TrimSpace(xri)
	}
	// fallback to RemoteAddr without port
	addr := r.RemoteAddr
	if colon := strings.LastIndex(addr, ":"); colon != -1 {
		return addr[:colon]
	}
	return addr
}
