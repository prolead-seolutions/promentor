package sanitize

import (
	"testing"
)

func TestValidateUploadedFile(t *testing.T) {
	// Valid PNG magic bytes
	pngHeader := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D}
	mime, err := ValidateUploadedFile(pngHeader, 1024*1024)
	if err != nil || mime != "image/png" {
		t.Fatalf("expected valid image/png, got mime=%s err=%v", mime, err)
	}

	// Valid JPEG magic bytes
	jpegHeader := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01}
	mime, err = ValidateUploadedFile(jpegHeader, 1024*1024)
	if err != nil || mime != "image/jpeg" {
		t.Fatalf("expected valid image/jpeg, got mime=%s err=%v", mime, err)
	}

	// Disallowed shell script
	shScript := []byte("#!/bin/bash\necho 'hello'")
	_, err = ValidateUploadedFile(shScript, 1024*1024)
	if err == nil {
		t.Fatalf("expected error for bash script, got nil")
	}

	// Suspicious embedded script inside PNG
	badPng := append(pngHeader, []byte("<script>alert(1)</script>")...)
	_, err = ValidateUploadedFile(badPng, 1024*1024)
	if err != ErrSuspiciousContent {
		t.Fatalf("expected ErrSuspiciousContent, got %v", err)
	}
}
