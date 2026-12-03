package proleadmeet

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestProLeadMeetClient_MockServer(t *testing.T) {
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-ProLead-Key")
		if apiKey == "" {
			apiKey = r.Header.Get("X-API-Key")
		}
		if apiKey != "test-api-key" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		if r.Method == http.MethodPost && r.URL.Path == "/rooms" {
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(RoomResponse{
				ID:        "room-123",
				ProjectID: body["project_id"],
				Code:      "pro-test-123",
				Title:     body["title"],
				IsActive:  true,
			})
			return
		}

		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/metrics") {
			w.WriteHeader(http.StatusOK)
			_ = json.NewEncoder(w).Encode(RoomMetricsResponse{
				RoomCode:          "pro-test-123",
				IsActive:          true,
				DurationSeconds:   1200,
				DurationFormatted: "20m 0s",
			})
			return
		}

		if r.Method == http.MethodPost && strings.Contains(r.URL.Path, "/tokens") {
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(TokenResponse{
				Token:            "plt_mocktoken123.sig456",
				ExpiresInSeconds: 7200,
			})
			return
		}

		http.NotFound(w, r)
	}))
	defer mockServer.Close()

	client := NewClient(mockServer.URL, "http://localhost:4201", "test-api-key", "proj-999", "secret-123")
	ctx := context.Background()

	// 1. Create Room
	room, err := client.CreateRoom(ctx, "Architecture Review", "pro-test-123")
	if err != nil {
		t.Fatalf("CreateRoom failed: %v", err)
	}
	if room.Code != "pro-test-123" {
		t.Fatalf("expected code pro-test-123, got %s", room.Code)
	}

	// 2. Generate Token
	tokenResp, err := client.GenerateParticipantToken(ctx, room.Code, "Alice Mentor", "host", 2)
	if err != nil {
		t.Fatalf("GenerateParticipantToken failed: %v", err)
	}
	if tokenResp.Token != "plt_mocktoken123.sig456" {
		t.Fatalf("unexpected token: %s", tokenResp.Token)
	}

	// 3. Build URLs
	roomURL := client.BuildRoomURL(room.Code, tokenResp.Token, "Alice Mentor")
	if !strings.Contains(roomURL, "http://localhost:4201/room/pro-test-123") || !strings.Contains(roomURL, "plt_mocktoken123.sig456") {
		t.Fatalf("unexpected room URL: %s", roomURL)
	}

	lobbyURL := client.BuildLobbyURL(room.Code, tokenResp.Token, "Alice Mentor")
	if !strings.Contains(lobbyURL, "http://localhost:4201/meet/pro-test-123") {
		t.Fatalf("unexpected lobby URL: %s", lobbyURL)
	}

	// 4. Get Room Call Metrics & Duration
	metrics, err := client.GetRoomMetrics(ctx, room.Code)
	if err != nil {
		t.Fatalf("GetRoomMetrics failed: %v", err)
	}
	if metrics.DurationSeconds != 1200 || metrics.DurationFormatted != "20m 0s" {
		t.Fatalf("unexpected metrics: %+v", metrics)
	}
}

func TestProLeadMeetClient_OfflineFallback(t *testing.T) {
	// Connect to non-existent port to test offline fallback
	client := NewClient("http://127.0.0.1:59999/api/v1", "http://localhost:4201", "key", "proj-123", "test_secret")
	ctx := context.Background()

	room, err := client.CreateRoom(ctx, "Fallback Session", "pm-fallback-1")
	if err != nil {
		t.Fatalf("expected fallback room creation to succeed, got %v", err)
	}
	if room.Code != "pm-fallback-1" {
		t.Fatalf("expected fallback code pm-fallback-1, got %s", room.Code)
	}

	tokenResp, err := client.GenerateParticipantToken(ctx, room.Code, "Bob Mentee", "speaker", 2)
	if err != nil {
		t.Fatalf("expected fallback token generation to succeed, got %v", err)
	}
	if !strings.HasPrefix(tokenResp.Token, "plt_") {
		t.Fatalf("expected token starting with plt_, got %s", tokenResp.Token)
	}
}
