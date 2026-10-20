package domain

import (
	"context"
	"time"
)

type RequestAsyncTeardownRequest struct {
	MentorID       string `json:"mentor_id"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	RepoOrAssetURL string `json:"repo_or_asset_url"`
	PriceCents     int64  `json:"price_cents"`
}

type DeliverAsyncTeardownRequest struct {
	VideoResponseURL string `json:"video_response_url"`
	FeedbackText     string `json:"feedback_text"`
}

type RateAsyncTeardownRequest struct {
	Rating int `json:"rating"` // 1-5
}

type AsyncTeardownDTO struct {
	ID               string     `json:"id"`
	MenteeID         string     `json:"mentee_id"`
	MentorID         string     `json:"mentor_id"`
	Title            string     `json:"title"`
	Description      string     `json:"description"`
	RepoOrAssetURL   string     `json:"repo_or_asset_url"`
	VideoResponseURL string     `json:"video_response_url,omitempty"`
	FeedbackText     string     `json:"feedback_text,omitempty"`
	Status           string     `json:"status"` // "requested", "in_progress", "completed", "rejected"
	PriceCents       int64      `json:"price_cents"`
	Rating           int        `json:"rating,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	CompletedAt      *time.Time `json:"completed_at,omitempty"`
}

type AsyncTeardownRepository interface {
	CreateTeardown(ctx context.Context, t *AsyncTeardownDTO) error
	GetTeardownByID(ctx context.Context, id string) (*AsyncTeardownDTO, error)
	ListTeardowns(ctx context.Context, userID, role, status string) ([]AsyncTeardownDTO, error)
	DeliverTeardown(ctx context.Context, id, videoURL, feedback string) error
	RateTeardown(ctx context.Context, id string, rating int) error
}

type AsyncTeardownUsecase interface {
	RequestTeardown(ctx context.Context, menteeID string, req *RequestAsyncTeardownRequest) (*AsyncTeardownDTO, error)
	GetTeardown(ctx context.Context, userID, id string) (*AsyncTeardownDTO, error)
	ListTeardowns(ctx context.Context, userID, role, status string) ([]AsyncTeardownDTO, error)
	DeliverTeardown(ctx context.Context, mentorID, id string, req *DeliverAsyncTeardownRequest) error
	RateTeardown(ctx context.Context, menteeID, id string, req *RateAsyncTeardownRequest) error
}
