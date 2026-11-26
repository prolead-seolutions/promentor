package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"promentor/internal/notification/domain"
	"promentor/pkg/config"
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

	// Best-effort asynchronous Web Push dispatch when VAPID / push relay is configured
	if config.Get("VAPID_PUBLIC_KEY", "") != "" || config.Get("PUSH_RELAY_URL", "") != "" {
		go u.dispatchPush(userID, n)
	}
	return n, nil
}

func (u *NotificationUsecase) dispatchPush(userID string, n *domain.Notification) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	subs, err := u.notifRepo.GetPushSubscriptions(ctx, userID)
	if err != nil || len(subs) == 0 {
		return
	}

	payload, err := json.Marshal(map[string]interface{}{
		"title": n.Title,
		"body":  n.Message,
		"type":  n.Type,
		"data":  n.Data,
	})
	if err != nil {
		return
	}

	relayURL := config.Get("PUSH_RELAY_URL", "")
	client := &http.Client{Timeout: 4 * time.Second}
	for _, sub := range subs {
		target := sub.Endpoint
		body := payload
		if relayURL != "" {
			target = relayURL
			if wrapped, mErr := json.Marshal(map[string]interface{}{
				"endpoint": sub.Endpoint,
				"p256dh":   sub.P256dhKey,
				"auth":     sub.AuthKey,
				"payload":  json.RawMessage(payload),
			}); mErr == nil {
				body = wrapped
			}
		}
		req, rErr := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(body))
		if rErr != nil {
			continue
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("TTL", "3600")
		resp, doErr := client.Do(req)
		if doErr != nil {
			continue
		}
		resp.Body.Close()
		// Clean up expired/unsubscribed push endpoints per RFC 8030
		if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
			_ = u.notifRepo.DeletePushSubscription(ctx, userID, sub.Endpoint)
		}
	}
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
