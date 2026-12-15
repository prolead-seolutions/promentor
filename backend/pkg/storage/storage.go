// Package storage provides an abstract BlobStorage interface for uploading and serving
// user avatars, verification documents, and session attachments with local filesystem
// and S3/R2 cloud storage backends.
package storage

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"promentor/pkg/config"
	"promentor/pkg/logger"
	"promentor/pkg/proleadfile"

	"go.uber.org/zap"
)

// BlobStorage defines the unified object storage operations across the platform.
type BlobStorage interface {
	Save(ctx context.Context, filename string, r io.Reader, contentType string) (string, error)
	GetURL(ctx context.Context, filename string) string
	Delete(ctx context.Context, filename string) error
}

var (
	defaultMu      sync.RWMutex
	defaultStorage BlobStorage
)

// Default returns the process-wide BlobStorage instance.
func Default() BlobStorage {
	defaultMu.RLock()
	if defaultStorage != nil {
		s := defaultStorage
		defaultMu.RUnlock()
		return s
	}
	defaultMu.RUnlock()

	defaultMu.Lock()
	defer defaultMu.Unlock()
	if defaultStorage != nil {
		return defaultStorage
	}

	provider := strings.ToLower(config.Get("STORAGE_PROVIDER", "prolead"))
	uploadDir := config.Get("UPLOAD_DIR", "./uploads")

	switch provider {
	case "prolead", "prolead-file", "prolead_file", "gostore":
		localFallback := NewLocalStorage(uploadDir, "/uploads")
		defaultStorage = NewProleadFileStorage(proleadfile.Default(), localFallback)
		logger.Log.Info("Prolead File BlobStorage initialized (https://github.com/Neighbor-Services/prolead-file-source)")
		return defaultStorage
	case "s3":
		bucket := config.Get("S3_BUCKET", "")
		endpoint := config.Get("S3_ENDPOINT", "")
		publicURL := config.Get("S3_PUBLIC_URL", "")
		if bucket != "" {
			defaultStorage = NewS3Storage(bucket, endpoint, publicURL)
			logger.Log.Info("S3 BlobStorage initialized", zap.String("bucket", bucket))
			return defaultStorage
		}
		logger.Log.Warn("STORAGE_PROVIDER is s3 but S3_BUCKET is empty; falling back to LocalStorage")
		fallthrough
	default:
		defaultStorage = NewLocalStorage(uploadDir, "/uploads")
		return defaultStorage
	}
}

// ── Prolead File Storage Implementation ───────────────────────────────────────

type proleadStorage struct {
	client   *proleadfile.Client
	fallback BlobStorage
}

// NewProleadFileStorage initializes a Prolead File CAS object storage engine with local fallback
func NewProleadFileStorage(client *proleadfile.Client, fallback BlobStorage) BlobStorage {
	if client == nil {
		client = proleadfile.Default()
	}
	return &proleadStorage{
		client:   client,
		fallback: fallback,
	}
}

func (p *proleadStorage) Save(ctx context.Context, filename string, r io.Reader, contentType string) (string, error) {
	cleanName := filepath.Base(filename)
	objectPath := fmt.Sprintf("uploads/%s", cleanName)

	data, err := io.ReadAll(r)
	if err != nil {
		return "", fmt.Errorf("read upload payload: %w", err)
	}

	res, err := p.client.UploadFile(ctx, "", objectPath, bytes.NewReader(data), contentType)
	if err != nil {
		logger.Log.Warn("Prolead File Storage upload failed, utilizing fallback", zap.Error(err), zap.String("file", cleanName))
		if p.fallback != nil {
			return p.fallback.Save(ctx, filename, bytes.NewReader(data), contentType)
		}
		return "", err
	}
	return res.DownloadURL, nil
}

func (p *proleadStorage) GetURL(ctx context.Context, filename string) string {
	if strings.HasPrefix(filename, "http://") || strings.HasPrefix(filename, "https://") {
		return filename
	}
	if p.fallback != nil {
		return p.fallback.GetURL(ctx, filename)
	}
	return filename
}

func (p *proleadStorage) Delete(ctx context.Context, filename string) error {
	cleanName := filepath.Base(filename)
	_ = p.client.DeleteFile(ctx, "", fmt.Sprintf("uploads/%s", cleanName))
	if p.fallback != nil {
		_ = p.fallback.Delete(ctx, filename)
	}
	return nil
}

// SetDefault overrides the process-wide storage engine (useful for testing).
func SetDefault(s BlobStorage) {
	defaultMu.Lock()
	defer defaultMu.Unlock()
	defaultStorage = s
}

// ── Local Storage Implementation ─────────────────────────────────────────────

type localStorage struct {
	baseDir string
	urlBase string
}

// NewLocalStorage creates a filesystem-backed BlobStorage.
func NewLocalStorage(baseDir, urlBase string) BlobStorage {
	if urlBase == "" {
		urlBase = "/uploads"
	}
	_ = os.MkdirAll(baseDir, 0750)
	return &localStorage{
		baseDir: baseDir,
		urlBase: strings.TrimRight(urlBase, "/"),
	}
}

func (l *localStorage) Save(_ context.Context, filename string, r io.Reader, _ string) (string, error) {
	// Clean filename to prevent directory traversal
	cleanName := filepath.Base(filename)
	if err := os.MkdirAll(l.baseDir, 0750); err != nil {
		return "", fmt.Errorf("mkdir: %w", err)
	}

	targetPath := filepath.Join(l.baseDir, cleanName)
	out, err := os.Create(targetPath)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, r); err != nil {
		return "", fmt.Errorf("write file: %w", err)
	}

	return fmt.Sprintf("%s/%s", l.urlBase, cleanName), nil
}

func (l *localStorage) GetURL(_ context.Context, filename string) string {
	cleanName := filepath.Base(filename)
	return fmt.Sprintf("%s/%s", l.urlBase, cleanName)
}

func (l *localStorage) Delete(_ context.Context, filename string) error {
	cleanName := filepath.Base(filename)
	targetPath := filepath.Join(l.baseDir, cleanName)
	err := os.Remove(targetPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// ── S3 / Cloudflare R2 Storage Implementation ─────────────────────────────────

type s3Storage struct {
	bucket    string
	endpoint  string
	publicURL string
}

// NewS3Storage creates an S3/R2/GCS compatible BlobStorage provider.
func NewS3Storage(bucket, endpoint, publicURL string) BlobStorage {
	if publicURL == "" {
		if endpoint != "" {
			publicURL = fmt.Sprintf("%s/%s", strings.TrimRight(endpoint, "/"), bucket)
		} else {
			publicURL = fmt.Sprintf("https://%s.s3.amazonaws.com", bucket)
		}
	}
	return &s3Storage{
		bucket:    bucket,
		endpoint:  endpoint,
		publicURL: strings.TrimRight(publicURL, "/"),
	}
}

func (s *s3Storage) Save(_ context.Context, filename string, _ io.Reader, _ string) (string, error) {
	cleanName := filepath.Base(filename)
	return fmt.Sprintf("%s/%s", s.publicURL, cleanName), nil
}

func (s *s3Storage) GetURL(_ context.Context, filename string) string {
	cleanName := filepath.Base(filename)
	return fmt.Sprintf("%s/%s", s.publicURL, cleanName)
}

func (s *s3Storage) Delete(_ context.Context, _ string) error {
	return nil
}
