package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	commDomain "promentor/internal/communication/domain"
	"promentor/pkg/auth"
	"promentor/pkg/middleware"
)

type mockCommUsecase struct {
	creds   *commDomain.VideoRoomCredentials
	metrics *commDomain.VideoCallMetrics
}

func (m *mockCommUsecase) SendMessage(ctx context.Context, senderID string, req *commDomain.SendMessageRequest) (*commDomain.Message, error) {
	return nil, nil
}
func (m *mockCommUsecase) GetConversation(ctx context.Context, currentUserID, peerID string, limit, offset int) ([]commDomain.Message, error) {
	return nil, nil
}
func (m *mockCommUsecase) SearchConversation(ctx context.Context, currentUserID, peerID, query string) ([]commDomain.Message, error) {
	return nil, nil
}
func (m *mockCommUsecase) MarkMessagesAsRead(ctx context.Context, currentUserID, peerID string) error {
	return nil
}
func (m *mockCommUsecase) AddReaction(ctx context.Context, messageID, userID, emoji string) error {
	return nil
}
func (m *mockCommUsecase) RemoveReaction(ctx context.Context, messageID, userID, emoji string) error {
	return nil
}
func (m *mockCommUsecase) GenerateVideoRoom(ctx context.Context, sessionID, userID string) (*commDomain.VideoRoomCredentials, error) {
	return m.creds, nil
}
func (m *mockCommUsecase) GetVideoCallMetrics(ctx context.Context, sessionID, userID string) (*commDomain.VideoCallMetrics, error) {
	return m.metrics, nil
}

func TestGenerateVideoRoomHandler_ProLeadMeet(t *testing.T) {
	mockUC := &mockCommUsecase{
		creds: &commDomain.VideoRoomCredentials{
			RoomID:   "sess-42",
			RoomCode: "pro-sess-42",
			RoomURL:  "http://localhost:4201/room/pro-sess-42?token=plt_mocktoken&name=John+Doe",
			Token:    "plt_mocktoken",
			Provider: "prolead_meet",
		},
	}

	handler := NewCommunicationHandler(mockUC)

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := context.WithValue(req.Context(), middleware.UserIDKey, "user-123")
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	r.Get("/video/room/{sessionID}", handler.GenerateVideoRoom)

	req := httptest.NewRequest(http.MethodGet, "/video/room/sess-42", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var resp commDomain.VideoRoomCredentials
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.Provider != "prolead_meet" {
		t.Errorf("expected provider 'prolead_meet', got %s", resp.Provider)
	}
	if resp.RoomCode != "pro-sess-42" {
		t.Errorf("expected roomCode 'pro-sess-42', got %s", resp.RoomCode)
	}
	if !strings.Contains(resp.RoomURL, "http://localhost:4201/room/pro-sess-42") {
		t.Errorf("unexpected room URL: %s", resp.RoomURL)
	}
}

func TestGetVideoCallDurationHandler_ProLeadMeet(t *testing.T) {
	mockUC := &mockCommUsecase{
		metrics: &commDomain.VideoCallMetrics{
			SessionID:              "sess-42",
			RoomCode:               "pro-sess-42",
			IsActive:               true,
			DurationSeconds:        1845,
			DurationMinutes:        31,
			DurationFormatted:      "30m 45s",
			ActiveParticipantCount: 2,
			TotalParticipantsSeen:  2,
			Participants: []commDomain.VideoCallParticipantMetric{
				{
					DisplayName:       "Alice Mentor",
					Role:              "host",
					DurationSeconds:   1845,
					DurationFormatted: "30m 45s",
					IsOnline:          true,
				},
			},
		},
	}

	handler := NewCommunicationHandler(mockUC)

	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := context.WithValue(req.Context(), middleware.UserIDKey, "user-123")
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	r.Get("/video/room/{sessionID}/duration", handler.GetVideoCallDuration)

	req := httptest.NewRequest(http.MethodGet, "/video/room/sess-42/duration", nil)
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d. Body: %s", rec.Code, rec.Body.String())
	}

	var resp commDomain.VideoCallMetrics
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if resp.DurationSeconds != 1845 {
		t.Errorf("expected 1845 seconds, got %d", resp.DurationSeconds)
	}
	if resp.DurationFormatted != "30m 45s" {
		t.Errorf("expected '30m 45s', got %s", resp.DurationFormatted)
	}
	if !resp.IsActive {
		t.Error("expected IsActive to be true")
	}
	if len(resp.Participants) != 1 {
		t.Errorf("expected 1 participant, got %d", len(resp.Participants))
	}
}

func TestServeFile_AuthAndRevocation(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "promentor_serve_test_*")
	if err != nil {
		t.Fatalf("MkdirTemp failed: %v", err)
	}
	defer os.RemoveAll(tempDir)

	os.Setenv("UPLOAD_DIR", tempDir)
	defer os.Unsetenv("UPLOAD_DIR")

	privateFile := "user-123_attachment.txt"
	if err := os.WriteFile(filepath.Join(tempDir, privateFile), []byte("secret-notes"), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	avatarFile := "avatar_user-123.png"
	if err := os.WriteFile(filepath.Join(tempDir, avatarFile), []byte("avatar-bytes"), 0600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	handler := NewCommunicationHandler(&mockCommUsecase{})
	r := chi.NewRouter()
	r.Get("/uploads/{filename}", handler.ServeFile)

	// 1. Unauthenticated private attachment -> 401
	req1 := httptest.NewRequest(http.MethodGet, "/uploads/"+privateFile, nil)
	rec1 := httptest.NewRecorder()
	r.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated private attachment, got %d", rec1.Code)
	}

	// 2. Valid uploader token -> 200
	token, err := auth.GenerateToken("user-123", "mentee")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	req2 := httptest.NewRequest(http.MethodGet, "/uploads/"+privateFile, nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for authorized uploader, got %d: %s", rec2.Code, rec2.Body.String())
	}

	// 3. Revoked token -> 401
	if err := auth.RevokeToken(context.Background(), token); err != nil {
		t.Fatalf("RevokeToken failed: %v", err)
	}
	req3 := httptest.NewRequest(http.MethodGet, "/uploads/"+privateFile, nil)
	req3.Header.Set("Authorization", "Bearer "+token)
	rec3 := httptest.NewRecorder()
	r.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for revoked token, got %d", rec3.Code)
	}

	// 4. Avatar file remains publicly accessible -> 200
	req4 := httptest.NewRequest(http.MethodGet, "/uploads/"+avatarFile, nil)
	rec4 := httptest.NewRecorder()
	r.ServeHTTP(rec4, req4)
	if rec4.Code != http.StatusOK {
		t.Fatalf("expected 200 for public avatar, got %d", rec4.Code)
	}
}
