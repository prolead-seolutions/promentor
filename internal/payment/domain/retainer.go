package domain

import (
	"context"
	"time"
)

type SubscribeRetainerRequest struct {
	MentorID               string `json:"mentor_id"`
	MonthlyFeeCents        int64  `json:"monthly_fee_cents"`
	WeeklyMinutesAllocated int    `json:"weekly_minutes_allocated"`
	SLAResponseHours       int    `json:"sla_response_hours"`
}

type SetCoMentorSplitRequest struct {
	SessionID        string `json:"session_id"`
	CoMentorID       string `json:"co_mentor_id"`
	SplitPercentLead int    `json:"split_percent_lead"`
	SplitPercentCo   int    `json:"split_percent_co"`
}

type RetainerDTO struct {
	ID                     string    `json:"id"`
	MenteeID               string    `json:"mentee_id"`
	MentorID               string    `json:"mentor_id"`
	MonthlyFeeCents        int64     `json:"monthly_fee_cents"`
	WeeklyMinutesAllocated int       `json:"weekly_minutes_allocated"`
	WeeklyMinutesUsed      int       `json:"weekly_minutes_used"`
	SLAResponseHours       int       `json:"sla_response_hours"`
	Status                 string    `json:"status"`
	CurrentPeriodStart     time.Time `json:"current_period_start"`
	CurrentPeriodEnd       time.Time `json:"current_period_end"`
	CreatedAt              time.Time `json:"created_at"`
}

type CoMentorSplitDTO struct {
	ID               string    `json:"id"`
	SessionID        string    `json:"session_id"`
	LeadMentorID     string    `json:"lead_mentor_id"`
	CoMentorID       string    `json:"co_mentor_id"`
	SplitPercentLead int       `json:"split_percent_lead"`
	SplitPercentCo   int       `json:"split_percent_co"`
	CreatedAt        time.Time `json:"created_at"`
}

type RetainerRepository interface {
	CreateRetainer(ctx context.Context, r *RetainerDTO) error
	GetRetainerByID(ctx context.Context, id string) (*RetainerDTO, error)
	ListRetainers(ctx context.Context, userID, role string) ([]RetainerDTO, error)
	CancelRetainer(ctx context.Context, id string) error

	CreateCoMentorSplit(ctx context.Context, split *CoMentorSplitDTO) error
	GetCoMentorSplitBySessionID(ctx context.Context, sessionID string) (*CoMentorSplitDTO, error)
}

type RetainerUsecase interface {
	SubscribeRetainer(ctx context.Context, menteeID string, req *SubscribeRetainerRequest) (*RetainerDTO, error)
	ListMyRetainers(ctx context.Context, userID, role string) ([]RetainerDTO, error)
	CancelRetainer(ctx context.Context, userID, retainerID string) error

	SetCoMentorSplit(ctx context.Context, leadMentorID string, req *SetCoMentorSplitRequest) (*CoMentorSplitDTO, error)
	GetCoMentorSplit(ctx context.Context, sessionID string) (*CoMentorSplitDTO, error)
}
