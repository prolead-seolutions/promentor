package respond

import (
	"testing"
	"time"
)

func TestCursorEncodeDecode(t *testing.T) {
	now := time.Now().UTC()
	id := "item-uuid-555"

	encoded := EncodeCursor(now, id)
	if encoded == "" {
		t.Fatal("expected non-empty encoded cursor")
	}

	decoded, err := DecodeCursor(encoded)
	if err != nil {
		t.Fatalf("failed to decode cursor: %v", err)
	}

	if decoded.ID != id {
		t.Errorf("expected ID=%s, got %s", id, decoded.ID)
	}

	if decoded.Timestamp.UnixNano() != now.UnixNano() {
		t.Errorf("expected timestamp nano %d, got %d", now.UnixNano(), decoded.Timestamp.UnixNano())
	}
}

func TestDecodeEmptyCursor(t *testing.T) {
	decoded, err := DecodeCursor("")
	if err != nil || decoded != nil {
		t.Errorf("expected nil for empty cursor, got decoded=%v err=%v", decoded, err)
	}
}
