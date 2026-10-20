package domain

import (
	"context"
	"time"

	"promentor/pkg/models"
)

type RegisterWebhookInput struct {
	URL    string   `json:"url"`
	Events []string `json:"events"`
}

type CreateAPIKeyInput struct {
	Name      string   `json:"name"`
	Scopes    []string `json:"scopes"` // e.g. ["sessions.read", "mentors.read"]
	ExpiresIn int      `json:"expires_in_days"` // optional days until expiration
}

type APIKeyCreatedResponse struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	KeyPrefix string    `json:"key_prefix"`
	RawKey    string    `json:"raw_key"` // Shown ONLY once on creation
	Scopes    string    `json:"scopes"`
	CreatedAt time.Time `json:"created_at"`
}

type DeveloperRepository interface {
	RegisterWebhook(ctx context.Context, wh *models.Webhook) error
	GetWebhooksByUserID(ctx context.Context, userID string) ([]models.Webhook, error)
	GetWebhookByID(ctx context.Context, id string) (*models.Webhook, error)
	DeleteWebhook(ctx context.Context, id, userID string) error

	CreateWebhookDelivery(ctx context.Context, delivery *models.WebhookDelivery) error
	GetWebhookDeliveries(ctx context.Context, webhookID string) ([]models.WebhookDelivery, error)
	GetPendingDeliveries(ctx context.Context, limit int) ([]models.WebhookDelivery, error)
	UpdateDeliveryStatus(ctx context.Context, id string, statusCode, attempts int, status string, nextRetry *time.Time) error

	CreateAPIKey(ctx context.Context, key *models.APIKey) error
	GetAPIKeysByUserID(ctx context.Context, userID string) ([]models.APIKey, error)
	GetAPIKeyByPrefix(ctx context.Context, prefix string) (*models.APIKey, error)
	DeleteAPIKey(ctx context.Context, id, userID string) error
	TouchAPIKey(ctx context.Context, id string) error
}

type DeveloperUsecase interface {
	RegisterWebhook(ctx context.Context, userID string, input RegisterWebhookInput) (*models.Webhook, error)
	ListWebhooks(ctx context.Context, userID string) ([]models.Webhook, error)
	DeleteWebhook(ctx context.Context, id, userID string) error
	ListWebhookDeliveries(ctx context.Context, webhookID, userID string) ([]models.WebhookDelivery, error)

	CreateAPIKey(ctx context.Context, userID string, input CreateAPIKeyInput) (*APIKeyCreatedResponse, error)
	ListAPIKeys(ctx context.Context, userID string) ([]models.APIKey, error)
	DeleteAPIKey(ctx context.Context, id, userID string) error
	ValidateAPIKey(ctx context.Context, rawKey string) (string, error) // returns userID
}
