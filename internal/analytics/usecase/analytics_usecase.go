package usecase

import (
	"context"
	"errors"
	"hash/fnv"

	"promentor/internal/analytics/domain"
	"promentor/pkg/models"
)

type analyticsUsecase struct {
	repo domain.AnalyticsRepository
}

func NewAnalyticsUsecase(repo domain.AnalyticsRepository) domain.AnalyticsUsecase {
	return &analyticsUsecase{repo: repo}
}

func (u *analyticsUsecase) RecordFunnelEvent(ctx context.Context, userID string, input domain.RecordFunnelEventInput) error {
	if input.EventType == "" {
		return errors.New("event_type is required")
	}

	ev := &models.FunnelEvent{
		UserID:    userID,
		SessionID: input.SessionID,
		EventType: input.EventType,
		Metadata:  input.Metadata,
	}
	return u.repo.RecordFunnelEvent(ctx, ev)
}

func (u *analyticsUsecase) GetFunnelMetrics(ctx context.Context) (*domain.FunnelMetrics, error) {
	return u.repo.GetFunnelCounts(ctx)
}

func (u *analyticsUsecase) GetUserGrowth(ctx context.Context, userID string) (*domain.UserGrowthAnalytics, error) {
	return u.repo.GetUserGrowth(ctx, userID)
}

func (u *analyticsUsecase) GetPlatformHealth(ctx context.Context) (*domain.PlatformHealthMetrics, error) {
	return u.repo.GetPlatformHealth(ctx)
}

func (u *analyticsUsecase) RecordContentView(ctx context.Context, contentID, userID string) error {
	if contentID == "" {
		return errors.New("content_id is required")
	}
	return u.repo.RecordContentView(ctx, contentID, userID)
}

func (u *analyticsUsecase) GetContentAnalytics(ctx context.Context, contentID string) (*domain.ContentAnalytics, error) {
	if contentID == "" {
		return nil, errors.New("content_id is required")
	}
	return u.repo.GetContentAnalytics(ctx, contentID)
}

func (u *analyticsUsecase) GetVariant(ctx context.Context, experimentName, userID string) (string, error) {
	exp, err := u.repo.GetActiveExperiment(ctx, experimentName)
	if err != nil || exp == nil || !exp.IsActive {
		return "control", nil
	}

	h := fnv.New32a()
	_, _ = h.Write([]byte(experimentName + ":" + userID))
	bucket := int(h.Sum32() % 100)

	if bucket < exp.VariantAPercent {
		return "variant_a", nil
	}
	return "variant_b", nil
}
