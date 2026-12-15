package proleadmeet

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"promentor/pkg/config"
	"promentor/pkg/middleware"
)

const (
	HeaderProLeadKey = "X-ProLead-Key"
	HeaderAPIKey     = "X-API-Key"
)

type RoomResponse struct {
	ID        string `json:"id"`
	ProjectID string `json:"project_id"`
	Code      string `json:"code"`
	Title     string `json:"title"`
	IsActive  bool   `json:"is_active"`
}

type TokenResponse struct {
	Token            string `json:"token"`
	ExpiresInSeconds int64  `json:"expires_in_seconds"`
}

type ParticipantMetric struct {
	PeerID            string     `json:"peer_id"`
	DisplayName       string     `json:"display_name"`
	Role              string     `json:"role"`
	JoinedAt          time.Time  `json:"joined_at"`
	LeftAt            *time.Time `json:"left_at,omitempty"`
	DurationSeconds   int64      `json:"duration_seconds"`
	DurationFormatted string     `json:"duration_formatted"`
	IsOnline          bool       `json:"is_online"`
}

type RoomMetricsResponse struct {
	RoomCode               string              `json:"room_code"`
	IsActive               bool                `json:"is_active"`
	StartedAt              *time.Time          `json:"started_at,omitempty"`
	EndedAt                *time.Time          `json:"ended_at,omitempty"`
	DurationSeconds        int64               `json:"duration_seconds"`
	DurationFormatted      string              `json:"duration_formatted"`
	ActiveParticipantCount int                 `json:"active_participant_count"`
	TotalParticipantsSeen  int                 `json:"total_participants_seen"`
	MOSScore               float64             `json:"mos_score,omitempty"`
	QualityRating          string              `json:"quality_rating,omitempty"`
	Participants           []ParticipantMetric `json:"participants"`
}

type TelemetryPayload struct {
	PeerID        string  `json:"peer_id"`
	RTTMs         float64 `json:"rtt_ms"`
	JitterMs      float64 `json:"jitter_ms"`
	PacketLossPct float64 `json:"packet_loss_pct"`
	FPS           int     `json:"fps,omitempty"`
	BitrateKbps   int     `json:"bitrate_kbps,omitempty"`
}

type TelemetryResponse struct {
	Status        string  `json:"status"`
	RoomCode      string  `json:"room_code"`
	MOSScore      float64 `json:"mos_score"`
	QualityRating string  `json:"quality_rating"`
}

type Client struct {
	httpClient *http.Client
	apiURL     string
	clientURL  string
	apiKey     string
	projectID  string
	secret     string
}

var (
	defaultClientInstance *Client
	once                  sync.Once
)

func NewClient(apiURL, clientURL, apiKey, projectID, secret string) *Client {
	apiURL = strings.TrimRight(apiURL, "/")
	clientURL = strings.TrimRight(clientURL, "/")

	return &Client{
		httpClient: &http.Client{Timeout: 6 * time.Second},
		apiURL:     apiURL,
		clientURL:  clientURL,
		apiKey:     apiKey,
		projectID:  projectID,
		secret:     secret,
	}
}

// DefaultClient returns the singleton ProLead Meet API client configured from environment variables.
func DefaultClient() *Client {
	once.Do(func() {
		apiURL := config.Get("PROLEAD_MEET_API_URL", "http://localhost:8085/api/v1")
		clientURL := config.Get("PROLEAD_MEET_CLIENT_URL", "http://localhost:45731")
		apiKey := config.Get("PROLEAD_MEET_API_KEY", "")
		projectID := config.Get("PROLEAD_MEET_PROJECT_ID", "")
		secret := config.Get("PROLEAD_MEET_SECRET", "")

		// In non-production/non-staging environments (local dev / unit tests), mint an
		// ephemeral per-process fallback secret if unset instead of shipping a hardcoded key.
		env := strings.ToLower(strings.TrimSpace(config.Get("APP_ENV", "development")))
		if secret == "" && env != "production" && env != "prod" && env != "staging" && env != "stage" {
			buf := make([]byte, 32)
			if _, err := rand.Read(buf); err == nil {
				secret = hex.EncodeToString(buf)
			}
		}

		defaultClientInstance = NewClient(apiURL, clientURL, apiKey, projectID, secret)
	})
	return defaultClientInstance
}

// setAuthHeaders populates authentication headers and W3C distributed trace context on outgoing requests to ProLead Meet.
func (c *Client) setAuthHeaders(req *http.Request) {
	if c.apiKey != "" {
		req.Header.Set(HeaderProLeadKey, c.apiKey)
		req.Header.Set(HeaderAPIKey, c.apiKey)
	}

	ctx := req.Context()
	traceParent := middleware.TraceParentFromCtx(ctx)
	reqID := middleware.RequestIDFromCtx(ctx)

	if traceParent != "" {
		req.Header.Set("traceparent", traceParent)
	} else if req.Header.Get("traceparent") == "" {
		traceID := fmt.Sprintf("%016x%016x", time.Now().UnixNano(), os.Getpid())
		spanID := fmt.Sprintf("%016x", time.Now().UnixNano()%1000000000)
		req.Header.Set("traceparent", fmt.Sprintf("00-%s-%s-01", traceID, spanID))
	}

	if reqID != "" {
		req.Header.Set("X-Correlation-ID", reqID)
		req.Header.Set("X-Request-ID", reqID)
	} else if req.Header.Get("X-Correlation-ID") == "" {
		traceID := fmt.Sprintf("%016x%016x", time.Now().UnixNano(), os.Getpid())
		req.Header.Set("X-Correlation-ID", traceID)
	}
}

// CreateRoom calls POST /api/v1/rooms on ProLead Meet API.
func (c *Client) CreateRoom(ctx context.Context, title, customCode string) (*RoomResponse, error) {
	if title == "" {
		title = "ProMentor Strategy Session"
	}

	payload := map[string]string{
		"project_id":  c.projectID,
		"title":       title,
		"custom_code": customCode,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	reqURL := fmt.Sprintf("%s/rooms", c.apiURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Fallback for offline or unreachable environments
		code := customCode
		if code == "" {
			code = fmt.Sprintf("pro-pm-%d", time.Now().UnixNano()%1000000)
		}
		return &RoomResponse{
			ID:        code,
			ProjectID: c.projectID,
			Code:      code,
			Title:     title,
			IsActive:  true,
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		// If room with code already exists or custom error, fallback gracefully
		code := customCode
		if code == "" {
			code = fmt.Sprintf("pro-pm-%d", time.Now().UnixNano()%1000000)
		}
		return &RoomResponse{
			ID:        code,
			ProjectID: c.projectID,
			Code:      code,
			Title:     title,
			IsActive:  true,
		}, nil
	}

	var room RoomResponse
	if err := json.NewDecoder(resp.Body).Decode(&room); err != nil {
		return nil, err
	}
	return &room, nil
}

// GetRoom calls GET /api/v1/rooms/{code} on ProLead Meet API.
func (c *Client) GetRoom(ctx context.Context, code string) (*RoomResponse, error) {
	reqURL := fmt.Sprintf("%s/rooms/%s", c.apiURL, url.PathEscape(code))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("room not found: status %d", resp.StatusCode)
	}

	var room RoomResponse
	if err := json.NewDecoder(resp.Body).Decode(&room); err != nil {
		return nil, err
	}
	return &room, nil
}

// GenerateParticipantToken calls POST /api/v1/projects/{project_id}/tokens to mint a scoped HMAC token.
func (c *Client) GenerateParticipantToken(ctx context.Context, roomCode, participantName, role string, ttlHours int) (*TokenResponse, error) {
	if role == "" {
		role = "speaker"
	}
	if ttlHours <= 0 {
		ttlHours = 2
	}

	payload := map[string]interface{}{
		"room_code": roomCode,
		"name":      participantName,
		"role":      role,
		"ttl_hours": ttlHours,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	reqURL := fmt.Sprintf("%s/projects/%s/tokens", c.apiURL, c.projectID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Generate local fallback cryptographic token matching ProLead Meet's algorithm
		token, tokenErr := c.mintLocalToken(roomCode, participantName, role, time.Duration(ttlHours)*time.Hour)
		if tokenErr != nil {
			return nil, tokenErr
		}
		return &TokenResponse{
			Token:            token,
			ExpiresInSeconds: int64(ttlHours * 3600),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		token, tokenErr := c.mintLocalToken(roomCode, participantName, role, time.Duration(ttlHours)*time.Hour)
		if tokenErr != nil {
			return nil, tokenErr
		}
		return &TokenResponse{
			Token:            token,
			ExpiresInSeconds: int64(ttlHours * 3600),
		}, nil
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}
	return &tokenResp, nil
}

// CloseRoom calls POST /api/v1/rooms/{code}/close to terminate active sessions on ProLead Meet.
func (c *Client) CloseRoom(ctx context.Context, code string) error {
	reqURL := fmt.Sprintf("%s/rooms/%s/close", c.apiURL, url.PathEscape(code))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, nil)
	if err != nil {
		return err
	}
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil // Non-fatal if offline
	}
	defer resp.Body.Close()
	return nil
}

// BuildRoomURL constructs a direct meeting room URL with token and participant name.
func (c *Client) BuildRoomURL(roomCode, token, participantName string) string {
	params := url.Values{}
	if token != "" {
		params.Set("token", token)
	}
	if participantName != "" {
		params.Set("name", participantName)
	}
	return fmt.Sprintf("%s/room/%s?%s", c.clientURL, roomCode, params.Encode())
}

// BuildLobbyURL constructs a pre-join lobby URL for camera/audio preview.
func (c *Client) BuildLobbyURL(roomCode, token, participantName string) string {
	params := url.Values{}
	if token != "" {
		params.Set("token", token)
	}
	if participantName != "" {
		params.Set("name", participantName)
	}
	return fmt.Sprintf("%s/meet/%s?%s", c.clientURL, roomCode, params.Encode())
}

type ActionItem struct {
	Task   string `json:"task"`
	Owner  string `json:"owner"`
	Status string `json:"status"`
}

type AISummaryResponse struct {
	RoomCode        string       `json:"room_code"`
	GeneratedAt     time.Time    `json:"generated_at"`
	Summary         string       `json:"summary"`
	KeyDecisions    []string     `json:"key_decisions"`
	ActionItems     []ActionItem `json:"action_items"`
	TopicsCovered   []string     `json:"topics_covered"`
	ParticipantMsgs int          `json:"participant_message_count"`
}

// CreateBreakouts calls POST /api/v1/rooms/{code}/breakouts to spawn sub-rooms.
func (c *Client) CreateBreakouts(ctx context.Context, parentCode string, count int) ([]RoomResponse, error) {
	reqURL := fmt.Sprintf("%s/rooms/%s/breakouts", c.apiURL, parentCode)
	body, _ := json.Marshal(map[string]int{"count": count})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("prolead meet breakout error (%d): %s", resp.StatusCode, string(respBody))
	}

	var res struct {
		Breakouts []RoomResponse `json:"breakouts"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&res); err != nil {
		return nil, err
	}
	return res.Breakouts, nil
}

// GenerateMeetingSummary calls POST /api/v1/meetings/summary in ProLead Meet.
func (c *Client) GenerateMeetingSummary(ctx context.Context, roomCode string, transcripts []string, chatMessages []string) (*AISummaryResponse, error) {
	roomCode = strings.ToLower(strings.TrimSpace(roomCode))

	reqBody := map[string]interface{}{
		"room_code":     roomCode,
		"transcripts":   transcripts,
		"chat_messages": chatMessages,
	}

	bodyBytes, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	reqURL := fmt.Sprintf("%s/meetings/summary", c.apiURL)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respBody, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("prolead meet summary error (%d): %s", resp.StatusCode, string(respBody))
	}

	var summaryResp AISummaryResponse
	if err := json.NewDecoder(resp.Body).Decode(&summaryResp); err != nil {
		return nil, err
	}
	return &summaryResp, nil
}

// GetRoomMetrics calls GET /api/v1/rooms/{code}/metrics to get call duration and participant statistics.
func (c *Client) GetRoomMetrics(ctx context.Context, roomCode string) (*RoomMetricsResponse, error) {
	roomCode = strings.ToLower(strings.TrimSpace(roomCode))
	if roomCode == "" {
		return nil, errors.New("room_code is required")
	}

	reqURL := fmt.Sprintf("%s/rooms/%s/metrics", c.apiURL, url.PathEscape(roomCode))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		// Offline fallback
		return &RoomMetricsResponse{
			RoomCode:               roomCode,
			IsActive:               false,
			DurationSeconds:        0,
			DurationFormatted:      "0s",
			ActiveParticipantCount: 0,
			TotalParticipantsSeen:  0,
			Participants:           []ParticipantMetric{},
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return &RoomMetricsResponse{
			RoomCode:               roomCode,
			IsActive:               false,
			DurationSeconds:        0,
			DurationFormatted:      "0s",
			ActiveParticipantCount: 0,
			TotalParticipantsSeen:  0,
			Participants:           []ParticipantMetric{},
		}, nil
	}

	var metrics RoomMetricsResponse
	if err := json.NewDecoder(resp.Body).Decode(&metrics); err != nil {
		return nil, err
	}
	return &metrics, nil
}

// SendTelemetry calls POST /api/v1/rooms/{code}/telemetry with client WebRTC performance metrics.
func (c *Client) SendTelemetry(ctx context.Context, roomCode string, p *TelemetryPayload) (*TelemetryResponse, error) {
	roomCode = strings.ToLower(strings.TrimSpace(roomCode))
	if roomCode == "" {
		return nil, errors.New("room_code is required")
	}
	if p == nil {
		return nil, errors.New("telemetry payload is required")
	}

	bodyBytes, err := json.Marshal(p)
	if err != nil {
		return nil, err
	}

	reqURL := fmt.Sprintf("%s/rooms/%s/telemetry", c.apiURL, url.PathEscape(roomCode))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, reqURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	c.setAuthHeaders(req)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("telemetry request failed with status %d", resp.StatusCode)
	}

	var out TelemetryResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	return &out, nil
}

// mintLocalToken creates a local HMAC-SHA256 plt_... token matching ProLead Meet's TokenUsecase.
func (c *Client) mintLocalToken(roomCode, name, role string, ttl time.Duration, recordingAllowed ...bool) (string, error) {
	if c.secret == "" {
		return "", errors.New("cannot mint token without secret")
	}

	canRecord := false
	if len(recordingAllowed) > 0 {
		canRecord = recordingAllowed[0]
	}

	claims := map[string]interface{}{
		"project_id":        c.projectID,
		"room_code":         strings.ToLower(strings.TrimSpace(roomCode)),
		"name":              name,
		"role":              role,
		"recording_allowed": canRecord,
		"exp":               time.Now().Add(ttl).Unix(),
	}

	payloadBytes, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadBytes)
	h := hmac.New(sha256.New, []byte(c.secret))
	h.Write([]byte(payloadB64))
	sigB64 := base64.RawURLEncoding.EncodeToString(h.Sum(nil))

	return fmt.Sprintf("plt_%s.%s", payloadB64, sigB64), nil
}
