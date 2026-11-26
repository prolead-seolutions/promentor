package db

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// Cursor encodes a composite timestamp and unique ID for keyset pagination.
type Cursor struct {
	CreatedAt time.Time
	ID        string
}

// EncodeCursor produces a URL-safe Base64 representation of a timestamp and ID.
func EncodeCursor(t time.Time, id string) string {
	raw := fmt.Sprintf("%d:%s", t.UnixNano(), id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor decodes a URL-safe Base64 string into a Cursor.
func DecodeCursor(s string) (*Cursor, error) {
	if s == "" {
		return nil, nil
	}
	data, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	parts := strings.SplitN(string(data), ":", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid cursor format")
	}
	nanos, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return nil, err
	}
	return &Cursor{
		CreatedAt: time.Unix(0, nanos),
		ID:        parts[1],
	}, nil
}

// ApplyKeyset applies efficient O(1) index-seek cursor pagination to a GORM query.
// It fetches limit + 1 records to determine if a subsequent page exists.
func ApplyKeyset(tx *gorm.DB, cursor *Cursor, limit int) *gorm.DB {
	if limit <= 0 || limit > 100 {
		limit = 25
	}
	if cursor != nil {
		tx = tx.Where("(created_at, id) < (?, ?)", cursor.CreatedAt, cursor.ID)
	}
	return tx.Order("created_at DESC, id DESC").Limit(limit + 1)
}
