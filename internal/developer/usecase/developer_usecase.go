package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"promentor/internal/developer/domain"
	"promentor/pkg/models"
)

type developerUsecase struct {
	repo domain.DeveloperRepository
}

func NewDeveloperUsecase(repo domain.DeveloperRepository) domain.DeveloperUsecase {
	return &developerUsecase{repo: repo}
}

func (u *developerUsecase) RegisterWebhook(ctx context.Context, userID string, input domain.RegisterWebhookInput) (*models.Webhook, error) {
	if input.URL == "" {
		return nil, errors.New("url is required")
	}

	secretBytes := make([]byte, 32)
	if _, err := rand.Read(secretBytes); err != nil {
		return nil, err
	}
	secretHex := hex.EncodeToString(secretBytes)

	eventsJSON, _ := json.Marshal(input.Events)
	wh := &models.Webhook{
		UserID:    userID,
		URL:       input.URL,
		Secret:    secretHex,
		Events:    string(eventsJSON),
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	if err := u.repo.RegisterWebhook(ctx, wh); err != nil {
		return nil, err
	}
	return wh, nil
}

func (u *developerUsecase) ListWebhooks(ctx context.Context, userID string) ([]models.Webhook, error) {
	return u.repo.GetWebhooksByUserID(ctx, userID)
}

func (u *developerUsecase) DeleteWebhook(ctx context.Context, id, userID string) error {
	return u.repo.DeleteWebhook(ctx, id, userID)
}

func (u *developerUsecase) ListWebhookDeliveries(ctx context.Context, webhookID, userID string) ([]models.WebhookDelivery, error) {
	wh, err := u.repo.GetWebhookByID(ctx, webhookID)
	if err != nil || wh.UserID != userID {
		return nil, errors.New("webhook not found")
	}
	return u.repo.GetWebhookDeliveries(ctx, webhookID)
}

func (u *developerUsecase) CreateAPIKey(ctx context.Context, userID string, input domain.CreateAPIKeyInput) (*domain.APIKeyCreatedResponse, error) {
	if input.Name == "" {
		return nil, errors.New("name is required")
	}

	rawBytes := make([]byte, 24)
	if _, err := rand.Read(rawBytes); err != nil {
		return nil, err
	}
	rawKey := "pm_live_" + hex.EncodeToString(rawBytes)
	prefix := rawKey[:12]

	hash, err := bcrypt.GenerateFromPassword([]byte(rawKey), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	scopesJSON, _ := json.Marshal(input.Scopes)
	var expiresAt *time.Time
	if input.ExpiresIn > 0 {
		t := time.Now().UTC().AddDate(0, 0, input.ExpiresIn)
		expiresAt = &t
	}

	key := &models.APIKey{
		UserID:    userID,
		Name:      input.Name,
		KeyHash:   string(hash),
		KeyPrefix: prefix,
		Scopes:    string(scopesJSON),
		ExpiresAt: expiresAt,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
	}

	if err := u.repo.CreateAPIKey(ctx, key); err != nil {
		return nil, err
	}

	return &domain.APIKeyCreatedResponse{
		ID:        key.ID,
		Name:      key.Name,
		KeyPrefix: prefix,
		RawKey:    rawKey,
		Scopes:    string(scopesJSON),
		CreatedAt: key.CreatedAt,
	}, nil
}

func (u *developerUsecase) ListAPIKeys(ctx context.Context, userID string) ([]models.APIKey, error) {
	return u.repo.GetAPIKeysByUserID(ctx, userID)
}

func (u *developerUsecase) DeleteAPIKey(ctx context.Context, id, userID string) error {
	return u.repo.DeleteAPIKey(ctx, id, userID)
}

func (u *developerUsecase) ValidateAPIKey(ctx context.Context, rawKey string) (string, error) {
	if !strings.HasPrefix(rawKey, "pm_live_") || len(rawKey) < 16 {
		return "", errors.New("invalid API key format")
	}

	prefix := rawKey[:12]
	key, err := u.repo.GetAPIKeyByPrefix(ctx, prefix)
	if err != nil || key == nil || !key.IsActive {
		return "", errors.New("invalid or inactive API key")
	}

	if key.ExpiresAt != nil && key.ExpiresAt.Before(time.Now().UTC()) {
		return "", errors.New("API key has expired")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(key.KeyHash), []byte(rawKey)); err != nil {
		return "", errors.New("invalid API key")
	}

	_ = u.repo.TouchAPIKey(ctx, key.ID)
	return key.UserID, nil
}

func HashSHA256(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])
}
