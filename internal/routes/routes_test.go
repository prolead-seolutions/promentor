package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
)

func TestHealthAndReadinessEndpoints(t *testing.T) {
	r := chi.NewRouter()

	deps := &Dependencies{}
	dbPing := func(r *http.Request) bool {
		return true
	}

	Register(r, deps, dbPing)

	// Test GET /health
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected GET /health to return 200, got %d", w.Code)
	}

	// Test GET /ready
	req = httptest.NewRequest(http.MethodGet, "/ready", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected GET /ready to return 200, got %d", w.Code)
	}

	// Test GET /live
	req = httptest.NewRequest(http.MethodGet, "/live", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Errorf("expected GET /live to return 200, got %d", w.Code)
	}
}

func TestUnauthenticatedProtectedEndpoints(t *testing.T) {
	r := chi.NewRouter()
	deps := &Dependencies{}
	dbPing := func(r *http.Request) bool { return true }
	Register(r, deps, dbPing)

	protectedRoutes := []string{
		"/api/v1/users/me",
		"/api/v1/users/me/profile",
		"/api/v1/sessions/my",
		"/api/v1/payments/history",
		"/api/v1/notifications",
	}

	for _, path := range protectedRoutes {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)

		if w.Code != http.StatusUnauthorized {
			t.Errorf("expected GET %s to return 401 Unauthorized without token, got %d", path, w.Code)
		}
	}
}
