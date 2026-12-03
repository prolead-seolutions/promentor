package db

import (
	"testing"
	"time"
)

func TestCursorEncodingAndDecoding(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Nanosecond)
	id := "audit-log-uuid-12345"

	encoded := EncodeCursor(now, id)
	if encoded == "" {
		t.Fatalf("expected non-empty encoded cursor")
	}

	decoded, err := DecodeCursor(encoded)
	if err != nil {
		t.Fatalf("DecodeCursor failed: %v", err)
	}

	if decoded.ID != id {
		t.Errorf("expected ID %s, got %s", id, decoded.ID)
	}

	if decoded.CreatedAt.UnixNano() != now.UnixNano() {
		t.Errorf("expected timestamp %d, got %d", now.UnixNano(), decoded.CreatedAt.UnixNano())
	}

	// Test nil on empty string
	empty, err := DecodeCursor("")
	if err != nil || empty != nil {
		t.Errorf("expected nil for empty cursor string")
	}

	// Test error on invalid base64
	_, err = DecodeCursor("!@#$%^&*()")
	if err == nil {
		t.Errorf("expected error for invalid cursor base64")
	}
}
