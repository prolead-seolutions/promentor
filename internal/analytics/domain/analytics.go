package domain

import (
	"context"
	"time"

	"promentor/pkg/models"
)

type RecordFunnelEventInput struct {
	SessionID string `json:"session_id,omitempty"`
	EventType string `json:"event_type"` // 'search', 'profile_view', 'slot_select', 'payment_start', 'confirm'
	Metadata  string `json:"metadata,omitempty"`
}

type UserGrowthAnalytics struct {
	UserID            string    `json:"user_id"`
	TotalSessions     int64     `json:"total_sessions"`
	CompletedSessions int64     `json:"completed_sessions"`
	TotalHours        float64   `json:"total_hours"`
	GoalsAchieved     int64     `json:"goals_achieved"`
	MemberSince       time.Time `json:"member_since"`
}

type PlatformHealthMetrics struct {
	TotalUsers         int64   `json:"total_users"`
	TotalMentors       int64   `json:"total_mentors"`
	TotalMentees       int64   `json:"total_mentees"`
	TotalSessions      int64   `json:"total_sessions"`
	GMVCents           int64   `json:"gmv_cents"`
	DisputeRatePercent float64 `json:"dispute_rate_percent"`
}

type FunnelMetrics struct {
	Searches     int64   `json:"searches"`
	ProfileViews int64   `json:"profile_views"`
	SlotSelects  int64   `json:"slot_selects"`
	PaymentStarts int64  `json:"payment_starts"`
	Confirms     int64   `json:"confirms"`
	ConversionRate float64 `json:"conversion_rate_percent"`
}

type ContentAnalytics struct {
	ContentID   string `json:"content_id"`
	ViewsCount  int64  `json:"views_count"`
	LikesCount  int64  `json:"likes_count"`
	CommentsCount int64 `json:"comments_count"`
}

type AnalyticsRepository interface {
	RecordFunnelEvent(ctx context.Context, ev *models.FunnelEvent) error
	GetFunnelCounts(ctx context.Context) (*FunnelMetrics, error)
	GetUserGrowth(ctx context.Context, userID string) (*UserGrowthAnalytics, error)
	GetPlatformHealth(ctx context.Context) (*PlatformHealthMetrics, error)
	RecordContentView(ctx context.Context, contentID, userID string) error
	GetContentAnalytics(ctx context.Context, contentID string) (*ContentAnalytics, error)
	GetActiveExperiment(ctx context.Context, name string) (*models.Experiment, error)
}

type AnalyticsUsecase interface {
	RecordFunnelEvent(ctx context.Context, userID string, input RecordFunnelEventInput) error
	GetFunnelMetrics(ctx context.Context) (*FunnelMetrics, error)
	GetUserGrowth(ctx context.Context, userID string) (*UserGrowthAnalytics, error)
	GetPlatformHealth(ctx context.Context) (*PlatformHealthMetrics, error)
	RecordContentView(ctx context.Context, contentID, userID string) error
	GetContentAnalytics(ctx context.Context, contentID string) (*ContentAnalytics, error)
	GetVariant(ctx context.Context, experimentName, userID string) (string, error)
}
