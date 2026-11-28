package proleadfile

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"promentor/pkg/logger"
	"promentor/pkg/middleware"

	"go.uber.org/zap"
)

// UploadResponse represents the JSON returned by Prolead File / GoStore storage engine
type UploadResponse struct {
	ID            string `json:"id"`
	Bucket        string `json:"bucket"`
	Path          string `json:"path"`
	Name          string `json:"name"`
	Size          int64  `json:"size"`
	ContentType   string `json:"contentType"`
	MD5Hash       string `json:"md5Hash"`
	SHA256Hash    string `json:"sha256Hash"`
	DownloadToken string `json:"downloadToken"`
	DownloadURL   string `json:"downloadUrl"`
	IsPublic      bool   `json:"isPublic"`
}

// Client interacts with Prolead File (https://github.com/Neighbor-Services/prolead-file-source)
type Client struct {
	baseURL    string
	apiKey     string
	bucket     string
	httpClient *http.Client
}

var (
	defaultClient *Client
	once          sync.Once
)

// Default returns the process-wide Prolead File Client singleton
func Default() *Client {
	once.Do(func() {
		baseURL := os.Getenv("PROLEAD_FILE_URL")
		if baseURL == "" {
			baseURL = "http://localhost:8088"
		}
		apiKey := os.Getenv("PROLEAD_FILE_API_KEY")
		if apiKey == "" {
			apiKey = "gostore-master-secret-key"
		}
		bucket := os.Getenv("PROLEAD_FILE_BUCKET")
		if bucket == "" {
			bucket = "default"
		}

		defaultClient = NewClient(baseURL, apiKey, bucket)
	})
	return defaultClient
}

// NewClient instantiates a new Prolead File client
func NewClient(baseURL, apiKey, bucket string) *Client {
	if baseURL == "" {
		baseURL = "http://localhost:8088"
	}
	if bucket == "" {
		bucket = "default"
	}
	if apiKey == "" {
		apiKey = "gostore-master-secret-key"
	}

	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		bucket:  bucket,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) setOutgoingHeaders(req *http.Request) {
	if c.apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+c.apiKey)
		req.Header.Set("X-API-Key", c.apiKey)
	}
	ctx := req.Context()
	traceParent := middleware.TraceParentFromCtx(ctx)
	reqID := middleware.RequestIDFromCtx(ctx)
	if traceParent != "" {
		req.Header.Set("traceparent", traceParent)
	}
	if reqID != "" {
		req.Header.Set("X-Correlation-ID", reqID)
		req.Header.Set("X-Request-ID", reqID)
	}
}

// UploadFile streams any io.Reader directly into Prolead File Storage (CAS Deduplication & Token-based URLs)
func (c *Client) UploadFile(ctx context.Context, bucket, objectPath string, reader io.Reader, contentType string) (*UploadResponse, error) {
	if bucket == "" {
		bucket = c.bucket
	}
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	// Buffer multipart form payload
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)

	filename := filepath.Base(objectPath)
	part, err := writer.CreateFormFile("file", filename)
	if err != nil {
		return nil, fmt.Errorf("proleadfile: failed to create form file: %w", err)
	}

	if _, err := io.Copy(part, reader); err != nil {
		return nil, fmt.Errorf("proleadfile: failed to buffer file content: %w", err)
	}

	if err := writer.WriteField("path", objectPath); err != nil {
		return nil, fmt.Errorf("proleadfile: failed to write path field: %w", err)
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("proleadfile: failed to close multipart writer: %w", err)
	}

	// Prolead File upload endpoint: /v0/b/{bucket}/o
	endpoint := fmt.Sprintf("%s/v0/b/%s/o", c.baseURL, url.PathEscape(bucket))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, &body)
	if err != nil {
		return nil, fmt.Errorf("proleadfile: failed to create http request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	c.setOutgoingHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("proleadfile: upload request failed: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("proleadfile: failed to read response body: %w", err)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("proleadfile: upload returned status %d: %s", resp.StatusCode, string(respBody))
	}

	var res UploadResponse
	if err := json.Unmarshal(respBody, &res); err != nil {
		return nil, fmt.Errorf("proleadfile: failed to parse response JSON: %w", err)
	}

	// Resolve absolute Download URL if relative
	if strings.HasPrefix(res.DownloadURL, "/") {
		res.DownloadURL = fmt.Sprintf("%s%s", c.baseURL, res.DownloadURL)
	}

	logger.Log.Info("Prolead File: successfully stored object",
		zap.String("path", res.Path),
		zap.Int64("size", res.Size),
		zap.String("downloadUrl", res.DownloadURL),
	)

	return &res, nil
}

// DeleteFile removes an object from Prolead File
func (c *Client) DeleteFile(ctx context.Context, bucket, objectPath string) error {
	if bucket == "" {
		bucket = c.bucket
	}
	endpoint := fmt.Sprintf("%s/api/v1/b/%s/o/%s", c.baseURL, url.PathEscape(bucket), url.PathEscape(objectPath))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return err
	}
	c.setOutgoingHeaders(req)
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	return nil
}

// IsHealthy pings the Prolead File service
func (c *Client) IsHealthy(ctx context.Context) bool {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/", nil)
	if err != nil {
		return false
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode >= 200 && resp.StatusCode < 500
}
