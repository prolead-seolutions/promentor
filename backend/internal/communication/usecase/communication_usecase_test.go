package usecase

import (
	"context"
	"testing"
	"time"

	commDomain "promentor/internal/communication/domain"
	sessionDomain "promentor/internal/session/domain"
	"promentor/pkg/models"
)

type mockSessionRepo struct {
	sessions map[string]*sessionDomain.Session
}

func (m *mockSessionRepo) SetAvailability(ctx context.Context, a *sessionDomain.Availability) error {
	return nil
}
func (m *mockSessionRepo) SetDaySlots(ctx context.Context, mentorID string, dayOfWeek int, slots []sessionDomain.AvailabilitySlot) error {
	return nil
}
func (m *mockSessionRepo) GetAvailability(ctx context.Context, mentorID string) ([]sessionDomain.Availability, error) {
	return nil, nil
}
func (m *mockSessionRepo) SetWeeklyAvailability(ctx context.Context, mentorID string, req *sessionDomain.SetWeeklyAvailabilityRequest) error {
	return nil
}
func (m *mockSessionRepo) GetFullAvailability(ctx context.Context, mentorID string) (*sessionDomain.FullAvailabilityResponse, error) {
	return &sessionDomain.FullAvailabilityResponse{}, nil
}
func (m *mockSessionRepo) GetAvailabilitySettings(ctx context.Context, mentorID string) (*sessionDomain.AvailabilitySettingDTO, error) {
	return &sessionDomain.AvailabilitySettingDTO{Timezone: "UTC"}, nil
}
func (m *mockSessionRepo) GetAvailabilityOverrides(ctx context.Context, mentorID string) ([]sessionDomain.AvailabilityOverrideDTO, error) {
	return nil, nil
}
func (m *mockSessionRepo) AddAvailabilityOverride(ctx context.Context, mentorID string, override *sessionDomain.AvailabilityOverrideDTO) (*sessionDomain.AvailabilityOverrideDTO, error) {
	return override, nil
}
func (m *mockSessionRepo) DeleteAvailabilityOverride(ctx context.Context, mentorID, overrideID string) error {
	return nil
}
func (m *mockSessionRepo) HasOverlap(ctx context.Context, mentorID, sessionDate, startTime, endTime, excludeSessionID string) (bool, error) {
	return false, nil
}
func (m *mockSessionRepo) IsWithinAvailability(ctx context.Context, mentorID string, dayOfWeek int, startTime, endTime string) (bool, error) {
	return true, nil
}
func (m *mockSessionRepo) GetMonthlySessionCount(ctx context.Context, menteeID string, year int, month time.Month) (int64, error) {
	return 0, nil
}
func (m *mockSessionRepo) DeductPackageCredit(ctx context.Context, userID, mentorID string) error {
	return nil
}
func (m *mockSessionRepo) GetMentorTimezone(ctx context.Context, mentorID string) (string, error) {
	return "UTC", nil
}
func (m *mockSessionRepo) BookSession(ctx context.Context, s *sessionDomain.Session) error {
	return nil
}
func (m *mockSessionRepo) GetUserSessions(ctx context.Context, userID, role string, opts sessionDomain.ListOptions) ([]sessionDomain.Session, error) {
	return nil, nil
}
func (m *mockSessionRepo) GetSessionByID(ctx context.Context, id string) (*sessionDomain.Session, error) {
	if s, ok := m.sessions[id]; ok {
		return s, nil
	}
	return nil, sessionDomain.ErrSessionNotFound
}
func (m *mockSessionRepo) UpdateSessionStatus(ctx context.Context, id, status, reason string, cancelledAt *time.Time, refundCents int64) error {
	return nil
}
func (m *mockSessionRepo) UpdateSessionMeetingLink(ctx context.Context, id, meetingLink string) error {
	if s, ok := m.sessions[id]; ok {
		s.MeetingLink = meetingLink
	}
	return nil
}
func (m *mockSessionRepo) RescheduleSession(ctx context.Context, oldSessionID string, newSession *sessionDomain.Session) error {
	return nil
}
func (m *mockSessionRepo) AddParticipant(ctx context.Context, p *sessionDomain.SessionParticipant) error {
	return nil
}
func (m *mockSessionRepo) RemoveParticipant(ctx context.Context, sessionID, userID string) error {
	return nil
}
func (m *mockSessionRepo) GetParticipants(ctx context.Context, sessionID string) ([]sessionDomain.SessionParticipant, error) {
	return nil, nil
}
func (m *mockSessionRepo) ListGroupSessions(ctx context.Context, mentorID string) ([]sessionDomain.Session, error) {
	return nil, nil
}
func (m *mockSessionRepo) GetParticipantCount(ctx context.Context, sessionID string) (int64, error) {
	return 0, nil
}
func (m *mockSessionRepo) CreateRecurringSeries(ctx context.Context, rec *sessionDomain.RecurringSession) error {
	return nil
}
func (m *mockSessionRepo) GetRecurringSeries(ctx context.Context, id string) (*sessionDomain.RecurringSession, error) {
	return nil, nil
}
func (m *mockSessionRepo) SavePrework(ctx context.Context, p *sessionDomain.SessionPrework) error {
	return nil
}
func (m *mockSessionRepo) GetPrework(ctx context.Context, sessionID string) (*sessionDomain.SessionPrework, error) {
	return nil, nil
}
func (m *mockSessionRepo) CreateGoal(ctx context.Context, g *sessionDomain.SessionGoal) error {
	return nil
}
func (m *mockSessionRepo) GetGoals(ctx context.Context, sessionID string) ([]sessionDomain.SessionGoal, error) {
	return nil, nil
}
func (m *mockSessionRepo) UpdateGoalScore(ctx context.Context, goalID string, isMentor bool, score int) error {
	return nil
}
func (m *mockSessionRepo) SaveNote(ctx context.Context, note *sessionDomain.SessionNote) error {
	return nil
}
func (m *mockSessionRepo) GetNotes(ctx context.Context, sessionID string) ([]sessionDomain.SessionNote, error) {
	return nil, nil
}
func (m *mockSessionRepo) SaveVector(ctx context.Context, sessionID, chunkText, embeddingVector string) error {
	return nil
}
func (m *mockSessionRepo) SearchVectors(ctx context.Context, sessionID string, queryVec []float64, topK int) ([]string, error) {
	return nil, nil
}
func (m *mockSessionRepo) SetCancellationPolicy(ctx context.Context, policy *sessionDomain.CancellationPolicy) error {
	return nil
}
func (m *mockSessionRepo) GetCancellationPolicy(ctx context.Context, mentorID string) (*sessionDomain.CancellationPolicy, error) {
	return nil, nil
}
func (m *mockSessionRepo) SaveQuickFeedback(ctx context.Context, sessionID, userID string, score int) error {
	return nil
}
func (m *mockSessionRepo) GetQuickFeedback(ctx context.Context, sessionID string) ([]models.QuickFeedback, error) {
	return nil, nil
}
func (m *mockSessionRepo) SaveAgenda(ctx context.Context, sessionID, title string, items []sessionDomain.CreateAgendaItemRequest) (*sessionDomain.AgendaDTO, error) {
	return &sessionDomain.AgendaDTO{SessionID: sessionID, Title: title}, nil
}
func (m *mockSessionRepo) GetAgenda(ctx context.Context, sessionID string) (*sessionDomain.AgendaDTO, error) {
	return &sessionDomain.AgendaDTO{SessionID: sessionID}, nil
}
func (m *mockSessionRepo) CompleteAgendaItem(ctx context.Context, itemID string, completed bool) error {
	return nil
}
func (m *mockSessionRepo) SaveWorkspace(ctx context.Context, sessionID, editorID string, req *sessionDomain.UpdateWorkspaceRequest) (*sessionDomain.WorkspaceDTO, error) {
	return &sessionDomain.WorkspaceDTO{SessionID: sessionID}, nil
}
func (m *mockSessionRepo) GetWorkspace(ctx context.Context, sessionID string) (*sessionDomain.WorkspaceDTO, error) {
	return &sessionDomain.WorkspaceDTO{SessionID: sessionID}, nil
}


type mockCommRepo struct{}

func (m *mockCommRepo) SaveMessage(ctx context.Context, msg *commDomain.Message) error {
	return nil
}
func (m *mockCommRepo) GetMessages(ctx context.Context, userID1, userID2 string, limit, offset int) ([]commDomain.Message, error) {
	return nil, nil
}
func (m *mockCommRepo) SearchMessages(ctx context.Context, userID1, userID2, query string) ([]commDomain.Message, error) {
	return []commDomain.Message{{Content: "matched query"}}, nil
}
func (m *mockCommRepo) MarkAsRead(ctx context.Context, receiverID, senderID string) error {
	return nil
}
func (m *mockCommRepo) AddReaction(ctx context.Context, r *commDomain.MessageReaction) error {
	return nil
}
func (m *mockCommRepo) RemoveReaction(ctx context.Context, messageID, userID, emoji string) error {
	return nil
}
func (m *mockCommRepo) GetReactionsForMessages(ctx context.Context, messageIDs []string) (map[string][]commDomain.MessageReaction, error) {
	return nil, nil
}

func TestGenerateVideoRoom_Authorization(t *testing.T) {
	sRepo := &mockSessionRepo{
		sessions: map[string]*sessionDomain.Session{
			"sess-100": {
				ID:       "sess-100",
				MenteeID: "mentee-1",
				MentorID: "mentor-1",
				Status:   "scheduled",
			},
		},
	}
	cRepo := &mockCommRepo{}
	uc := NewCommunicationUsecase(cRepo, sRepo)

	ctx := context.Background()

	// 1. Authorized mentee generates room credentials
	creds, err := uc.GenerateVideoRoom(ctx, "sess-100", "mentee-1")
	if err != nil {
		t.Fatalf("unexpected error for authorized mentee: %v", err)
	}
	if creds.RoomURL == "" || creds.Token == "" {
		t.Fatal("expected non-empty roomURL and token")
	}
	if creds.Provider != "prolead_meet" {
		t.Fatalf("expected provider prolead_meet, got %s", creds.Provider)
	}
	if creds.RoomCode == "" {
		t.Fatal("expected non-empty roomCode")
	}

	// 2. Authorized mentor generates room credentials
	_, err = uc.GenerateVideoRoom(ctx, "sess-100", "mentor-1")
	if err != nil {
		t.Fatalf("unexpected error for authorized mentor: %v", err)
	}

	// 3. Unauthorized third-party user is denied (IDOR protection)
	_, err = uc.GenerateVideoRoom(ctx, "sess-100", "intruder-999")
	if err == nil {
		t.Error("expected error for unauthorized user, got nil")
	}
}

func TestCommunication_SearchAndReactions(t *testing.T) {
	sRepo := &mockSessionRepo{}
	cRepo := &mockCommRepo{}
	uc := NewCommunicationUsecase(cRepo, sRepo)
	ctx := context.Background()

	msgs, err := uc.SearchConversation(ctx, "u1", "u2", "query")
	if err != nil || len(msgs) == 0 {
		t.Fatalf("expected searched messages, got %v (err: %v)", msgs, err)
	}

	err = uc.AddReaction(ctx, "msg-1", "u1", "🚀")
	if err != nil {
		t.Fatalf("expected nil on AddReaction, got %v", err)
	}
}

func TestGetVideoCallMetrics_AuthorizationAndOffline(t *testing.T) {
	sRepo := &mockSessionRepo{
		sessions: map[string]*sessionDomain.Session{
			"sess-100": {
				ID:          "sess-100",
				MenteeID:    "mentee-1",
				MentorID:    "mentor-1",
				Status:      "scheduled",
				MeetingLink: "http://localhost:4201/room/pro-test-call-1",
			},
		},
	}
	cRepo := &mockCommRepo{}
	uc := NewCommunicationUsecase(cRepo, sRepo)
	ctx := context.Background()

	// 1. Authorized mentee gets call metrics
	metrics, err := uc.GetVideoCallMetrics(ctx, "sess-100", "mentee-1")
	if err != nil {
		t.Fatalf("unexpected error for authorized mentee: %v", err)
	}
	if metrics.RoomCode != "pro-test-call-1" {
		t.Errorf("expected roomCode pro-test-call-1, got %s", metrics.RoomCode)
	}

	// 2. Unauthorized third-party user is denied
	_, err = uc.GetVideoCallMetrics(ctx, "sess-100", "intruder-999")
	if err == nil {
		t.Error("expected error for unauthorized user, got nil")
	}
}
