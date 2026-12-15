package proleadlogger

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap/zapcore"
)

// Level represents log severity matching Prolead Logger schema
type Level string

const (
	LevelTrace Level = "TRACE"
	LevelDebug Level = "DEBUG"
	LevelInfo  Level = "INFO"
	LevelWarn  Level = "WARN"
	LevelError Level = "ERROR"
	LevelFatal Level = "FATAL"
)

// HTTPMetadata contains HTTP request context
type HTTPMetadata struct {
	Method     string `json:"method,omitempty"`
	Path       string `json:"path,omitempty"`
	StatusCode int    `json:"status_code,omitempty"`
	DurationMs int64  `json:"duration_ms,omitempty"`
	ClientIP   string `json:"client_ip,omitempty"`
	UserAgent  string `json:"user_agent,omitempty"`
}

// LogPayload represents a single structured log entry for Prolead Logger
type LogPayload struct {
	AppID       string                 `json:"app_id,omitempty"`
	Timestamp   *time.Time             `json:"timestamp,omitempty"`
	Level       string                 `json:"level"`
	Service     string                 `json:"service,omitempty"`
	Environment string                 `json:"environment,omitempty"`
	Message     string                 `json:"message"`
	TraceID     string                 `json:"trace_id,omitempty"`
	SpanID      string                 `json:"span_id,omitempty"`
	HTTP        *HTTPMetadata          `json:"http,omitempty"`
	Context     map[string]interface{} `json:"context,omitempty"`
	StackTrace  string                 `json:"stack_trace,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
}

// Config defines SDK options
type Config struct {
	ServerURL     string        // Default: "http://localhost:8090"
	APIKey        string        // Optional API key
	Service       string        // e.g. "promentor"
	Environment   string        // e.g. "development"
	BatchSize     int           // Default: 25
	FlushInterval time.Duration // Default: 1 second
	HTTPClient    *http.Client
}

// Client handles background batching and sending to Prolead Logger
type Client struct {
	cfg        Config
	bufferCh   chan *LogPayload
	wg         sync.WaitGroup
	ctx        context.Context
	cancel     context.CancelFunc
	httpClient *http.Client
}

var (
	defaultClient *Client
	once          sync.Once
)

// Default returns the singleton Prolead Logger client instance
func Default() *Client {
	once.Do(func() {
		serverURL := os.Getenv("PROLEAD_LOGGER_URL")
		if serverURL == "" {
			serverURL = "http://localhost:8090"
		}
		service := os.Getenv("PROLEAD_LOGGER_SERVICE")
		if service == "" {
			service = "promentor"
		}
		apiKey := os.Getenv("PROLEAD_LOGGER_API_KEY")
		env := os.Getenv("APP_ENV")
		if env == "" {
			env = "development"
		}

		defaultClient = NewClient(Config{
			ServerURL:     serverURL,
			APIKey:        apiKey,
			Service:       service,
			Environment:   env,
			BatchSize:     25,
			FlushInterval: 1 * time.Second,
		})
	})
	return defaultClient
}

// NewClient initializes a new Prolead Logger client
func NewClient(cfg Config) *Client {
	if cfg.ServerURL == "" {
		cfg.ServerURL = "http://localhost:8090"
	}
	if cfg.Service == "" {
		cfg.Service = "promentor"
	}
	if cfg.Environment == "" {
		cfg.Environment = "development"
	}
	if cfg.BatchSize <= 0 {
		cfg.BatchSize = 25
	}
	if cfg.FlushInterval <= 0 {
		cfg.FlushInterval = 1 * time.Second
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{Timeout: 3 * time.Second}
	}

	ctx, cancel := context.WithCancel(context.Background())
	c := &Client{
		cfg:        cfg,
		bufferCh:   make(chan *LogPayload, 5000),
		ctx:        ctx,
		cancel:     cancel,
		httpClient: cfg.HTTPClient,
	}

	c.wg.Add(1)
	go c.batchFlusher()
	return c
}

// Log queues a log payload asynchronously without blocking the caller
func (c *Client) Log(payload *LogPayload) {
	if payload == nil {
		return
	}
	if payload.Service == "" {
		payload.Service = c.cfg.Service
	}
	if payload.Environment == "" {
		payload.Environment = c.cfg.Environment
	}
	if payload.Timestamp == nil {
		now := time.Now().UTC()
		payload.Timestamp = &now
	}

	select {
	case c.bufferCh <- payload:
	default:
		// Drop log if buffer is saturated during extreme spikes to protect host application
	}
}

// Info logs an informational message
func (c *Client) Info(msg string, ctxData map[string]interface{}) {
	c.Log(&LogPayload{Level: string(LevelInfo), Message: msg, Context: ctxData})
}

// Warn logs a warning message
func (c *Client) Warn(msg string, ctxData map[string]interface{}) {
	c.Log(&LogPayload{Level: string(LevelWarn), Message: msg, Context: ctxData})
}

// Error logs an error message
func (c *Client) Error(msg string, stackTrace string, ctxData map[string]interface{}) {
	c.Log(&LogPayload{Level: string(LevelError), Message: msg, StackTrace: stackTrace, Context: ctxData})
}

// Close flushes remaining logs and cleanly stops workers
func (c *Client) Close() {
	if c.cancel != nil {
		c.cancel()
		c.wg.Wait()
	}
}

func (c *Client) batchFlusher() {
	defer c.wg.Done()
	ticker := time.NewTicker(c.cfg.FlushInterval)
	defer ticker.Stop()

	batch := make([]*LogPayload, 0, c.cfg.BatchSize)

	flush := func(syncSend bool) {
		if len(batch) == 0 {
			return
		}
		toSend := make([]*LogPayload, len(batch))
		copy(toSend, batch)
		batch = batch[:0]
		if syncSend {
			c.sendBatch(toSend)
			return
		}
		c.wg.Add(1)
		go func(items []*LogPayload) {
			defer c.wg.Done()
			c.sendBatch(items)
		}(toSend)
	}

	for {
		select {
		case <-c.ctx.Done():
			for {
				select {
				case item := <-c.bufferCh:
					batch = append(batch, item)
					if len(batch) >= c.cfg.BatchSize {
						flush(true)
					}
				default:
					flush(true)
					return
				}
			}
		case item := <-c.bufferCh:
			batch = append(batch, item)
			if len(batch) >= c.cfg.BatchSize {
				flush(false)
			}
		case <-ticker.C:
			flush(false)
		}
	}
}

func (c *Client) sendBatch(batch []*LogPayload) {
	data, err := json.Marshal(batch)
	if err != nil {
		return
	}

	endpoint := fmt.Sprintf("%s/api/v1/ingest", strings.TrimRight(c.cfg.ServerURL, "/"))
	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return
	}

	req.Header.Set("Content-Type", "application/json")
	if c.cfg.APIKey != "" {
		req.Header.Set("X-API-Key", c.cfg.APIKey)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
}

type statusWriter struct {
	http.ResponseWriter
	statusCode int
}

func (w *statusWriter) WriteHeader(status int) {
	w.statusCode = status
	w.ResponseWriter.WriteHeader(status)
}

// Middleware returns an HTTP middleware that logs all requests into Prolead Logger
func Middleware(serviceName ...string) func(http.Handler) http.Handler {
	svc := "promentor"
	if len(serviceName) > 0 && serviceName[0] != "" {
		svc = serviceName[0]
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			sw := &statusWriter{ResponseWriter: w, statusCode: http.StatusOK}

			traceID := r.Header.Get("X-Trace-ID")
			if traceID == "" {
				traceID = r.Header.Get("traceparent")
			}

			next.ServeHTTP(sw, r)

			// Skip noisy polling healthcheck calls
			if r.URL.Path == "/health" || r.URL.Path == "/favicon.ico" {
				return
			}

			duration := time.Since(start).Milliseconds()
			lvl := LevelInfo
			if sw.statusCode >= 500 {
				lvl = LevelError
			} else if sw.statusCode >= 400 {
				lvl = LevelWarn
			}

			client := Default()
			client.Log(&LogPayload{
				Service: svc,
				Level:   string(lvl),
				Message: fmt.Sprintf("[%s] %s %s -> %d (%dms)", svc, r.Method, r.URL.Path, sw.statusCode, duration),
				TraceID: traceID,
				HTTP: &HTTPMetadata{
					Method:     r.Method,
					Path:       r.URL.Path,
					StatusCode: sw.statusCode,
					DurationMs: duration,
					ClientIP:   r.RemoteAddr,
					UserAgent:  r.UserAgent(),
				},
				Context: map[string]interface{}{
					"request_id": r.Header.Get("X-Request-Id"),
				},
			})
		})
	}
}

// zapCore implements zapcore.Core for Prolead Logger
type zapCore struct {
	client *Client
	level  zapcore.LevelEnabler
	enc    zapcore.Encoder
	fields []zapcore.Field
}

// NewZapCore returns a zapcore.Core that streams Zap logs to Prolead Logger
func NewZapCore(client *Client, minLevel zapcore.Level) zapcore.Core {
	if client == nil {
		client = Default()
	}
	encCfg := zapcore.EncoderConfig{
		MessageKey:     "msg",
		LevelKey:       "level",
		TimeKey:        "ts",
		NameKey:        "logger",
		CallerKey:      "caller",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeTime:     zapcore.ISO8601TimeEncoder,
		EncodeDuration: zapcore.StringDurationEncoder,
		EncodeCaller:   zapcore.ShortCallerEncoder,
	}
	return &zapCore{
		client: client,
		level:  minLevel,
		enc:    zapcore.NewJSONEncoder(encCfg),
	}
}

func (z *zapCore) Enabled(lvl zapcore.Level) bool {
	return z.level.Enabled(lvl)
}

func (z *zapCore) With(fields []zapcore.Field) zapcore.Core {
	clone := *z
	clone.fields = append(clone.fields, fields...)
	return &clone
}

func (z *zapCore) Check(entry zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	if z.Enabled(entry.Level) {
		return ce.AddCore(entry, z)
	}
	return ce
}

func (z *zapCore) Write(entry zapcore.Entry, fields []zapcore.Field) error {
	var lvl Level
	switch entry.Level {
	case zapcore.FatalLevel, zapcore.PanicLevel, zapcore.DPanicLevel:
		lvl = LevelFatal
	case zapcore.ErrorLevel:
		lvl = LevelError
	case zapcore.WarnLevel:
		lvl = LevelWarn
	case zapcore.InfoLevel:
		lvl = LevelInfo
	default:
		lvl = LevelDebug
	}

	ctx := make(map[string]interface{})
	allFields := append(z.fields, fields...)
	for _, f := range allFields {
		switch f.Type {
		case zapcore.StringType:
			ctx[f.Key] = f.String
		case zapcore.Int64Type, zapcore.Int32Type, zapcore.Int16Type, zapcore.Int8Type:
			ctx[f.Key] = f.Integer
		case zapcore.BoolType:
			ctx[f.Key] = f.Integer == 1
		default:
			if f.Interface != nil {
				ctx[f.Key] = f.Interface
			}
		}
	}

	ts := entry.Time.UTC()
	z.client.Log(&LogPayload{
		Timestamp:  &ts,
		Level:      string(lvl),
		Message:    entry.Message,
		StackTrace: entry.Stack,
		Context:    ctx,
	})
	return nil
}

func (z *zapCore) Sync() error {
	return nil
}
