package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCacheControl(t *testing.T) {
	mw := CacheControl(60)
	handler := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	// Test GET request gets Cache-Control header
	req := httptest.NewRequest(http.MethodGet, "/mentors", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)

	cc := w.Header().Get("Cache-Control")
	if cc != "public, max-age=60, stale-while-revalidate=30" {
		t.Errorf("expected Cache-Control header to be set, got '%s'", cc)
	}

	// Test POST request does not get Cache-Control header
	reqPost := httptest.NewRequest(http.MethodPost, "/mentors", nil)
	wPost := httptest.NewRecorder()
	handler.ServeHTTP(wPost, reqPost)

	if ccPost := wPost.Header().Get("Cache-Control"); ccPost != "" {
		t.Errorf("expected empty Cache-Control on POST, got '%s'", ccPost)
	}
}
