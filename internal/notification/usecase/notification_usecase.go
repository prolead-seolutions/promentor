package usecase

import (
	"context"
	"errors"
	"time"

	"promentor/internal/notification/domain"
)

type NotificationUsecase struct {
	notifRepo domain.NotificationRepository
}

func NewNotificationUsecase(repo domain.NotificationRepository) domain.NotificationUsecase {
	return &NotificationUsecase{notifRepo: repo}
}

func (u *NotificationUsecase) Send(ctx context.Context, userID, notifType, title, message, data string) (*domain.Notification, error) {
	if userID == "" {
		return nil, errors.New("user_id is required")
	}
	if title == "" || message == "" {
		return nil, errors.New("title and message are required")
	}

	n := &domain.Notification{
		UserID:    userID,
		Type:      notifType,
		Title:     title,
		Message:   message,
		Data:      data,
		IsRead:    false,
		CreatedAt: time.Now().UTC(),
	}

	if err := u.notifRepo.Create(ctx, n); err != nil {
		return nil, err
	}
	return n, nil
}

func (u *NotificationUsecase) GetUserNotifications(ctx context.Context, userID string, limit, offset int) ([]*domain.Notification, int64, error) {
	return u.notifRepo.GetByUserID(ctx, userID, limit, offset)
}

func (u *NotificationUsecase) MarkAsRead(ctx context.Context, id, userID string) error {
	return u.notifRepo.MarkAsRead(ctx, id, userID)
}

func (u *NotificationUsecase) MarkAllAsRead(ctx context.Context, userID string) error {
	return u.notifRepo.MarkAllAsRead(ctx, userID)
}

func (u *NotificationUsecase) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	return u.notifRepo.GetUnreadCount(ctx, userID)
}

func (u *NotificationUsecase) SubscribePush(ctx context.Context, userID string, req *domain.SubscribePushRequest) error {
	if req.Endpoint == "" || req.P256dhKey == "" || req.AuthKey == "" {
		return errors.New("endpoint, p256dh_key, and auth_key are required")
	}
	sub := &domain.PushSubscription{
		UserID:    userID,
		Endpoint:  req.Endpoint,
		P256dhKey: req.P256dhKey,
		AuthKey:   req.AuthKey,
	}
	return u.notifRepo.SavePushSubscription(ctx, sub)
}

func (u *NotificationUsecase) UnsubscribePush(ctx context.Context, userID, endpoint string) error {
	return u.notifRepo.DeletePushSubscription(ctx, userID, endpoint)
}
