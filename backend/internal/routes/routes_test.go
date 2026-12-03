package routes

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"promentor/pkg/auth"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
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

func TestCORS(t *testing.T) {
	r := chi.NewRouter()

	// Custom CORS options with AllowOriginFunc
	r.Use(cors.Handler(cors.Options{
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			return true
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-API-Key", "Idempotency-Key", "X-Request-ID", "X-Correlation-ID"},
		ExposedHeaders:   []string{"Link", "X-Request-ID", "X-Correlation-ID", "X-Cache"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Post("/api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"token":"test"}`))
	})

	req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
	req.Header.Set("Origin", "http://localhost:4201")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "content-type")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	t.Logf("OPTIONS code: %d", w.Code)
	for k, v := range w.Header() {
		t.Logf("Header %s: %v", k, v)
	}

	if w.Header().Get("Access-Control-Allow-Origin") == "*" {
		t.Errorf("Access-Control-Allow-Origin should NOT be '*' when AllowCredentials is true!")
	}
	if w.Header().Get("Access-Control-Allow-Origin") != "http://localhost:4201" {
		t.Errorf("Expected Access-Control-Allow-Origin to be http://localhost:4201, got %s", w.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestRBACAndDisputeSecurity(t *testing.T) {
	r := chi.NewRouter()
	Register(r, &Dependencies{}, func(r *http.Request) bool { return true })

	menteeToken, err := auth.GenerateToken("mentee-1", "mentee")
	if err != nil {
		t.Fatalf("failed to generate mentee token: %v", err)
	}
	supportToken, err := auth.GenerateToken("support-1", "support_agent")
	if err != nil {
		t.Fatalf("failed to generate support token: %v", err)
	}

	// Mentee must NOT be able to resolve disputes
	req := httptest.NewRequest(http.MethodPatch, "/api/v1/disputes/disp-1", strings.NewReader(`{"status":"resolved_mentee"}`))
	req.Header.Set("Authorization", "Bearer "+menteeToken)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for mentee resolving dispute, got %d", w.Code)
	}

	// Support agent must NOT be able to impersonate users or toggle maintenance mode
	for _, path := range []string{"/api/v1/admin/users/u1/impersonate", "/api/v1/admin/system/maintenance", "/api/v1/admin/wallet/u1/adjust"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		req.Header.Set("Authorization", "Bearer "+supportToken)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Errorf("expected 403 Forbidden for support_agent on %s, got %d", path, w.Code)
		}
	}

	// Public feature flags endpoint should return 200
	req = httptest.NewRequest(http.MethodGet, "/api/v1/config/flags", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Errorf("expected 200 on GET /api/v1/config/flags, got %d", w.Code)
	}
}
