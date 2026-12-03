package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"promentor/internal/session/domain"
	"promentor/pkg/middleware"
)

type stubSessionUsecase struct {
	domain.SessionUsecase
	links *domain.CalendarInviteLinks
	rec   *domain.SessionRecordingDTO
}

func (s *stubSessionUsecase) GetCalendarInviteLinks(ctx context.Context, sessionID, requesterID, role string) (*domain.CalendarInviteLinks, error) {
	return s.links, nil
}

func (s *stubSessionUsecase) GetSessionRecording(ctx context.Context, sessionID, requesterID, role string) (*domain.SessionRecordingDTO, error) {
	return s.rec, nil
}

func TestGetCalendarInviteLinksHandler(t *testing.T) {
	mockUC := &stubSessionUsecase{
		links: &domain.CalendarInviteLinks{
			SessionID:         "sess-test-1",
			Topic:             "Cloud Architecture Review",
			ICSURL:            "/api/v1/sessions/sess-test-1/calendar.ics",
			GoogleCalendarURL: "https://calendar.google.com/calendar/render?action=TEMPLATE&text=Cloud+Architecture",
			OutlookWebURL:     "https://outlook.live.com/calendar/0/deeplink/compose?subject=Cloud+Architecture",
		},
	}

	h := &SessionHandler{SUsecase: mockUC}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := context.WithValue(req.Context(), middleware.UserIDKey, "user-1")
			ctx = context.WithValue(ctx, middleware.RoleKey, "mentee")
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	r.Get("/api/v1/sessions/{id}/calendar/invite", h.GetCalendarInviteLinks)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions/sess-test-1/calendar/invite", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	var res domain.CalendarInviteLinks
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode json: %v", err)
	}
	if res.SessionID != "sess-test-1" || res.GoogleCalendarURL == "" {
		t.Errorf("unexpected links response: %+v", res)
	}
}

func TestGetSessionRecordingHandler(t *testing.T) {
	mockUC := &stubSessionUsecase{
		rec: &domain.SessionRecordingDTO{
			SessionID:       "sess-test-1",
			RoomCode:        "pm-sess-test-1",
			RecordingURL:    "https://meet.promentor.internal/recordings/test.webm",
			DurationSeconds: 2700,
			Status:          "available",
			Chapters: []domain.SessionChapter{
				{TimestampSeconds: 0, TimestampFormatted: "00:00", Title: "Kickoff"},
			},
		},
	}

	h := &SessionHandler{SUsecase: mockUC}
	r := chi.NewRouter()
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			ctx := context.WithValue(req.Context(), middleware.UserIDKey, "user-1")
			ctx = context.WithValue(ctx, middleware.RoleKey, "mentee")
			next.ServeHTTP(w, req.WithContext(ctx))
		})
	})
	r.Get("/api/v1/sessions/{id}/recording", h.GetSessionRecording)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/sessions/sess-test-1/recording", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", rec.Code)
	}

	var res domain.SessionRecordingDTO
	if err := json.NewDecoder(rec.Body).Decode(&res); err != nil {
		t.Fatalf("failed to decode json: %v", err)
	}
	if res.Status != "available" || res.RecordingURL == "" {
		t.Errorf("unexpected recording response: %+v", res)
	}
}
