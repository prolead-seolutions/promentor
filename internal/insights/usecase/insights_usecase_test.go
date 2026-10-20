package usecase_test

import (
	"context"
	"testing"

	"promentor/internal/insights/domain"
	"promentor/internal/insights/usecase"
	"promentor/pkg/vector"
)

type mockInsightsRepo struct {
	mentorVec     []float64
	goalVec       []float64
	demandVec     []float64
	sessionVecs   map[string][]float64
	noteText      string
	goalHistory   []float64
	contentItems  []domain.FeedItem
	contentVecs   [][]float64
	upsertedScore *domain.FitScore
}

func (m *mockInsightsRepo) GetProfileSkillVector(ctx context.Context, mentorID string) ([]float64, error) {
	return m.mentorVec, nil
}

func (m *mockInsightsRepo) GetGoalVector(ctx context.Context, menteeID string) ([]float64, error) {
	return m.goalVec, nil
}

func (m *mockInsightsRepo) GetFitScore(ctx context.Context, mentorID, menteeID string) (*domain.FitScore, error) {
	return m.upsertedScore, nil
}

func (m *mockInsightsRepo) UpsertFitScore(ctx context.Context, score *domain.FitScore) error {
	m.upsertedScore = score
	return nil
}

func (m *mockInsightsRepo) GetAggregateSearchDemandVector(ctx context.Context) ([]float64, error) {
	return m.demandVec, nil
}

func (m *mockInsightsRepo) GetSessionNoteVectors(ctx context.Context, sessionID string) ([][]float64, error) {
	if v, ok := m.sessionVecs[sessionID]; ok {
		return [][]float64{v}, nil
	}
	return nil, nil
}

func (m *mockInsightsRepo) GetAllSessionNoteVectors(ctx context.Context) (map[string][]float64, error) {
	return m.sessionVecs, nil
}

func (m *mockInsightsRepo) GetContentVectors(ctx context.Context, limit int) ([]domain.FeedItem, [][]float64, error) {
	return m.contentItems, m.contentVecs, nil
}

func (m *mockInsightsRepo) UpsertContentVector(ctx context.Context, contentID string, vec []float64) error {
	return nil
}

func (m *mockInsightsRepo) GetGoalCompletionHistory(ctx context.Context, mentorID string) ([]float64, error) {
	return m.goalHistory, nil
}

func (m *mockInsightsRepo) GetSessionNoteText(ctx context.Context, sessionID string) (string, error) {
	return m.noteText, nil
}

func TestComputeFitScore(t *testing.T) {
	ctx := context.Background()
	mockRepo := &mockInsightsRepo{
		mentorVec: vector.SimpleEmbedder("go golang backend system design", vector.DefaultVectorDim),
		goalVec:   vector.SimpleEmbedder("go backend systems", vector.DefaultVectorDim),
	}
	uc := usecase.NewInsightsUsecase(mockRepo)

	fs, err := uc.ComputeFitScore(ctx, "mentor-1", "mentee-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fs == nil {
		t.Fatal("expected fit score, got nil")
	}
	if fs.Score <= 0 {
		t.Errorf("expected positive score, got %f", fs.Score)
	}
	if fs.Label == "" {
		t.Error("expected non-empty label")
	}
	if mockRepo.upsertedScore == nil {
		t.Error("expected fit score to be persisted in repo")
	}
}

func TestGetProfileGaps(t *testing.T) {
	ctx := context.Background()
	demand := make([]float64, vector.DefaultVectorDim)
	demand[0] = 0.9 // high demand for index 0
	mentor := make([]float64, vector.DefaultVectorDim)
	mentor[0] = 0.1 // weak on index 0

	mockRepo := &mockInsightsRepo{
		mentorVec: mentor,
		demandVec: demand,
	}
	uc := usecase.NewInsightsUsecase(mockRepo)

	gaps, err := uc.GetProfileGaps(ctx, "mentor-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(gaps) == 0 {
		t.Fatal("expected profile gaps, got none")
	}
	if gaps[0].DemandScore <= 0 {
		t.Errorf("expected positive gap demand score, got %f", gaps[0].DemandScore)
	}
}

func TestGetSimilarSessions(t *testing.T) {
	ctx := context.Background()
	v1 := vector.SimpleEmbedder("distributed systems and concurrency in Go", vector.DefaultVectorDim)
	v2 := vector.SimpleEmbedder("distributed systems consensus raft", vector.DefaultVectorDim)
	v3 := vector.SimpleEmbedder("frontend react css styling", vector.DefaultVectorDim)

	mockRepo := &mockInsightsRepo{
		sessionVecs: map[string][]float64{
			"s1": v1,
			"s2": v2,
			"s3": v3,
		},
	}
	uc := usecase.NewInsightsUsecase(mockRepo)

	sims, err := uc.GetSimilarSessions(ctx, "s1", 2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(sims) == 0 {
		t.Fatal("expected similar sessions, got 0")
	}
	if sims[0].SessionID != "s2" {
		t.Errorf("expected s2 to be most similar to s1, got %s", sims[0].SessionID)
	}
}

func TestGetPersonalisedFeed(t *testing.T) {
	ctx := context.Background()
	goalVec := vector.SimpleEmbedder("cloud microservices kubernetes", vector.DefaultVectorDim)
	itemVec1 := vector.SimpleEmbedder("kubernetes container orchestration", vector.DefaultVectorDim)
	itemVec2 := vector.SimpleEmbedder("watercolor painting basics", vector.DefaultVectorDim)

	mockRepo := &mockInsightsRepo{
		goalVec: goalVec,
		contentItems: []domain.FeedItem{
			{ContentID: "c1", Title: "Kubernetes Guide"},
			{ContentID: "c2", Title: "Art Tutorial"},
		},
		contentVecs: [][]float64{itemVec1, itemVec2},
	}
	uc := usecase.NewInsightsUsecase(mockRepo)

	feed, err := uc.GetPersonalisedFeed(ctx, "user-1", 10)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(feed) != 2 {
		t.Fatalf("expected 2 feed items, got %d", len(feed))
	}
	if feed[0].ContentID != "c1" {
		t.Errorf("expected c1 to rank first for cloud goals, got %s", feed[0].ContentID)
	}
}

func TestGetGoalCompletionEstimate(t *testing.T) {
	ctx := context.Background()
	mockRepo := &mockInsightsRepo{
		goalHistory: []float64{0.9, 0.8, 1.0, 0.9},
	}
	uc := usecase.NewInsightsUsecase(mockRepo)

	est, err := uc.GetGoalCompletionEstimate(ctx, "mentor-1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if est.EstimatedLikelihood < 0.85 {
		t.Errorf("expected estimated likelihood >= 0.85, got %f", est.EstimatedLikelihood)
	}
}

func TestGetAutoTags(t *testing.T) {
	ctx := context.Background()
	mockRepo := &mockInsightsRepo{
		noteText: "Discussed code architecture system design and database indexing with algorithms",
	}
	uc := usecase.NewInsightsUsecase(mockRepo)

	tags, err := uc.GetAutoTags(ctx, "s1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tags) == 0 {
		t.Fatal("expected auto-tags, got none")
	}
	if tags[0].Tag != "technical_deep_dive" {
		t.Errorf("expected technical_deep_dive, got %s", tags[0].Tag)
	}
}

func TestGetSentimentDensity(t *testing.T) {
	ctx := context.Background()
	mockRepo := &mockInsightsRepo{
		noteText: "Excellent progress! Great collaboration and fantastic achievements in the milestone.",
	}
	uc := usecase.NewInsightsUsecase(mockRepo)

	sd, err := uc.GetSentimentDensity(ctx, "s1")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if sd.Label != "positive" {
		t.Errorf("expected positive label, got %s", sd.Label)
	}
}
