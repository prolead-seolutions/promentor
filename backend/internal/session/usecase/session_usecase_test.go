package usecase

import (
	"context"
	"strings"
	"testing"
	"time"

	"promentor/internal/session/domain"
	"promentor/pkg/models"
)

type mockSessionRepo struct {
	session    *domain.Session
	hasOverlap bool
	count      int64
	notes      []domain.SessionNote
}

func (m *mockSessionRepo) SetAvailability(ctx context.Context, a *domain.Availability) error {
	return nil
}
func (m *mockSessionRepo) SetDaySlots(ctx context.Context, mentorID string, dayOfWeek int, slots []domain.AvailabilitySlot) error {
	return nil
}
func (m *mockSessionRepo) GetAvailability(ctx context.Context, mentorID string) ([]domain.Availability, error) {
	return nil, nil
}
func (m *mockSessionRepo) SetWeeklyAvailability(ctx context.Context, mentorID string, req *domain.SetWeeklyAvailabilityRequest) error {
	return nil
}
func (m *mockSessionRepo) GetFullAvailability(ctx context.Context, mentorID string) (*domain.FullAvailabilityResponse, error) {
	return &domain.FullAvailabilityResponse{}, nil
}
func (m *mockSessionRepo) GetAvailabilitySettings(ctx context.Context, mentorID string) (*domain.AvailabilitySettingDTO, error) {
	return &domain.AvailabilitySettingDTO{Timezone: "UTC"}, nil
}
func (m *mockSessionRepo) GetAvailabilityOverrides(ctx context.Context, mentorID string) ([]domain.AvailabilityOverrideDTO, error) {
	return nil, nil
}
func (m *mockSessionRepo) AddAvailabilityOverride(ctx context.Context, mentorID string, override *domain.AvailabilityOverrideDTO) (*domain.AvailabilityOverrideDTO, error) {
	return override, nil
}
func (m *mockSessionRepo) DeleteAvailabilityOverride(ctx context.Context, mentorID, overrideID string) error {
	return nil
}
func (m *mockSessionRepo) HasOverlap(ctx context.Context, mentorID, sessionDate, startTime, endTime, excludeSessionID string) (bool, error) {
	return m.hasOverlap, nil
}
func (m *mockSessionRepo) IsWithinAvailability(ctx context.Context, mentorID string, dayOfWeek int, startTime, endTime string) (bool, error) {
	return true, nil
}
func (m *mockSessionRepo) GetMonthlySessionCount(ctx context.Context, menteeID string, year int, month time.Month) (int64, error) {
	return m.count, nil
}
func (m *mockSessionRepo) DeductPackageCredit(ctx context.Context, userID, mentorID string) error {
	return nil
}
func (m *mockSessionRepo) GetMentorTimezone(ctx context.Context, mentorID string) (string, error) {
	return "UTC", nil
}
func (m *mockSessionRepo) BookSession(ctx context.Context, s *domain.Session) error {
	s.ID = "sess-123"
	return nil
}
func (m *mockSessionRepo) GetUserSessions(ctx context.Context, userID, role string, opts domain.ListOptions) ([]domain.Session, error) {
	if m.session != nil {
		return []domain.Session{*m.session}, nil
	}
	return nil, nil
}
func (m *mockSessionRepo) GetSessionByID(ctx context.Context, id string) (*domain.Session, error) {
	return m.session, nil
}
func (m *mockSessionRepo) UpdateSessionStatus(ctx context.Context, id, status, reason string, cancelledAt *time.Time, refundCents int64) error {
	if m.session != nil {
		m.session.Status = status
	}
	return nil
}
func (m *mockSessionRepo) UpdateSessionMeetingLink(ctx context.Context, id, meetingLink string) error {
	if m.session != nil {
		m.session.MeetingLink = meetingLink
	}
	return nil
}
func (m *mockSessionRepo) RescheduleSession(ctx context.Context, oldSessionID string, newSession *domain.Session) error {
	newSession.ID = "sess-456"
	newSession.Status = "scheduled"
	return nil
}
func (m *mockSessionRepo) AddParticipant(ctx context.Context, p *domain.SessionParticipant) error {
	return nil
}
func (m *mockSessionRepo) RemoveParticipant(ctx context.Context, sessionID, userID string) error {
	return nil
}
func (m *mockSessionRepo) GetParticipants(ctx context.Context, sessionID string) ([]domain.SessionParticipant, error) {
	return nil, nil
}
func (m *mockSessionRepo) ListGroupSessions(ctx context.Context, mentorID string) ([]domain.Session, error) {
	return nil, nil
}
func (m *mockSessionRepo) GetParticipantCount(ctx context.Context, sessionID string) (int64, error) {
	return 1, nil
}
func (m *mockSessionRepo) CreateRecurringSeries(ctx context.Context, rec *domain.RecurringSession) error {
	rec.ID = "rec-123"
	return nil
}
func (m *mockSessionRepo) GetRecurringSeries(ctx context.Context, id string) (*domain.RecurringSession, error) {
	return nil, nil
}
func (m *mockSessionRepo) SavePrework(ctx context.Context, p *domain.SessionPrework) error {
	return nil
}
func (m *mockSessionRepo) GetPrework(ctx context.Context, sessionID string) (*domain.SessionPrework, error) {
	return &domain.SessionPrework{SessionID: sessionID}, nil
}
func (m *mockSessionRepo) CreateGoal(ctx context.Context, g *domain.SessionGoal) error {
	return nil
}
func (m *mockSessionRepo) GetGoals(ctx context.Context, sessionID string) ([]domain.SessionGoal, error) {
	return nil, nil
}
func (m *mockSessionRepo) UpdateGoalScore(ctx context.Context, goalID string, isMentor bool, score int) error {
	return nil
}
func (m *mockSessionRepo) SaveNote(ctx context.Context, note *domain.SessionNote) error {
	m.notes = append(m.notes, *note)
	return nil
}
func (m *mockSessionRepo) GetNotes(ctx context.Context, sessionID string) ([]domain.SessionNote, error) {
	return m.notes, nil
}
func (m *mockSessionRepo) SaveVector(ctx context.Context, sessionID, chunkText, embeddingVector string) error {
	return nil
}
func (m *mockSessionRepo) SearchVectors(ctx context.Context, sessionID string, queryVec []float64, topK int) ([]string, error) {
	return []string{"Result: matching session note"}, nil
}
func (m *mockSessionRepo) SetCancellationPolicy(ctx context.Context, policy *domain.CancellationPolicy) error {
	return nil
}
func (m *mockSessionRepo) GetCancellationPolicy(ctx context.Context, mentorID string) (*domain.CancellationPolicy, error) {
	return &domain.CancellationPolicy{MentorID: mentorID, NoticeHours: 24, RefundPercentage: 100}, nil
}
func (m *mockSessionRepo) SaveQuickFeedback(ctx context.Context, sessionID, userID string, score int) error {
	return nil
}
func (m *mockSessionRepo) GetQuickFeedback(ctx context.Context, sessionID string) ([]models.QuickFeedback, error) {
	return nil, nil
}
func (m *mockSessionRepo) SaveAgenda(ctx context.Context, sessionID, title string, items []domain.CreateAgendaItemRequest) (*domain.AgendaDTO, error) {
	return &domain.AgendaDTO{SessionID: sessionID, Title: title}, nil
}
func (m *mockSessionRepo) GetAgenda(ctx context.Context, sessionID string) (*domain.AgendaDTO, error) {
	return &domain.AgendaDTO{SessionID: sessionID, Title: "Sprint Agenda"}, nil
}
func (m *mockSessionRepo) CompleteAgendaItem(ctx context.Context, itemID string, completed bool) error {
	return nil
}
func (m *mockSessionRepo) SaveWorkspace(ctx context.Context, sessionID, editorID string, req *domain.UpdateWorkspaceRequest) (*domain.WorkspaceDTO, error) {
	return &domain.WorkspaceDTO{SessionID: sessionID}, nil
}
func (m *mockSessionRepo) GetWorkspace(ctx context.Context, sessionID string) (*domain.WorkspaceDTO, error) {
	return &domain.WorkspaceDTO{SessionID: sessionID}, nil
}


func TestGetCalendarICS(t *testing.T) {
	mockRepo := &mockSessionRepo{
		session: &domain.Session{
			ID:          "sess-123",
			MenteeID:    "mentee-1",
			MentorID:    "mentor-1",
			SessionDate: "2026-09-15",
			StartTime:   "14:00:00",
			EndTime:     "15:00:00",
			Status:      "scheduled",
			MeetingLink: "https://meet.promentor.internal/session/123",
		},
	}

	uc := NewSessionUsecase(mockRepo, nil)
	ics, err := uc.GetCalendarICS(context.Background(), "sess-123", "mentee-1", "mentee")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(ics, "BEGIN:VCALENDAR") || !strings.Contains(ics, "END:VCALENDAR") {
		t.Errorf("ICS missing standard VCALENDAR boundaries: %s", ics)
	}
	if !strings.Contains(ics, "LOCATION:https://meet.promentor.internal/session/123") {
		t.Errorf("ICS missing location link: %s", ics)
	}
	if !strings.Contains(ics, "BEGIN:VALARM") {
		t.Errorf("ICS missing VALARM reminder: %s", ics)
	}
}

func TestGetCalendarInviteLinks(t *testing.T) {
	mockRepo := &mockSessionRepo{
		session: &domain.Session{
			ID:          "sess-123",
			MenteeID:    "mentee-1",
			MentorID:    "mentor-1",
			SessionDate: "2026-09-15",
			StartTime:   "14:00:00",
			EndTime:     "15:00:00",
			Status:      "scheduled",
			MeetingLink: "https://meet.promentor.internal/session/123",
			Topic:       "Architecture Mentorship",
		},
	}

	uc := NewSessionUsecase(mockRepo, nil)
	links, err := uc.GetCalendarInviteLinks(context.Background(), "sess-123", "mentee-1", "mentee")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !strings.Contains(links.GoogleCalendarURL, "calendar.google.com") {
		t.Errorf("expected Google calendar URL, got %s", links.GoogleCalendarURL)
	}
	if !strings.Contains(links.OutlookWebURL, "outlook.live.com") {
		t.Errorf("expected Outlook URL, got %s", links.OutlookWebURL)
	}
	if !strings.Contains(links.Office365URL, "outlook.office.com") {
		t.Errorf("expected Office 365 URL, got %s", links.Office365URL)
	}
	if links.ICSURL != "/api/v1/sessions/sess-123/calendar.ics" {
		t.Errorf("unexpected ICS URL: %s", links.ICSURL)
	}
}

func TestGetSessionRecording(t *testing.T) {
	mockRepo := &mockSessionRepo{
		session: &domain.Session{
			ID:           "sess-123",
			MenteeID:     "mentee-1",
			MentorID:     "mentor-1",
			Status:       "completed",
			MeetingLink:  "https://meet.promentor.internal/room/pm-sess-123",
			RecordingURL: "https://meet.promentor.internal/recordings/rec-123.webm",
		},
	}

	uc := NewSessionUsecase(mockRepo, nil)
	rec, err := uc.GetSessionRecording(context.Background(), "sess-123", "mentee-1", "mentee")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if rec.Status != "available" {
		t.Errorf("expected status available, got %s", rec.Status)
	}
	if rec.RecordingURL != "https://meet.promentor.internal/recordings/rec-123.webm" {
		t.Errorf("unexpected recording URL: %s", rec.RecordingURL)
	}
	if len(rec.Chapters) == 0 {
		t.Errorf("expected chapters, got empty")
	}
}

func TestRescheduleSession(t *testing.T) {
	futureOldDate := time.Now().UTC().AddDate(0, 0, 7).Format("2006-01-02")
	futureNewDate := time.Now().UTC().AddDate(0, 0, 8).Format("2006-01-02")
	mockRepo := &mockSessionRepo{
		session: &domain.Session{
			ID:          "sess-123",
			MenteeID:    "mentee-1",
			MentorID:    "mentor-1",
			SessionDate: futureOldDate,
			StartTime:   "14:00:00",
			EndTime:     "15:00:00",
			Status:      "scheduled",
		},
	}

	uc := NewSessionUsecase(mockRepo, nil)
	newSess, err := uc.RescheduleSession(context.Background(), "sess-123", "mentee-1", "mentee", &domain.RescheduleSessionRequest{
		NewSessionDate: futureNewDate,
		NewStartTime:   "16:00:00",
		NewEndTime:     "17:00:00",
		Reason:         "conflict",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if newSess.SessionDate != futureNewDate {
		t.Errorf("expected date %s, got %s", futureNewDate, newSess.SessionDate)
	}
}

func TestSession_NotesAndVectorSearch(t *testing.T) {
	mockRepo := &mockSessionRepo{
		session: &domain.Session{
			ID:          "sess-123",
			MenteeID:    "mentee-1",
			MentorID:    "mentor-1",
			Status:      "scheduled",
		},
	}
	uc := NewSessionUsecase(mockRepo, nil)
	ctx := context.Background()

	_, err := uc.SaveNote(ctx, "sess-123", "mentor-1", &domain.SaveNoteRequest{Content: "Reviewed system design principles and database indexing."})
	if err != nil {
		t.Fatalf("unexpected save note error: %v", err)
	}

	moments, err := uc.GetSessionKeyMoments(ctx, "sess-123", "mentor-1")
	if err != nil || len(moments) == 0 {
		t.Fatalf("expected key moments, got %v (err: %v)", moments, err)
	}

	searchRes, err := uc.SearchSessionNotes(ctx, "sess-123", "mentor-1", "indexing")
	if err != nil || len(searchRes) == 0 {
		t.Fatalf("expected search results, got %v", searchRes)
	}
}

func TestUpdateSessionStatus_OverlapPreventsApproval(t *testing.T) {
	mockRepo := &mockSessionRepo{
		session: &domain.Session{
			ID:          "sess-pending-1",
			MenteeID:    "mentee-1",
			MentorID:    "mentor-1",
			SessionDate: "2026-12-01",
			StartTime:   "10:00:00",
			EndTime:     "11:00:00",
			Status:      "pending",
		},
		hasOverlap: true, // Another session was already booked in this slot
	}

	uc := NewSessionUsecase(mockRepo, nil)
	ctx := context.Background()

	// Attempting to approve (status -> "scheduled") should be rejected due to overlap
	_, err := uc.UpdateSessionStatus(ctx, "sess-pending-1", "mentor-1", "mentor", &domain.UpdateSessionStatusRequest{
		Status: "scheduled",
	})
	if err != domain.ErrDoubleBooking {
		t.Fatalf("expected ErrDoubleBooking, got: %v", err)
	}

	// But declining/cancelling should succeed without checking overlap
	mockRepo.hasOverlap = true
	res, err := uc.UpdateSessionStatus(ctx, "sess-pending-1", "mentor-1", "mentor", &domain.UpdateSessionStatusRequest{
		Status: "cancelled",
	})
	if err != nil {
		t.Fatalf("unexpected error on cancel: %v", err)
	}
	if res.Status != "cancelled" {
		t.Fatalf("expected status cancelled, got %s", res.Status)
	}
}
