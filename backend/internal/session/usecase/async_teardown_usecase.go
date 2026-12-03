package usecase

import (
	"context"
	"errors"
	"strings"

	"promentor/internal/session/domain"
)

type asyncTeardownUsecase struct {
	repo domain.AsyncTeardownRepository
}

func NewAsyncTeardownUsecase(repo domain.AsyncTeardownRepository) domain.AsyncTeardownUsecase {
	return &asyncTeardownUsecase{repo: repo}
}

func (u *asyncTeardownUsecase) RequestTeardown(ctx context.Context, menteeID string, req *domain.RequestAsyncTeardownRequest) (*domain.AsyncTeardownDTO, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("title is required")
	}
	if strings.TrimSpace(req.RepoOrAssetURL) == "" {
		return nil, errors.New("repo_or_asset_url is required")
	}
	if strings.TrimSpace(req.MentorID) == "" {
		return nil, errors.New("mentor_id is required")
	}

	price := req.PriceCents
	if price <= 0 {
		price = 2500 // $25 default teardown price
	}

	dto := &domain.AsyncTeardownDTO{
		MenteeID:       menteeID,
		MentorID:       req.MentorID,
		Title:          strings.TrimSpace(req.Title),
		Description:    strings.TrimSpace(req.Description),
		RepoOrAssetURL: strings.TrimSpace(req.RepoOrAssetURL),
		PriceCents:     price,
		Status:         "requested",
	}

	if err := u.repo.CreateTeardown(ctx, dto); err != nil {
		return nil, err
	}
	return dto, nil
}

func (u *asyncTeardownUsecase) GetTeardown(ctx context.Context, userID, id string) (*domain.AsyncTeardownDTO, error) {
	dto, err := u.repo.GetTeardownByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if dto.MenteeID != userID && dto.MentorID != userID {
		return nil, errors.New("unauthorized")
	}
	return dto, nil
}

func (u *asyncTeardownUsecase) ListTeardowns(ctx context.Context, userID, role, status string) ([]domain.AsyncTeardownDTO, error) {
	return u.repo.ListTeardowns(ctx, userID, role, status)
}

func (u *asyncTeardownUsecase) DeliverTeardown(ctx context.Context, mentorID, id string, req *domain.DeliverAsyncTeardownRequest) error {
	dto, err := u.repo.GetTeardownByID(ctx, id)
	if err != nil {
		return errors.New("teardown not found")
	}
	if dto.MentorID != mentorID {
		return errors.New("only the assigned mentor can deliver this teardown")
	}
	if strings.TrimSpace(req.VideoResponseURL) == "" {
		return errors.New("video_response_url is required")
	}

	return u.repo.DeliverTeardown(ctx, id, strings.TrimSpace(req.VideoResponseURL), req.FeedbackText)
}

func (u *asyncTeardownUsecase) RateTeardown(ctx context.Context, menteeID, id string, req *domain.RateAsyncTeardownRequest) error {
	dto, err := u.repo.GetTeardownByID(ctx, id)
	if err != nil {
		return errors.New("teardown not found")
	}
	if dto.MenteeID != menteeID {
		return errors.New("only the requesting mentee can rate this teardown")
	}
	if req.Rating < 1 || req.Rating > 5 {
		return errors.New("rating must be between 1 and 5")
	}

	return u.repo.RateTeardown(ctx, id, req.Rating)
}
