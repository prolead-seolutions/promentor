package sanitize

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
)

var (
	ErrInvalidFileType  = errors.New("unsupported or disallowed file type")
	ErrFileTooLarge     = errors.New("file size exceeds allowable limit")
	ErrSuspiciousContent = errors.New("suspicious or potentially malicious file content detected")
)

var allowedMIMETypes = map[string]bool{
	"image/jpeg":      true,
	"image/png":       true,
	"image/webp":      true,
	"image/gif":       true,
	"application/pdf": true,
}

// ValidateUploadedFile sniffs the initial 512 bytes of a file to determine its true MIME type
// by magic bytes, preventing extension spoofing and polyglot executable uploads.
func ValidateUploadedFile(data []byte, maxBytes int64) (string, error) {
	if int64(len(data)) > maxBytes {
		return "", ErrFileTooLarge
	}

	if len(data) < 4 {
		return "", ErrInvalidFileType
	}

	// Sniff magic bytes using standard http.DetectContentType
	sniffLength := 512
	if len(data) < sniffLength {
		sniffLength = len(data)
	}
	mimeType := http.DetectContentType(data[:sniffLength])

	// Strip parameters like charset
	if idx := strings.Index(mimeType, ";"); idx != -1 {
		mimeType = strings.TrimSpace(mimeType[:idx])
	}

	if !allowedMIMETypes[mimeType] {
		return "", ErrInvalidFileType
	}

	// Double-check for embedded PHP / script tags inside image/document headers
	lowerData := bytes.ToLower(data[:sniffLength])
	if bytes.Contains(lowerData, []byte("<?php")) ||
		bytes.Contains(lowerData, []byte("<script")) ||
		bytes.Contains(lowerData, []byte("eval(")) {
		return "", ErrSuspiciousContent
	}

	return mimeType, nil
}
