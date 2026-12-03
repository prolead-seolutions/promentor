package usecase_test

import (
	"context"
	"testing"
	"time"

	"promentor/internal/analytics/domain"
	"promentor/internal/analytics/usecase"
	"promentor/pkg/models"
)

type mockAnalyticsRepo struct {
	funnelEvents []models.FunnelEvent
	contentViews []models.ContentView
	experiments  map[string]*models.Experiment
}

func newMockAnalyticsRepo() *mockAnalyticsRepo {
	return &mockAnalyticsRepo{
		experiments: make(map[string]*models.Experiment),
	}
}

func (m *mockAnalyticsRepo) RecordFunnelEvent(ctx context.Context, ev *models.FunnelEvent) error {
	m.funnelEvents = append(m.funnelEvents, *ev)
	return nil
}

func (m *mockAnalyticsRepo) GetFunnelCounts(ctx context.Context) (*domain.FunnelMetrics, error) {
	var s, pv, ss, ps, c int64
	for _, ev := range m.funnelEvents {
		switch ev.EventType {
		case "search":
			s++
		case "profile_view":
			pv++
		case "slot_select":
			ss++
		case "payment_start":
			ps++
		case "confirm":
			c++
		}
	}
	return &domain.FunnelMetrics{
		Searches:       s,
		ProfileViews:   pv,
		SlotSelects:    ss,
		PaymentStarts:  ps,
		Confirms:       c,
		ConversionRate: 50.0,
	}, nil
}

func (m *mockAnalyticsRepo) GetUserGrowth(ctx context.Context, userID string) (*domain.UserGrowthAnalytics, error) {
	return &domain.UserGrowthAnalytics{
		UserID:            userID,
		TotalSessions:     5,
		CompletedSessions: 4,
		TotalHours:        4.0,
		GoalsAchieved:     3,
		MemberSince:       time.Now().AddDate(0, -2, 0),
	}, nil
}

func (m *mockAnalyticsRepo) GetPlatformHealth(ctx context.Context) (*domain.PlatformHealthMetrics, error) {
	return &domain.PlatformHealthMetrics{
		TotalUsers:         100,
		TotalMentors:       30,
		TotalMentees:       70,
		TotalSessions:      200,
		GMVCents:           1500000,
		DisputeRatePercent: 0.5,
	}, nil
}

func (m *mockAnalyticsRepo) RecordContentView(ctx context.Context, contentID, userID string) error {
	m.contentViews = append(m.contentViews, models.ContentView{
		ContentID: contentID,
		UserID:    userID,
	})
	return nil
}

func (m *mockAnalyticsRepo) GetContentAnalytics(ctx context.Context, contentID string) (*domain.ContentAnalytics, error) {
	var views int64
	for _, cv := range m.contentViews {
		if cv.ContentID == contentID {
			views++
		}
	}
	return &domain.ContentAnalytics{
		ContentID:     contentID,
		ViewsCount:    views,
		LikesCount:    10,
		CommentsCount: 3,
	}, nil
}

func (m *mockAnalyticsRepo) GetActiveExperiment(ctx context.Context, name string) (*models.Experiment, error) {
	if exp, ok := m.experiments[name]; ok {
		return exp, nil
	}
	return nil, nil
}

func TestFunnelAnalytics(t *testing.T) {
	repo := newMockAnalyticsRepo()
	uc := usecase.NewAnalyticsUsecase(repo)
	ctx := context.Background()

	_ = uc.RecordFunnelEvent(ctx, "u1", domain.RecordFunnelEventInput{EventType: "search"})
	_ = uc.RecordFunnelEvent(ctx, "u1", domain.RecordFunnelEventInput{EventType: "profile_view"})
	_ = uc.RecordFunnelEvent(ctx, "u1", domain.RecordFunnelEventInput{EventType: "confirm"})

	metrics, err := uc.GetFunnelMetrics(ctx)
	if err != nil {
		t.Fatalf("get funnel metrics error: %v", err)
	}
	if metrics.Searches != 1 || metrics.Confirms != 1 {
		t.Errorf("unexpected metrics: %+v", metrics)
	}
}

func TestUserGrowthAndPlatformHealth(t *testing.T) {
	repo := newMockAnalyticsRepo()
	uc := usecase.NewAnalyticsUsecase(repo)
	ctx := context.Background()

	growth, err := uc.GetUserGrowth(ctx, "u1")
	if err != nil {
		t.Fatalf("get growth error: %v", err)
	}
	if growth.CompletedSessions != 4 {
		t.Errorf("expected 4 completed sessions, got %d", growth.CompletedSessions)
	}

	health, err := uc.GetPlatformHealth(ctx)
	if err != nil {
		t.Fatalf("get health error: %v", err)
	}
	if health.TotalUsers != 100 {
		t.Errorf("expected 100 total users, got %d", health.TotalUsers)
	}
}

func TestABTestingVariant(t *testing.T) {
	repo := newMockAnalyticsRepo()
	repo.experiments["new_checkout_flow"] = &models.Experiment{
		Name:           "new_checkout_flow",
		VariantAPercent: 50,
		IsActive:       true,
	}
	uc := usecase.NewAnalyticsUsecase(repo)
	ctx := context.Background()

	variant1, err := uc.GetVariant(ctx, "new_checkout_flow", "user-1")
	if err != nil {
		t.Fatalf("get variant error: %v", err)
	}
	if variant1 != "variant_a" && variant1 != "variant_b" {
		t.Errorf("unexpected variant: %s", variant1)
	}

	// Inactive experiment returns control
	variant2, err := uc.GetVariant(ctx, "non_existent_exp", "user-1")
	if err != nil {
		t.Fatalf("get variant error: %v", err)
	}
	if variant2 != "control" {
		t.Errorf("expected control for inactive experiment, got %s", variant2)
	}
}
