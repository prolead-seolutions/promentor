package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"promentor/internal/developer/domain"
	"promentor/internal/developer/usecase"
	"promentor/pkg/models"
)

type mockDeveloperRepo struct {
	webhooks   map[string]*models.Webhook
	deliveries map[string][]models.WebhookDelivery
	keys       map[string]*models.APIKey
}

func newMockDeveloperRepo() *mockDeveloperRepo {
	return &mockDeveloperRepo{
		webhooks:   make(map[string]*models.Webhook),
		deliveries: make(map[string][]models.WebhookDelivery),
		keys:       make(map[string]*models.APIKey),
	}
}

func (m *mockDeveloperRepo) RegisterWebhook(ctx context.Context, wh *models.Webhook) error {
	wh.ID = "wh-1"
	m.webhooks[wh.ID] = wh
	return nil
}

func (m *mockDeveloperRepo) GetWebhooksByUserID(ctx context.Context, userID string) ([]models.Webhook, error) {
	var list []models.Webhook
	for _, wh := range m.webhooks {
		if wh.UserID == userID {
			list = append(list, *wh)
		}
	}
	return list, nil
}

func (m *mockDeveloperRepo) GetWebhookByID(ctx context.Context, id string) (*models.Webhook, error) {
	if wh, ok := m.webhooks[id]; ok {
		return wh, nil
	}
	return nil, errors.New("not found")
}

func (m *mockDeveloperRepo) DeleteWebhook(ctx context.Context, id, userID string) error {
	delete(m.webhooks, id)
	return nil
}

func (m *mockDeveloperRepo) CreateWebhookDelivery(ctx context.Context, delivery *models.WebhookDelivery) error {
	delivery.ID = "del-1"
	m.deliveries[delivery.WebhookID] = append(m.deliveries[delivery.WebhookID], *delivery)
	return nil
}

func (m *mockDeveloperRepo) GetWebhookDeliveries(ctx context.Context, webhookID string) ([]models.WebhookDelivery, error) {
	return m.deliveries[webhookID], nil
}

func (m *mockDeveloperRepo) GetPendingDeliveries(ctx context.Context, limit int) ([]models.WebhookDelivery, error) {
	return nil, nil
}

func (m *mockDeveloperRepo) UpdateDeliveryStatus(ctx context.Context, id string, statusCode, attempts int, status string, nextRetry *time.Time) error {
	return nil
}

func (m *mockDeveloperRepo) CreateAPIKey(ctx context.Context, key *models.APIKey) error {
	key.ID = "key-1"
	m.keys[key.KeyPrefix] = key
	return nil
}

func (m *mockDeveloperRepo) GetAPIKeysByUserID(ctx context.Context, userID string) ([]models.APIKey, error) {
	var list []models.APIKey
	for _, k := range m.keys {
		if k.UserID == userID && k.IsActive {
			list = append(list, *k)
		}
	}
	return list, nil
}

func (m *mockDeveloperRepo) GetAPIKeyByPrefix(ctx context.Context, prefix string) (*models.APIKey, error) {
	if k, ok := m.keys[prefix]; ok {
		return k, nil
	}
	return nil, errors.New("key not found")
}

func (m *mockDeveloperRepo) DeleteAPIKey(ctx context.Context, id, userID string) error {
	for _, k := range m.keys {
		if k.ID == id && k.UserID == userID {
			k.IsActive = false
		}
	}
	return nil
}

func (m *mockDeveloperRepo) TouchAPIKey(ctx context.Context, id string) error {
	return nil
}

func TestRegisterAndListWebhooks(t *testing.T) {
	repo := newMockDeveloperRepo()
	uc := usecase.NewDeveloperUsecase(repo)
	ctx := context.Background()

	wh, err := uc.RegisterWebhook(ctx, "user-1", domain.RegisterWebhookInput{
		URL:    "https://api.example.com/webhook",
		Events: []string{"session.booked", "session.completed"},
	})
	if err != nil {
		t.Fatalf("register webhook error: %v", err)
	}
	if wh.Secret == "" {
		t.Error("expected generated secret for webhook signing")
	}

	list, err := uc.ListWebhooks(ctx, "user-1")
	if err != nil {
		t.Fatalf("list webhooks error: %v", err)
	}
	if len(list) != 1 {
		t.Fatalf("expected 1 webhook, got %d", len(list))
	}
}

func TestAPIKeyLifecycleAndValidation(t *testing.T) {
	repo := newMockDeveloperRepo()
	uc := usecase.NewDeveloperUsecase(repo)
	ctx := context.Background()

	resp, err := uc.CreateAPIKey(ctx, "user-1", domain.CreateAPIKeyInput{
		Name:      "Production Key",
		Scopes:    []string{"sessions.read", "mentors.read"},
		ExpiresIn: 30,
	})
	if err != nil {
		t.Fatalf("create api key error: %v", err)
	}
	if resp.RawKey == "" || resp.KeyPrefix == "" {
		t.Errorf("unexpected key response: %+v", resp)
	}

	// Validate valid key
	uid, err := uc.ValidateAPIKey(ctx, resp.RawKey)
	if err != nil {
		t.Fatalf("validate API key error: %v", err)
	}
	if uid != "user-1" {
		t.Errorf("expected user-1, got %s", uid)
	}

	// Validate invalid key
	_, err = uc.ValidateAPIKey(ctx, "pm_live_invalid_key_value")
	if err == nil {
		t.Error("expected error for invalid key, got nil")
	}
}
