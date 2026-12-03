package middleware

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestIdempotencyMiddleware(t *testing.T) {
	var callCount int32

	handler := Idempotency(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt32(&callCount, 1)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"status":"booked"}`))
	}))

	// Request 1 with Idempotency-Key
	req1 := httptest.NewRequest(http.MethodPost, "/sessions/book", nil)
	req1.Header.Set("Idempotency-Key", "idemp-key-999")
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req1)

	if w1.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", w1.Code)
	}
	if atomic.LoadInt32(&callCount) != 1 {
		t.Fatalf("expected handler to be called once, got %d", callCount)
	}

	// Request 2 with same Idempotency-Key (should replay)
	req2 := httptest.NewRequest(http.MethodPost, "/sessions/book", nil)
	req2.Header.Set("Idempotency-Key", "idemp-key-999")
	w2 := httptest.NewRecorder()
	handler.ServeHTTP(w2, req2)

	if w2.Code != http.StatusCreated {
		t.Fatalf("expected cached status 201, got %d", w2.Code)
	}
	if w2.Body.String() != `{"status":"booked"}` {
		t.Fatalf("expected cached body, got %s", w2.Body.String())
	}
	if w2.Header().Get("X-Cache") != "HIT-IDEMPOTENT" {
		t.Fatalf("expected X-Cache HIT-IDEMPOTENT header")
	}
	if atomic.LoadInt32(&callCount) != 1 {
		t.Fatalf("expected handler not to be called again, but count is %d", callCount)
	}
}
