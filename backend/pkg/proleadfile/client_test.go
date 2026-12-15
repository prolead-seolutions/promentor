package proleadfile

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClientDoesNotEmbedDefaultSecret(t *testing.T) {
	c := NewClient("", "", "")
	if c.apiKey != "" {
		t.Fatalf("expected empty apiKey when unset, got %q", c.apiKey)
	}
}

func TestUploadFile_MockServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "unit-test-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodPost && r.URL.Path == "/v0/b/avatars/o" {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(UploadResponse{
				ID:          "obj-1",
				Bucket:      "avatars",
				Path:        "uploads/avatar.png",
				Size:        5,
				DownloadURL: "/v0/b/avatars/o/avatar.png",
			})
			return
		}
		http.NotFound(w, r)
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "unit-test-key", "avatars")
	res, err := c.UploadFile(context.Background(), "", "uploads/avatar.png", strings.NewReader("hello"), "image/png")
	if err != nil {
		t.Fatalf("UploadFile failed: %v", err)
	}
	if !strings.HasPrefix(res.DownloadURL, srv.URL) {
		t.Fatalf("expected resolved absolute DownloadURL, got %q", res.DownloadURL)
	}
}
