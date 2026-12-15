package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	reviewDomain "promentor/internal/review/domain"
	sessionDomain "promentor/internal/session/domain"
	"promentor/pkg/models"
)

// ---- Mock session repository ----

type mockSessionRepo struct {
	sessions map[string]*sessionDomain.Session
}

func newMockSessionRepo() *mockSessionRepo {
	return &mockSessionRepo{sessions: make(map[string]*sessionDomain.Session)}
}

func (m *mockSessionRepo) GetSessionByID(_ context.Context, id string) (*sessionDomain.Session, error) {
	s, ok := m.sessions[id]
	if !ok {
		return nil, sessionDomain.ErrSessionNotFound
	}
	return s, nil
}
func (m *mockSessionRepo) SetAvailability(_ context.Context, _ *sessionDomain.Availability) error {
	return nil
}
func (m *mockSessionRepo) SetDaySlots(_ context.Context, _ string, _ int, _ []sessionDomain.AvailabilitySlot) error {
	return nil
}
func (m *mockSessionRepo) GetAvailability(_ context.Context, _ string) ([]sessionDomain.Availability, error) {
	return nil, nil
}
func (m *mockSessionRepo) SetWeeklyAvailability(_ context.Context, _ string, _ *sessionDomain.SetWeeklyAvailabilityRequest) error {
	return nil
}
func (m *mockSessionRepo) GetFullAvailability(_ context.Context, _ string) (*sessionDomain.FullAvailabilityResponse, error) {
	return &sessionDomain.FullAvailabilityResponse{}, nil
}
func (m *mockSessionRepo) GetAvailabilitySettings(_ context.Context, _ string) (*sessionDomain.AvailabilitySettingDTO, error) {
	return &sessionDomain.AvailabilitySettingDTO{Timezone: "UTC"}, nil
}
func (m *mockSessionRepo) GetAvailabilityOverrides(_ context.Context, _ string) ([]sessionDomain.AvailabilityOverrideDTO, error) {
	return nil, nil
}
func (m *mockSessionRepo) AddAvailabilityOverride(_ context.Context, _ string, override *sessionDomain.AvailabilityOverrideDTO) (*sessionDomain.AvailabilityOverrideDTO, error) {
	return override, nil
}
func (m *mockSessionRepo) DeleteAvailabilityOverride(_ context.Context, _, _ string) error {
	return nil
}
func (m *mockSessionRepo) HasOverlap(_ context.Context, _, _, _, _, _ string) (bool, error) {
	return false, nil
}
func (m *mockSessionRepo) IsWithinAvailability(_ context.Context, _ string, _ int, _, _ string) (bool, error) {
	return true, nil
}
func (m *mockSessionRepo) GetMonthlySessionCount(_ context.Context, _ string, _ int, _ time.Month) (int64, error) {
	return 0, nil
}
func (m *mockSessionRepo) DeductPackageCredit(_ context.Context, _, _ string) error {
	return nil
}
func (m *mockSessionRepo) GetMentorTimezone(_ context.Context, _ string) (string, error) {
	return "UTC", nil
}
func (m *mockSessionRepo) BookSession(_ context.Context, _ *sessionDomain.Session) error { return nil }
func (m *mockSessionRepo) GetUserSessions(_ context.Context, _, _ string, _ sessionDomain.ListOptions) ([]sessionDomain.Session, error) {
	return nil, nil
}
func (m *mockSessionRepo) UpdateSessionStatus(_ context.Context, _, _, _ string, _ *time.Time, _ int64) error {
	return nil
}
func (m *mockSessionRepo) UpdateSessionMeetingLink(_ context.Context, _, _ string) error {
	return nil
}
func (m *mockSessionRepo) RescheduleSession(_ context.Context, _ string, _ *sessionDomain.Session) error {
	return nil
}
func (m *mockSessionRepo) AddParticipant(_ context.Context, _ *sessionDomain.SessionParticipant) error {
	return nil
}
func (m *mockSessionRepo) RemoveParticipant(_ context.Context, _, _ string) error {
	return nil
}
func (m *mockSessionRepo) GetParticipants(_ context.Context, _ string) ([]sessionDomain.SessionParticipant, error) {
	return nil, nil
}
func (m *mockSessionRepo) ListGroupSessions(_ context.Context, _ string) ([]sessionDomain.Session, error) {
	return nil, nil
}
func (m *mockSessionRepo) GetParticipantCount(_ context.Context, _ string) (int64, error) {
	return 0, nil
}
func (m *mockSessionRepo) CreateRecurringSeries(_ context.Context, _ *sessionDomain.RecurringSession) error {
	return nil
}
func (m *mockSessionRepo) GetRecurringSeries(_ context.Context, _ string) (*sessionDomain.RecurringSession, error) {
	return nil, nil
}
func (m *mockSessionRepo) SavePrework(_ context.Context, _ *sessionDomain.SessionPrework) error {
	return nil
}
func (m *mockSessionRepo) GetPrework(_ context.Context, _ string) (*sessionDomain.SessionPrework, error) {
	return nil, nil
}
func (m *mockSessionRepo) CreateGoal(_ context.Context, _ *sessionDomain.SessionGoal) error {
	return nil
}
func (m *mockSessionRepo) GetGoals(_ context.Context, _ string) ([]sessionDomain.SessionGoal, error) {
	return nil, nil
}
func (m *mockSessionRepo) UpdateGoalScore(_ context.Context, _ string, _ bool, _ int) error {
	return nil
}
func (m *mockSessionRepo) SaveNote(_ context.Context, _ *sessionDomain.SessionNote) error {
	return nil
}
func (m *mockSessionRepo) GetNotes(_ context.Context, _ string) ([]sessionDomain.SessionNote, error) {
	return nil, nil
}
func (m *mockSessionRepo) SaveVector(_ context.Context, _, _, _ string) error { return nil }
func (m *mockSessionRepo) SearchVectors(_ context.Context, _ string, _ []float64, _ int) ([]string, error) {
	return nil, nil
}
func (m *mockSessionRepo) SetCancellationPolicy(_ context.Context, _ *sessionDomain.CancellationPolicy) error {
	return nil
}
func (m *mockSessionRepo) GetCancellationPolicy(_ context.Context, _ string) (*sessionDomain.CancellationPolicy, error) {
	return nil, nil
}
func (m *mockSessionRepo) SaveQuickFeedback(_ context.Context, _, _ string, _ int) error {
	return nil
}
func (m *mockSessionRepo) GetQuickFeedback(_ context.Context, _ string) ([]models.QuickFeedback, error) {
	return nil, nil
}
func (m *mockSessionRepo) SaveAgenda(_ context.Context, sessionID, title string, items []sessionDomain.CreateAgendaItemRequest) (*sessionDomain.AgendaDTO, error) {
	return &sessionDomain.AgendaDTO{SessionID: sessionID, Title: title}, nil
}
func (m *mockSessionRepo) GetAgenda(_ context.Context, sessionID string) (*sessionDomain.AgendaDTO, error) {
	return &sessionDomain.AgendaDTO{SessionID: sessionID}, nil
}
func (m *mockSessionRepo) CompleteAgendaItem(_ context.Context, itemID string, completed bool) error {
	return nil
}
func (m *mockSessionRepo) SaveWorkspace(_ context.Context, sessionID, editorID string, req *sessionDomain.UpdateWorkspaceRequest) (*sessionDomain.WorkspaceDTO, error) {
	return &sessionDomain.WorkspaceDTO{SessionID: sessionID}, nil
}
func (m *mockSessionRepo) GetWorkspace(_ context.Context, sessionID string) (*sessionDomain.WorkspaceDTO, error) {
	return &sessionDomain.WorkspaceDTO{SessionID: sessionID}, nil
}


// ---- Mock review repository ----

type mockReviewRepo struct {
	reviews   map[string]*reviewDomain.Review
	templates []reviewDomain.ResponseTemplate
}

func newMockReviewRepo() *mockReviewRepo {
	return &mockReviewRepo{
		reviews: make(map[string]*reviewDomain.Review),
		templates: []reviewDomain.ResponseTemplate{
			{ID: "t1", Category: "general", Title: "Thank you", TemplateText: "Thank you for your kind words!"},
			{ID: "t2", Category: "expertise", Title: "Expertise", TemplateText: "I'm glad my expertise was helpful."},
		},
	}
}

func (m *mockReviewRepo) CreateReview(_ context.Context, r *reviewDomain.Review) error {
	r.ID = "rev-" + r.SessionID + "-" + r.ReviewerID
	m.reviews[r.ID] = r
	return nil
}
func (m *mockReviewRepo) GetReviewsByUser(_ context.Context, userID string, _, _ int) ([]reviewDomain.Review, error) {
	var result []reviewDomain.Review
	for _, r := range m.reviews {
		if r.RevieweeID == userID {
			result = append(result, *r)
		}
	}
	return result, nil
}
func (m *mockReviewRepo) GetReviewBySession(_ context.Context, sessionID, reviewerID string) (*reviewDomain.Review, error) {
	for _, r := range m.reviews {
		if r.SessionID == sessionID && r.ReviewerID == reviewerID {
			return r, nil
		}
	}
	return nil, reviewDomain.ErrReviewNotFound
}
func (m *mockReviewRepo) GetReviewByID(_ context.Context, id string) (*reviewDomain.Review, error) {
	r, ok := m.reviews[id]
	if !ok {
		return nil, reviewDomain.ErrReviewNotFound
	}
	return r, nil
}
func (m *mockReviewRepo) AddMentorReply(_ context.Context, id, reply string) error {
	r, ok := m.reviews[id]
	if !ok {
		return reviewDomain.ErrReviewNotFound
	}
	r.MentorReply = reply
	return nil
}
func (m *mockReviewRepo) FlagReview(_ context.Context, id, reason string) error {
	r, ok := m.reviews[id]
	if !ok {
		return reviewDomain.ErrReviewNotFound
	}
	r.IsFlagged = true
	r.FlagReason = reason
	return nil
}
func (m *mockReviewRepo) RecalculateUserRating(_ context.Context, _ string) error { return nil }
func (m *mockReviewRepo) HasReviewedSession(_ context.Context, sessionID, reviewerID string) (bool, error) {
	for _, r := range m.reviews {
		if r.SessionID == sessionID && r.ReviewerID == reviewerID {
			return true, nil
		}
	}
	return false, nil
}
func (m *mockReviewRepo) GetSuggestedTemplates(_ context.Context, _ []float64, topK int) ([]reviewDomain.ResponseTemplate, error) {
	if topK > len(m.templates) {
		topK = len(m.templates)
	}
	return m.templates[:topK], nil
}

// ---- Test helpers ----

func completedSession(sessionID, mentorID, menteeID string) *sessionDomain.Session {
	return &sessionDomain.Session{
		ID:       sessionID,
		MentorID: mentorID,
		MenteeID: menteeID,
		Status:   "completed",
	}
}

// ---- Tests ----

func TestSubmitReview_Success(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	sessionRepo.sessions["sess-1"] = completedSession("sess-1", "mentor-1", "mentee-1")

	rev, err := uc.SubmitReview(ctx, "mentee-1", &reviewDomain.CreateReviewRequest{
		SessionID:           "sess-1",
		RevieweeID:          "mentor-1",
		Rating:              5,
		RatingCommunication: 4,
		Comment:             "Excellent session!",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rev.Rating != 5 {
		t.Errorf("expected rating 5, got %d", rev.Rating)
	}
	if rev.RevieweeID != "mentor-1" {
		t.Errorf("expected reviewee mentor-1, got %s", rev.RevieweeID)
	}
}

func TestSubmitReview_InvalidRating(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	sessionRepo.sessions["sess-1"] = completedSession("sess-1", "mentor-1", "mentee-1")

	_, err := uc.SubmitReview(ctx, "mentee-1", &reviewDomain.CreateReviewRequest{
		SessionID: "sess-1",
		Rating:    6, // invalid
	})
	if err == nil {
		t.Error("expected error for rating > 5")
	}
}

func TestSubmitReview_NotCompleted(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	sessionRepo.sessions["sess-2"] = &sessionDomain.Session{
		ID: "sess-2", MentorID: "mentor-1", MenteeID: "mentee-1", Status: "scheduled",
	}

	_, err := uc.SubmitReview(ctx, "mentee-1", &reviewDomain.CreateReviewRequest{
		SessionID: "sess-2",
		Rating:    4,
	})
	if !errors.Is(err, reviewDomain.ErrUncompletedSession) {
		t.Errorf("expected ErrUncompletedSession, got %v", err)
	}
}

func TestSubmitReview_NotParticipant(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	sessionRepo.sessions["sess-3"] = completedSession("sess-3", "mentor-1", "mentee-1")

	_, err := uc.SubmitReview(ctx, "outsider-99", &reviewDomain.CreateReviewRequest{
		SessionID: "sess-3",
		Rating:    3,
	})
	if !errors.Is(err, reviewDomain.ErrInvalidParticipant) {
		t.Errorf("expected ErrInvalidParticipant, got %v", err)
	}
}

func TestSubmitReview_DuplicateBlocked(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	sessionRepo.sessions["sess-4"] = completedSession("sess-4", "mentor-1", "mentee-1")

	_, err := uc.SubmitReview(ctx, "mentee-1", &reviewDomain.CreateReviewRequest{
		SessionID: "sess-4", Rating: 5, Comment: "Great!",
	})
	if err != nil {
		t.Fatalf("first review unexpected error: %v", err)
	}

	_, err = uc.SubmitReview(ctx, "mentee-1", &reviewDomain.CreateReviewRequest{
		SessionID: "sess-4", Rating: 4, Comment: "Again!",
	})
	if !errors.Is(err, reviewDomain.ErrDuplicateReview) {
		t.Errorf("expected ErrDuplicateReview, got %v", err)
	}
}

func TestReplyReview_Success(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	sessionRepo.sessions["sess-5"] = completedSession("sess-5", "mentor-1", "mentee-1")
	_, _ = uc.SubmitReview(ctx, "mentee-1", &reviewDomain.CreateReviewRequest{
		SessionID: "sess-5", Rating: 4, Comment: "Very helpful!",
	})

	// Find the created review ID
	var reviewID string
	for id := range reviewRepo.reviews {
		reviewID = id
	}

	rev, err := uc.ReplyReview(ctx, reviewID, "mentor-1", &reviewDomain.ReplyReviewRequest{
		Reply: "Thank you for your feedback!",
	})
	if err != nil {
		t.Fatalf("unexpected error on reply: %v", err)
	}
	if rev.MentorReply != "Thank you for your feedback!" {
		t.Errorf("unexpected reply text: %s", rev.MentorReply)
	}
}

func TestReplyReview_WrongMentor(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	sessionRepo.sessions["sess-6"] = completedSession("sess-6", "mentor-1", "mentee-1")
	_, _ = uc.SubmitReview(ctx, "mentee-1", &reviewDomain.CreateReviewRequest{
		SessionID: "sess-6", Rating: 3, Comment: "Average.",
	})

	var reviewID string
	for id := range reviewRepo.reviews {
		reviewID = id
	}

	_, err := uc.ReplyReview(ctx, reviewID, "mentor-99", &reviewDomain.ReplyReviewRequest{
		Reply: "Impersonator reply",
	})
	if !errors.Is(err, reviewDomain.ErrMentorReplyForbidden) {
		t.Errorf("expected ErrMentorReplyForbidden, got %v", err)
	}
}

func TestFlagReview_EmptyReason(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	err := uc.FlagReview(ctx, "nonexistent", "")
	if err == nil {
		t.Error("expected error for empty flag reason")
	}
}

func TestSuggestReplyTemplates(t *testing.T) {
	sessionRepo := newMockSessionRepo()
	reviewRepo := newMockReviewRepo()
	uc := NewReviewUsecase(reviewRepo, sessionRepo)
	ctx := context.Background()

	sessionRepo.sessions["sess-7"] = completedSession("sess-7", "mentor-1", "mentee-1")
	_, _ = uc.SubmitReview(ctx, "mentee-1", &reviewDomain.CreateReviewRequest{
		SessionID: "sess-7", Rating: 5, Comment: "Brilliant mentorship expertise session",
	})
	var reviewID string
	for id := range reviewRepo.reviews {
		reviewID = id
	}

	templates, err := uc.SuggestReplyTemplates(ctx, reviewID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(templates) == 0 {
		t.Error("expected at least one suggested template")
	}
}
