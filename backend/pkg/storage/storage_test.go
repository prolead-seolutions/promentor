package storage

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"promentor/pkg/proleadfile"
)

func TestLocalStorage(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "promentor_storage_test_*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tempDir)

	store := NewLocalStorage(tempDir, "/uploads")

	ctx := context.Background()
	payload := "hello promentor blob storage"
	reader := strings.NewReader(payload)

	filename := "test_avatar.png"
	url, err := store.Save(ctx, filename, reader, "image/png")
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	expectedURL := "/uploads/test_avatar.png"
	if url != expectedURL {
		t.Errorf("expected URL %s, got %s", expectedURL, url)
	}

	// Verify file content on disk
	filePath := filepath.Join(tempDir, filename)
	data, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) != payload {
		t.Errorf("expected content %q, got %q", payload, string(data))
	}

	// Test GetURL
	if store.GetURL(ctx, filename) != expectedURL {
		t.Errorf("GetURL mismatch")
	}

	// Test Delete
	if err := store.Delete(ctx, filename); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := os.Stat(filePath); !os.IsNotExist(err) {
		t.Errorf("expected file to be deleted")
	}
}

func TestS3Storage(t *testing.T) {
	s3 := NewS3Storage("my-bucket", "https://s3.eu-west-1.amazonaws.com", "")
	ctx := context.Background()

	url, err := s3.Save(ctx, "receipt.pdf", bytes.NewReader([]byte("pdf")), "application/pdf")
	if err != nil {
		t.Fatalf("S3 Save failed: %v", err)
	}

	expected := "https://s3.eu-west-1.amazonaws.com/my-bucket/receipt.pdf"
	if url != expected {
		t.Errorf("expected S3 URL %s, got %s", expected, url)
	}
}

func TestProleadStorageFallbackPreservesPayload(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "promentor_prolead_fallback_*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tempDir)

	fallback := NewLocalStorage(tempDir, "/uploads")
	unreachableClient := proleadfile.NewClient("http://127.0.0.1:59998", "test-key", "default")
	store := NewProleadFileStorage(unreachableClient, fallback)

	payload := "fallback-payload-must-not-be-truncated"
	url, err := store.Save(context.Background(), "fallback.txt", strings.NewReader(payload), "text/plain")
	if err != nil {
		t.Fatalf("expected fallback save to succeed, got: %v", err)
	}
	if url != "/uploads/fallback.txt" {
		t.Fatalf("expected /uploads/fallback.txt, got %s", url)
	}

	data, err := os.ReadFile(filepath.Join(tempDir, "fallback.txt"))
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(data) != payload {
		t.Fatalf("expected fallback payload %q, got %q", payload, string(data))
	}
}
