package repository

import (
	"context"
	"time"

	"promentor/internal/notification/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type PostgresNotificationRepository struct {
	db *gorm.DB
}

func NewPostgresNotificationRepository(db *gorm.DB) domain.NotificationRepository {
	return &PostgresNotificationRepository{db: db}
}

func (r *PostgresNotificationRepository) Create(ctx context.Context, n *domain.Notification) error {
	m := &models.Notification{
		ID:        n.ID,
		UserID:    n.UserID,
		Type:      n.Type,
		Title:     n.Title,
		Message:   n.Message,
		Data:      n.Data,
		IsRead:    n.IsRead,
		CreatedAt: n.CreatedAt,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	n.ID = m.ID
	n.CreatedAt = m.CreatedAt
	return nil
}

func (r *PostgresNotificationRepository) GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Notification, int64, error) {
	var dbNotifs []models.Notification
	var total int64

	q := r.db.WithContext(ctx).Model(&models.Notification{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&dbNotifs).Error; err != nil {
		return nil, 0, err
	}

	res := make([]*domain.Notification, len(dbNotifs))
	for i, n := range dbNotifs {
		res[i] = &domain.Notification{
			ID:        n.ID,
			UserID:    n.UserID,
			Type:      n.Type,
			Title:     n.Title,
			Message:   n.Message,
			Data:      n.Data,
			IsRead:    n.IsRead,
			CreatedAt: n.CreatedAt,
		}
	}
	return res, total, nil
}

func (r *PostgresNotificationRepository) MarkAsRead(ctx context.Context, id, userID string) error {
	return r.db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", id, userID).
		Update("is_read", true).Error
}

func (r *PostgresNotificationRepository) MarkAllAsRead(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Update("is_read", true).Error
}

func (r *PostgresNotificationRepository) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Count(&count).Error
	return count, err
}

func (r *PostgresNotificationRepository) SavePushSubscription(ctx context.Context, sub *domain.PushSubscription) error {
	m := &models.PushSubscription{
		UserID:    sub.UserID,
		Endpoint:  sub.Endpoint,
		P256dhKey: sub.P256dhKey,
		AuthKey:   sub.AuthKey,
		CreatedAt: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).
		Where(models.PushSubscription{Endpoint: sub.Endpoint}).
		FirstOrCreate(m).Error
}

func (r *PostgresNotificationRepository) DeletePushSubscription(ctx context.Context, userID, endpoint string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND endpoint = ?", userID, endpoint).
		Delete(&models.PushSubscription{}).Error
}

func (r *PostgresNotificationRepository) GetPushSubscriptions(ctx context.Context, userID string) ([]domain.PushSubscription, error) {
	var rows []models.PushSubscription
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.PushSubscription, len(rows))
	for i, r := range rows {
		res[i] = domain.PushSubscription{
			ID:        r.ID,
			UserID:    r.UserID,
			Endpoint:  r.Endpoint,
			P256dhKey: r.P256dhKey,
			AuthKey:   r.AuthKey,
			CreatedAt: r.CreatedAt,
		}
	}
	return res, nil
}
