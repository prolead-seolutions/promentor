package cache

import (
	"context"
	"testing"
	"time"
)

func TestMemoryStore_BasicAndTTL(t *testing.T) {
	s := NewMemoryStore()
	ctx := context.Background()

	if err := s.Set(ctx, "k1", "v1", 100*time.Millisecond); err != nil {
		t.Fatalf("unexpected set error: %v", err)
	}
	v, ok := s.Get(ctx, "k1")
	if !ok || v != "v1" {
		t.Fatalf("expected v1, got %q (ok=%v)", v, ok)
	}

	time.Sleep(120 * time.Millisecond)
	if _, ok := s.Get(ctx, "k1"); ok {
		t.Fatalf("expected k1 to expire")
	}
}

func TestMemoryStore_IncrAndDeletePattern(t *testing.T) {
	s := NewMemoryStore()
	ctx := context.Background()

	n1, _ := s.IncrWithTTL(ctx, "rl:user1", time.Minute)
	n2, _ := s.IncrWithTTL(ctx, "rl:user1", time.Minute)
	if n1 != 1 || n2 != 2 {
		t.Fatalf("expected 1,2 got %d,%d", n1, n2)
	}

	_ = s.Set(ctx, "flag:a", "1", time.Minute)
	_ = s.Set(ctx, "flag:b", "1", time.Minute)
	_ = s.Set(ctx, "other:c", "1", time.Minute)

	deleted, _ := s.DeletePattern(ctx, "flag:*")
	if deleted != 2 {
		t.Fatalf("expected 2 deleted, got %d", deleted)
	}
	if _, ok := s.Get(ctx, "other:c"); !ok {
		t.Fatalf("other:c should not have been deleted")
	}
}

func TestMemoryStore_PubSub(t *testing.T) {
	s := NewMemoryStore()
	ctx := context.Background()

	received := make(chan string, 1)
	err := s.Subscribe(ctx, "test-channel", func(ch, msg string) {
		if ch == "test-channel" {
			received <- msg
		}
	})
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}

	if err := s.Publish(ctx, "test-channel", "payload-42"); err != nil {
		t.Fatalf("Publish failed: %v", err)
	}

	select {
	case msg := <-received:
		if msg != "payload-42" {
			t.Fatalf("expected payload-42, got %q", msg)
		}
	case <-time.After(500 * time.Millisecond):
		t.Fatalf("timed out waiting for pub/sub message")
	}
}
