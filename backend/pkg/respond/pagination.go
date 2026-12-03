package respond

import (
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Cursor represents a decoded pagination cursor containing a timestamp and unique ID.
type Cursor struct {
	Timestamp time.Time
	ID        string
}

// EncodeCursor encodes a timestamp and ID into an opaque URL-safe base64 string.
func EncodeCursor(t time.Time, id string) string {
	raw := fmt.Sprintf("%d:%s", t.UnixNano(), id)
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// DecodeCursor parses an opaque URL-safe base64 cursor string into a Cursor struct.
func DecodeCursor(encoded string) (*Cursor, error) {
	if strings.TrimSpace(encoded) == "" {
		return nil, nil
	}

	decoded, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("invalid base64 cursor: %w", err)
	}

	parts := strings.SplitN(string(decoded), ":", 2)
	if len(parts) != 2 {
		return nil, fmt.Errorf("invalid cursor format")
	}

	nano, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid cursor timestamp: %w", err)
	}

	return &Cursor{
		Timestamp: time.Unix(0, nano),
		ID:        parts[1],
	}, nil
}

// CursorPaginatedResponse wraps items with cursor pagination metadata.
type CursorPaginatedResponse struct {
	Items      interface{} `json:"items"`
	NextCursor string      `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
	Limit      int         `json:"limit"`
}
