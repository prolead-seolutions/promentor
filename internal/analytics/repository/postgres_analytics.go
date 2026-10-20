package repository

import (
	"context"
	"math"
	"time"

	"gorm.io/gorm"

	"promentor/internal/analytics/domain"
	"promentor/pkg/models"
)

type postgresAnalyticsRepo struct {
	db *gorm.DB
}

func NewPostgresAnalyticsRepo(db *gorm.DB) domain.AnalyticsRepository {
	return &postgresAnalyticsRepo{db: db}
}

func (r *postgresAnalyticsRepo) RecordFunnelEvent(ctx context.Context, ev *models.FunnelEvent) error {
	return r.db.WithContext(ctx).Create(ev).Error
}

func (r *postgresAnalyticsRepo) GetFunnelCounts(ctx context.Context) (*domain.FunnelMetrics, error) {
	metrics := &domain.FunnelMetrics{}
	_ = r.db.WithContext(ctx).Model(&models.FunnelEvent{}).Where("event_type = 'search'").Count(&metrics.Searches).Error
	_ = r.db.WithContext(ctx).Model(&models.FunnelEvent{}).Where("event_type = 'profile_view'").Count(&metrics.ProfileViews).Error
	_ = r.db.WithContext(ctx).Model(&models.FunnelEvent{}).Where("event_type = 'slot_select'").Count(&metrics.SlotSelects).Error
	_ = r.db.WithContext(ctx).Model(&models.FunnelEvent{}).Where("event_type = 'payment_start'").Count(&metrics.PaymentStarts).Error
	_ = r.db.WithContext(ctx).Model(&models.FunnelEvent{}).Where("event_type = 'confirm'").Count(&metrics.Confirms).Error

	if metrics.Searches > 0 {
		metrics.ConversionRate = math.Round((float64(metrics.Confirms)/float64(metrics.Searches)*100)*100) / 100
	}
	return metrics, nil
}

func (r *postgresAnalyticsRepo) GetUserGrowth(ctx context.Context, userID string) (*domain.UserGrowthAnalytics, error) {
	var total, completed, goals int64
	_ = r.db.WithContext(ctx).Model(&models.Session{}).Where("mentee_id = ?", userID).Count(&total).Error
	_ = r.db.WithContext(ctx).Model(&models.Session{}).Where("mentee_id = ? AND status = 'completed'", userID).Count(&completed).Error
	_ = r.db.WithContext(ctx).Model(&models.SessionGoal{}).
		Joins("JOIN sessions ON sessions.id = session_goals.session_id").
		Where("sessions.mentee_id = ? AND session_goals.mentee_score >= 80", userID).
		Count(&goals).Error

	var u models.User
	_ = r.db.WithContext(ctx).Where("id = ?", userID).First(&u).Error

	return &domain.UserGrowthAnalytics{
		UserID:            userID,
		TotalSessions:     total,
		CompletedSessions: completed,
		TotalHours:        float64(completed) * 1.0, // default 1 hour per session
		GoalsAchieved:     goals,
		MemberSince:       u.CreatedAt,
	}, nil
}

func (r *postgresAnalyticsRepo) GetPlatformHealth(ctx context.Context) (*domain.PlatformHealthMetrics, error) {
	var totalUsers, mentors, mentees, totalSessions, totalDisputes int64
	_ = r.db.WithContext(ctx).Model(&models.User{}).Count(&totalUsers).Error
	_ = r.db.WithContext(ctx).Model(&models.User{}).Where("role = 'mentor'").Count(&mentors).Error
	_ = r.db.WithContext(ctx).Model(&models.User{}).Where("role = 'mentee'").Count(&mentees).Error
	_ = r.db.WithContext(ctx).Model(&models.Session{}).Count(&totalSessions).Error
	_ = r.db.WithContext(ctx).Model(&models.Dispute{}).Count(&totalDisputes).Error

	type gmvResult struct{ Total int64 }
	var res gmvResult
	_ = r.db.WithContext(ctx).Model(&models.Payment{}).
		Select("COALESCE(SUM(amount_cents), 0) as total").
		Where("status = 'released'").
		Scan(&res).Error

	disputeRate := 0.0
	if totalSessions > 0 {
		disputeRate = math.Round((float64(totalDisputes)/float64(totalSessions)*100)*100) / 100
	}

	return &domain.PlatformHealthMetrics{
		TotalUsers:         totalUsers,
		TotalMentors:       mentors,
		TotalMentees:       mentees,
		TotalSessions:      totalSessions,
		GMVCents:           res.Total,
		DisputeRatePercent: disputeRate,
	}, nil
}

func (r *postgresAnalyticsRepo) RecordContentView(ctx context.Context, contentID, userID string) error {
	cv := &models.ContentView{
		ContentID: contentID,
		UserID:    userID,
		ViewedAt:  time.Now(),
	}
	return r.db.WithContext(ctx).Create(cv).Error
}

func (r *postgresAnalyticsRepo) GetContentAnalytics(ctx context.Context, contentID string) (*domain.ContentAnalytics, error) {
	var views, likes, comments int64
	_ = r.db.WithContext(ctx).Model(&models.ContentView{}).Where("content_id = ?", contentID).Count(&views).Error
	_ = r.db.WithContext(ctx).Model(&models.ContentLike{}).Where("content_id = ?", contentID).Count(&likes).Error
	_ = r.db.WithContext(ctx).Model(&models.Comment{}).Where("content_id = ?", contentID).Count(&comments).Error

	return &domain.ContentAnalytics{
		ContentID:     contentID,
		ViewsCount:    views,
		LikesCount:    likes,
		CommentsCount: comments,
	}, nil
}

func (r *postgresAnalyticsRepo) GetActiveExperiment(ctx context.Context, name string) (*models.Experiment, error) {
	var exp models.Experiment
	err := r.db.WithContext(ctx).Where("name = ? AND is_active = ?", name, true).First(&exp).Error
	if err != nil {
		return nil, err
	}
	return &exp, nil
}
