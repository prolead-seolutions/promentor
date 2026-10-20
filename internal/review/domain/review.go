package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrReviewNotFound       = errors.New("review not found")
	ErrUncompletedSession   = errors.New("reviews can only be submitted for completed sessions")
	ErrInvalidParticipant   = errors.New("you can only review sessions you participated in")
	ErrDuplicateReview      = errors.New("you have already reviewed this session")
	ErrMentorReplyForbidden = errors.New("only the reviewee mentor can reply to this review")
)

type Review struct {
	ID                  string     `json:"id"`
	SessionID           string     `json:"session_id"`
	ReviewerID          string     `json:"reviewer_id"`
	RevieweeID          string     `json:"reviewee_id"`
	Rating              int        `json:"rating"` // 1 to 5
	RatingCommunication int        `json:"rating_communication"`
	RatingExpertise     int        `json:"rating_expertise"`
	RatingPreparedness  int        `json:"rating_preparedness"`
	RatingValue         int        `json:"rating_value"`
	Comment             string     `json:"comment"`
	MentorReply         string     `json:"mentor_reply,omitempty"`
	MentorRepliedAt     *time.Time `json:"mentor_replied_at,omitempty"`
	IsVerified          bool       `json:"is_verified"`
	VideoTestimonialURL string     `json:"video_testimonial_url,omitempty"`
	IsFlagged           bool       `json:"is_flagged,omitempty"`
	FlagReason          string     `json:"flag_reason,omitempty"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

type ResponseTemplate struct {
	ID           string `json:"id"`
	Category     string `json:"category"`
	Title        string `json:"title"`
	TemplateText string `json:"template_text"`
}

type CreateReviewRequest struct {
	SessionID           string `json:"session_id"`
	RevieweeID          string `json:"reviewee_id"`
	Rating              int    `json:"rating"`
	RatingCommunication int    `json:"rating_communication,omitempty"`
	RatingExpertise     int    `json:"rating_expertise,omitempty"`
	RatingPreparedness  int    `json:"rating_preparedness,omitempty"`
	RatingValue         int    `json:"rating_value,omitempty"`
	Comment             string `json:"comment"`
	VideoTestimonialURL string `json:"video_testimonial_url,omitempty"`
}

type ReplyReviewRequest struct {
	Reply string `json:"reply"`
}

type FlagReviewRequest struct {
	Reason string `json:"reason"`
}

type ReviewRepository interface {
	CreateReview(ctx context.Context, r *Review) error
	GetReviewsByUser(ctx context.Context, userID string, limit, offset int) ([]Review, error)
	GetReviewBySession(ctx context.Context, sessionID, reviewerID string) (*Review, error)
	GetReviewByID(ctx context.Context, id string) (*Review, error)
	AddMentorReply(ctx context.Context, id, reply string) error
	FlagReview(ctx context.Context, id, reason string) error
	RecalculateUserRating(ctx context.Context, userID string) error
	HasReviewedSession(ctx context.Context, sessionID, reviewerID string) (bool, error)
	GetSuggestedTemplates(ctx context.Context, queryVec []float64, topK int) ([]ResponseTemplate, error)
}

type ReviewUsecase interface {
	SubmitReview(ctx context.Context, reviewerID string, req *CreateReviewRequest) (*Review, error)
	ReplyReview(ctx context.Context, reviewID, mentorID string, req *ReplyReviewRequest) (*Review, error)
	GetUserReviews(ctx context.Context, userID string, limit, offset int) ([]Review, error)
	GetSessionReview(ctx context.Context, sessionID, reviewerID string) (*Review, error)
	FlagReview(ctx context.Context, id, reason string) error
	SuggestReplyTemplates(ctx context.Context, reviewID string) ([]ResponseTemplate, error)
}
