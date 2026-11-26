package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"promentor/internal/developer/domain"
	"promentor/pkg/models"
)

type mockDevUsecase struct {
	validKeys map[string]string // key -> userID
}

func (m *mockDevUsecase) RegisterWebhook(ctx context.Context, userID string, input domain.RegisterWebhookInput) (*models.Webhook, error) {
	return nil, nil
}
func (m *mockDevUsecase) ListWebhooks(ctx context.Context, userID string) ([]models.Webhook, error) {
	return nil, nil
}
func (m *mockDevUsecase) DeleteWebhook(ctx context.Context, id, userID string) error {
	return nil
}
func (m *mockDevUsecase) ListWebhookDeliveries(ctx context.Context, webhookID, userID string) ([]models.WebhookDelivery, error) {
	return nil, nil
}
func (m *mockDevUsecase) CreateAPIKey(ctx context.Context, userID string, input domain.CreateAPIKeyInput) (*domain.APIKeyCreatedResponse, error) {
	return nil, nil
}
func (m *mockDevUsecase) ListAPIKeys(ctx context.Context, userID string) ([]models.APIKey, error) {
	return nil, nil
}
func (m *mockDevUsecase) DeleteAPIKey(ctx context.Context, id, userID string) error {
	return nil
}
func (m *mockDevUsecase) ValidateAPIKey(ctx context.Context, rawKey string) (string, error) {
	if uid, ok := m.validKeys[rawKey]; ok {
		return uid, nil
	}
	return "", errors.New("invalid API key")
}

func TestAPIKeyAuth_Flow(t *testing.T) {
	mockDev := &mockDevUsecase{
		validKeys: map[string]string{
			"pm_live_secret123": "user-dev-99",
		},
	}

	finalHandlerCalled := false
	var capturedUserID, capturedRole string
	testHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		finalHandlerCalled = true
		capturedUserID, _ = UserIDFromCtx(r)
		capturedRole, _ = RoleFromCtx(r)
		w.WriteHeader(http.StatusOK)
	})

	// Chain APIKeyAuthMiddleware -> AuthRequired -> testHandler
	chain := APIKeyAuthMiddleware(mockDev)(AuthRequired(testHandler))

	// 1. Valid API key in X-API-Key header
	req := httptest.NewRequest("GET", "/api/v1/sessions/my", nil)
	req.Header.Set("X-API-Key", "pm_live_secret123")
	rec := httptest.NewRecorder()

	chain.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d (body: %s)", rec.Code, rec.Body.String())
	}
	if !finalHandlerCalled {
		t.Fatal("expected final handler to be called")
	}
	if capturedUserID != "user-dev-99" {
		t.Errorf("expected userID 'user-dev-99', got '%s'", capturedUserID)
	}
	if capturedRole == "" {
		t.Errorf("expected non-empty role in context")
	}

	// 2. Invalid API key should be rejected with 401
	reqInvalid := httptest.NewRequest("GET", "/api/v1/sessions/my", nil)
	reqInvalid.Header.Set("X-API-Key", "invalid_key")
	recInvalid := httptest.NewRecorder()

	chain.ServeHTTP(recInvalid, reqInvalid)
	if recInvalid.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 Unauthorized for bad API key, got %d", recInvalid.Code)
	}
}
