// Package domain defines the interfaces and types for the AI-powered insights engine.
// All computations are performed locally using pkg/vector — zero external AI dependency.
package domain

import "context"

// FitScore represents the computed vector similarity between a mentor and mentee.
type FitScore struct {
	MentorID string  `json:"mentor_id"`
	MenteeID string  `json:"mentee_id"`
	Score    float64 `json:"score"` // cosine similarity 0.0–1.0
	Label    string  `json:"label"` // "excellent", "good", "fair"
}

// ProfileGap represents a skill in demand that a mentor is missing.
type ProfileGap struct {
	Skill          string  `json:"skill"`
	DemandScore    float64 `json:"demand_score"`
	SuggestedAction string `json:"suggested_action"`
}

// SimilarSession represents a past session with a similarity score.
type SimilarSession struct {
	SessionID string  `json:"session_id"`
	Score     float64 `json:"score"`
	Topic     string  `json:"topic"`
}

// FeedItem is a ranked content item for the personalised feed.
type FeedItem struct {
	ContentID string  `json:"content_id"`
	Score     float64 `json:"score"`
	Title     string  `json:"title"`
}

// GoalEstimate predicts the likelihood that a goal will be completed.
type GoalEstimate struct {
	MentorID          string  `json:"mentor_id"`
	EstimatedLikelihood float64 `json:"estimated_likelihood"` // 0.0–1.0
	Basis             string  `json:"basis"`
}

// AutoTag is a topic label auto-assigned to a session via nearest-centroid classification.
type AutoTag struct {
	Tag        string  `json:"tag"`
	Confidence float64 `json:"confidence"`
}

// SentimentDensity summarises the emotional tone of session notes.
type SentimentDensity struct {
	SessionID    string  `json:"session_id"`
	PositiveScore float64 `json:"positive_score"`
	NegativeScore float64 `json:"negative_score"`
	Label        string  `json:"label"` // "positive", "neutral", "needs_follow_up"
}

// InsightsRepository defines read-only data access for insight computations.
type InsightsRepository interface {
	GetProfileSkillVector(ctx context.Context, userID string) ([]float64, error)
	GetGoalVector(ctx context.Context, userID string) ([]float64, error)
	GetSessionNoteVectors(ctx context.Context, sessionID string) ([][]float64, error)
	GetAllSessionNoteVectors(ctx context.Context) (map[string][]float64, error) // sessionID → centroid vec
	GetGoalCompletionHistory(ctx context.Context, mentorID string) ([]float64, error) // slice of avg goal scores
	GetContentVectors(ctx context.Context, limit int) ([]FeedItem, [][]float64, error)
	GetSessionNoteText(ctx context.Context, sessionID string) (string, error)
	GetFitScore(ctx context.Context, mentorID, menteeID string) (*FitScore, error)
	UpsertFitScore(ctx context.Context, fs *FitScore) error
	GetAggregateSearchDemandVector(ctx context.Context) ([]float64, error)
	UpsertContentVector(ctx context.Context, contentID string, vec []float64) error
}

// InsightsUsecase is the AI-insights service interface.
type InsightsUsecase interface {
	ComputeFitScore(ctx context.Context, mentorID, menteeID string) (*FitScore, error)
	GetProfileGaps(ctx context.Context, mentorID string) ([]ProfileGap, error)
	GetSimilarSessions(ctx context.Context, sessionID string, topK int) ([]SimilarSession, error)
	GetPersonalisedFeed(ctx context.Context, userID string, limit int) ([]FeedItem, error)
	GetGoalCompletionEstimate(ctx context.Context, mentorID string) (*GoalEstimate, error)
	GetAutoTags(ctx context.Context, sessionID string) ([]AutoTag, error)
	GetSentimentDensity(ctx context.Context, sessionID string) (*SentimentDensity, error)
}
