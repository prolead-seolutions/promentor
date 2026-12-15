package proleadlogger

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func TestNewClientDoesNotEmbedDefaultSecret(t *testing.T) {
	c := NewClient(Config{})
	defer c.Close()

	if c.cfg.APIKey != "" {
		t.Fatalf("expected empty APIKey when unset, got %q", c.cfg.APIKey)
	}
}

func TestLoggerBatchFlush_MockServer(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "logger-unit-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		hits.Add(1)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer srv.Close()

	c := NewClient(Config{
		ServerURL:     srv.URL,
		APIKey:        "logger-unit-key",
		Service:       "promentor-test",
		BatchSize:     1,
		FlushInterval: 20 * time.Millisecond,
	})
	c.Log(&LogPayload{Level: "INFO", Message: "hello"})
	c.Close()

	if hits.Load() == 0 {
		t.Fatalf("expected logger to flush payload to server")
	}
}
