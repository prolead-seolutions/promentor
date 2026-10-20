package repository

import (
	"context"
	"time"

	"gorm.io/gorm"

	"promentor/internal/developer/domain"
	"promentor/pkg/models"
)

type postgresDeveloperRepo struct {
	db *gorm.DB
}

func NewPostgresDeveloperRepo(db *gorm.DB) domain.DeveloperRepository {
	return &postgresDeveloperRepo{db: db}
}

func (r *postgresDeveloperRepo) RegisterWebhook(ctx context.Context, wh *models.Webhook) error {
	return r.db.WithContext(ctx).Create(wh).Error
}

func (r *postgresDeveloperRepo) GetWebhooksByUserID(ctx context.Context, userID string) ([]models.Webhook, error) {
	var list []models.Webhook
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&list).Error
	return list, err
}

func (r *postgresDeveloperRepo) GetWebhookByID(ctx context.Context, id string) (*models.Webhook, error) {
	var wh models.Webhook
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&wh).Error
	if err != nil {
		return nil, err
	}
	return &wh, nil
}

func (r *postgresDeveloperRepo) DeleteWebhook(ctx context.Context, id, userID string) error {
	return r.db.WithContext(ctx).Where("id = ? AND user_id = ?", id, userID).Delete(&models.Webhook{}).Error
}

func (r *postgresDeveloperRepo) CreateWebhookDelivery(ctx context.Context, delivery *models.WebhookDelivery) error {
	return r.db.WithContext(ctx).Create(delivery).Error
}

func (r *postgresDeveloperRepo) GetWebhookDeliveries(ctx context.Context, webhookID string) ([]models.WebhookDelivery, error) {
	var list []models.WebhookDelivery
	err := r.db.WithContext(ctx).Where("webhook_id = ?", webhookID).
		Order("created_at DESC").Limit(50).Find(&list).Error
	return list, err
}

func (r *postgresDeveloperRepo) GetPendingDeliveries(ctx context.Context, limit int) ([]models.WebhookDelivery, error) {
	var list []models.WebhookDelivery
	now := time.Now().UTC()
	err := r.db.WithContext(ctx).
		Where("status = 'pending' AND (next_retry_at IS NULL OR next_retry_at <= ?)", now).
		Order("created_at ASC").Limit(limit).Find(&list).Error
	return list, err
}

func (r *postgresDeveloperRepo) UpdateDeliveryStatus(ctx context.Context, id string, statusCode, attempts int, status string, nextRetry *time.Time) error {
	return r.db.WithContext(ctx).Model(&models.WebhookDelivery{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status_code":   statusCode,
			"attempts":      attempts,
			"status":        status,
			"next_retry_at": nextRetry,
			"updated_at":    time.Now().UTC(),
		}).Error
}

func (r *postgresDeveloperRepo) CreateAPIKey(ctx context.Context, key *models.APIKey) error {
	return r.db.WithContext(ctx).Create(key).Error
}

func (r *postgresDeveloperRepo) GetAPIKeysByUserID(ctx context.Context, userID string) ([]models.APIKey, error) {
	var list []models.APIKey
	err := r.db.WithContext(ctx).Where("user_id = ? AND is_active = true", userID).Find(&list).Error
	return list, err
}

func (r *postgresDeveloperRepo) GetAPIKeyByPrefix(ctx context.Context, prefix string) (*models.APIKey, error) {
	var key models.APIKey
	err := r.db.WithContext(ctx).Where("key_prefix = ? AND is_active = true", prefix).First(&key).Error
	if err != nil {
		return nil, err
	}
	return &key, nil
}

func (r *postgresDeveloperRepo) DeleteAPIKey(ctx context.Context, id, userID string) error {
	return r.db.WithContext(ctx).Model(&models.APIKey{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("is_active", false).Error
}

func (r *postgresDeveloperRepo) TouchAPIKey(ctx context.Context, id string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.APIKey{}).
		Where("id = ?", id).
		Update("last_used_at", &now).Error
}
