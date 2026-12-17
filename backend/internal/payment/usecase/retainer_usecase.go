package usecase

import (
	"context"
	"errors"
	"time"

	"promentor/internal/payment/domain"
)

type retainerUsecase struct {
	repo domain.RetainerRepository
}

// NewRetainerUsecase creates a new Retainer & Co-Mentorship usecase.
func NewRetainerUsecase(repo domain.RetainerRepository) domain.RetainerUsecase {
	return &retainerUsecase{repo: repo}
}

func (u *retainerUsecase) SubscribeRetainer(ctx context.Context, menteeID string, req *domain.SubscribeRetainerRequest) (*domain.RetainerDTO, error) {
	if menteeID == "" {
		return nil, errors.New("unauthorized: mentee ID is required")
	}
	if req.MentorID == "" {
		return nil, errors.New("mentor_id is required")
	}
	if req.MentorID == menteeID {
		return nil, errors.New("cannot subscribe to a retainer with yourself")
	}
	if req.MonthlyFeeCents <= 0 {
		return nil, errors.New("monthly_fee_cents must be greater than zero")
	}

	allocatedMins := req.WeeklyMinutesAllocated
	if allocatedMins <= 0 {
		allocatedMins = 60
	}
	slaHours := req.SLAResponseHours
	if slaHours <= 0 {
		slaHours = 4
	}

	now := time.Now().UTC()
	periodEnd := now.AddDate(0, 1, 0) // 1 month period

	dto := &domain.RetainerDTO{
		MenteeID:               menteeID,
		MentorID:               req.MentorID,
		MonthlyFeeCents:        req.MonthlyFeeCents,
		WeeklyMinutesAllocated: allocatedMins,
		WeeklyMinutesUsed:      0,
		SLAResponseHours:       slaHours,
		Status:                 "pending_payment",
		CurrentPeriodStart:     now,
		CurrentPeriodEnd:       periodEnd,
		CreatedAt:              now,
	}

	if err := u.repo.CreateRetainer(ctx, dto); err != nil {
		return nil, err
	}
	return dto, nil
}

func (u *retainerUsecase) ListMyRetainers(ctx context.Context, userID, role string) ([]domain.RetainerDTO, error) {
	if userID == "" {
		return nil, errors.New("unauthorized: user ID is required")
	}
	return u.repo.ListRetainers(ctx, userID, role)
}

func (u *retainerUsecase) CancelRetainer(ctx context.Context, userID, retainerID string) error {
	if retainerID == "" {
		return errors.New("retainer ID is required")
	}
	r, err := u.repo.GetRetainerByID(ctx, retainerID)
	if err != nil {
		return err
	}
	if r.MenteeID != userID && r.MentorID != userID {
		return errors.New("forbidden: only participating mentee or mentor can cancel this retainer")
	}
	return u.repo.CancelRetainer(ctx, retainerID)
}

func (u *retainerUsecase) SetCoMentorSplit(ctx context.Context, leadMentorID string, req *domain.SetCoMentorSplitRequest) (*domain.CoMentorSplitDTO, error) {
	if leadMentorID == "" {
		return nil, errors.New("unauthorized: lead mentor ID is required")
	}
	if req.SessionID == "" {
		return nil, errors.New("session_id is required")
	}
	if req.CoMentorID == "" {
		return nil, errors.New("co_mentor_id is required")
	}

	splitLead := req.SplitPercentLead
	splitCo := req.SplitPercentCo
	if splitLead == 0 && splitCo == 0 {
		splitLead = 60
		splitCo = 40
	}

	if splitLead+splitCo != 100 {
		return nil, errors.New("split percentages must sum to 100")
	}
	if splitLead <= 0 || splitCo <= 0 {
		return nil, errors.New("split percentages must each be greater than 0")
	}

	dto := &domain.CoMentorSplitDTO{
		SessionID:        req.SessionID,
		LeadMentorID:     leadMentorID,
		CoMentorID:       req.CoMentorID,
		SplitPercentLead: splitLead,
		SplitPercentCo:   splitCo,
		CreatedAt:        time.Now().UTC(),
	}

	if err := u.repo.CreateCoMentorSplit(ctx, dto); err != nil {
		return nil, err
	}
	return dto, nil
}

func (u *retainerUsecase) GetCoMentorSplit(ctx context.Context, sessionID string) (*domain.CoMentorSplitDTO, error) {
	if sessionID == "" {
		return nil, errors.New("session_id is required")
	}
	return u.repo.GetCoMentorSplitBySessionID(ctx, sessionID)
}
