package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func TestPerUserRateLimiter(t *testing.T) {
	mw := NewPerUserRateLimiter(3, 100*time.Millisecond)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	userID := "user-123"

	makeReq := func() int {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		ctx := context.WithValue(req.Context(), UserIDKey, userID)
		req = req.WithContext(ctx)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		return w.Code
	}

	// First 3 should succeed
	for i := 0; i < 3; i++ {
		if code := makeReq(); code != http.StatusOK {
			t.Fatalf("request %d expected status 200, got %d", i+1, code)
		}
	}

	// 4th should be rate limited
	if code := makeReq(); code != http.StatusTooManyRequests {
		t.Fatalf("expected status 429 Too Many Requests, got %d", code)
	}

	// Wait for window to expire
	time.Sleep(120 * time.Millisecond)

	// Should succeed again
	if code := makeReq(); code != http.StatusOK {
		t.Fatalf("expected status 200 after window expiry, got %d", code)
	}
}

func TestPerUserRateLimiter_ConcurrentShards(t *testing.T) {
	mw := NewPerUserRateLimiter(50, 1*time.Second)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.RemoteAddr = "192.168.1." + string(rune('0'+idx%10))
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Errorf("expected 200, got %d", w.Code)
			}
		}(i)
	}
	wg.Wait()
}
