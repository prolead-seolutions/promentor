package usecase

import (
	"context"
	"testing"

	"promentor/internal/notification/domain"
)

type mockNotifRepo struct {
	notifs []*domain.Notification
	pushes []domain.PushSubscription
}

func (m *mockNotifRepo) Create(ctx context.Context, n *domain.Notification) error {
	n.ID = "notif-1"
	m.notifs = append(m.notifs, n)
	return nil
}
func (m *mockNotifRepo) GetByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Notification, int64, error) {
	return m.notifs, int64(len(m.notifs)), nil
}
func (m *mockNotifRepo) MarkAsRead(ctx context.Context, id, userID string) error {
	for _, n := range m.notifs {
		if n.ID == id && n.UserID == userID {
			n.IsRead = true
		}
	}
	return nil
}
func (m *mockNotifRepo) MarkAllAsRead(ctx context.Context, userID string) error {
	for _, n := range m.notifs {
		if n.UserID == userID {
			n.IsRead = true
		}
	}
	return nil
}
func (m *mockNotifRepo) GetUnreadCount(ctx context.Context, userID string) (int64, error) {
	var count int64
	for _, n := range m.notifs {
		if n.UserID == userID && !n.IsRead {
			count++
		}
	}
	return count, nil
}
func (m *mockNotifRepo) SavePushSubscription(ctx context.Context, sub *domain.PushSubscription) error {
	sub.ID = "push-1"
	m.pushes = append(m.pushes, *sub)
	return nil
}
func (m *mockNotifRepo) DeletePushSubscription(ctx context.Context, userID, endpoint string) error {
	return nil
}
func (m *mockNotifRepo) GetPushSubscriptions(ctx context.Context, userID string) ([]domain.PushSubscription, error) {
	return m.pushes, nil
}

func TestNotificationSendAndRead(t *testing.T) {
	repo := &mockNotifRepo{}
	uc := NewNotificationUsecase(repo)

	n, err := uc.Send(context.Background(), "user-1", "session_booked", "Session Confirmed", "Your session is scheduled.", `{"session_id":"123"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if n.ID != "notif-1" || n.IsRead {
		t.Errorf("invalid notification state: %+v", n)
	}

	unread, _ := uc.GetUnreadCount(context.Background(), "user-1")
	if unread != 1 {
		t.Errorf("expected 1 unread notification, got %d", unread)
	}

	_ = uc.MarkAsRead(context.Background(), "notif-1", "user-1")
	unreadAfter, _ := uc.GetUnreadCount(context.Background(), "user-1")
	if unreadAfter != 0 {
		t.Errorf("expected 0 unread notifications after read, got %d", unreadAfter)
	}

	err = uc.SubscribePush(context.Background(), "user-1", &domain.SubscribePushRequest{
		Endpoint:  "https://push.example.com/123",
		P256dhKey: "key",
		AuthKey:   "auth",
	})
	if err != nil {
		t.Fatalf("unexpected push subscribe error: %v", err)
	}
}
