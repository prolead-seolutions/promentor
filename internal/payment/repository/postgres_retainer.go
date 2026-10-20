package repository

import (
	"context"
	"time"

	"promentor/internal/payment/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type postgresRetainerRepository struct {
	db *gorm.DB
}

// NewPostgresRetainerRepository creates a new PostgreSQL retainer & co-mentoring split repository.
func NewPostgresRetainerRepository(db *gorm.DB) domain.RetainerRepository {
	return &postgresRetainerRepository{db: db}
}

func (r *postgresRetainerRepository) CreateRetainer(ctx context.Context, dto *domain.RetainerDTO) error {
	m := models.MentorshipRetainer{
		ID:                     dto.ID,
		MenteeID:               dto.MenteeID,
		MentorID:               dto.MentorID,
		MonthlyFeeCents:        dto.MonthlyFeeCents,
		WeeklyMinutesAllocated: dto.WeeklyMinutesAllocated,
		WeeklyMinutesUsed:      dto.WeeklyMinutesUsed,
		SLAResponseHours:       dto.SLAResponseHours,
		Status:                 dto.Status,
		CurrentPeriodStart:     dto.CurrentPeriodStart,
		CurrentPeriodEnd:       dto.CurrentPeriodEnd,
		CreatedAt:              dto.CreatedAt,
		UpdatedAt:              dto.CreatedAt,
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	dto.ID = m.ID
	return nil
}

func (r *postgresRetainerRepository) GetRetainerByID(ctx context.Context, id string) (*domain.RetainerDTO, error) {
	var m models.MentorshipRetainer
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &domain.RetainerDTO{
		ID:                     m.ID,
		MenteeID:               m.MenteeID,
		MentorID:               m.MentorID,
		MonthlyFeeCents:        m.MonthlyFeeCents,
		WeeklyMinutesAllocated: m.WeeklyMinutesAllocated,
		WeeklyMinutesUsed:      m.WeeklyMinutesUsed,
		SLAResponseHours:       m.SLAResponseHours,
		Status:                 m.Status,
		CurrentPeriodStart:     m.CurrentPeriodStart,
		CurrentPeriodEnd:       m.CurrentPeriodEnd,
		CreatedAt:              m.CreatedAt,
	}, nil
}

func (r *postgresRetainerRepository) ListRetainers(ctx context.Context, userID, role string) ([]domain.RetainerDTO, error) {
	var items []models.MentorshipRetainer
	query := r.db.WithContext(ctx).Order("created_at DESC")

	if role == "mentor" {
		query = query.Where("mentor_id = ?", userID)
	} else if role == "mentee" {
		query = query.Where("mentee_id = ?", userID)
	} else {
		query = query.Where("mentee_id = ? OR mentor_id = ?", userID, userID)
	}

	if err := query.Find(&items).Error; err != nil {
		return nil, err
	}

	result := make([]domain.RetainerDTO, len(items))
	for i, m := range items {
		result[i] = domain.RetainerDTO{
			ID:                     m.ID,
			MenteeID:               m.MenteeID,
			MentorID:               m.MentorID,
			MonthlyFeeCents:        m.MonthlyFeeCents,
			WeeklyMinutesAllocated: m.WeeklyMinutesAllocated,
			WeeklyMinutesUsed:      m.WeeklyMinutesUsed,
			SLAResponseHours:       m.SLAResponseHours,
			Status:                 m.Status,
			CurrentPeriodStart:     m.CurrentPeriodStart,
			CurrentPeriodEnd:       m.CurrentPeriodEnd,
			CreatedAt:              m.CreatedAt,
		}
	}
	return result, nil
}

func (r *postgresRetainerRepository) CancelRetainer(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).
		Model(&models.MentorshipRetainer{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     "cancelled",
			"updated_at": time.Now().UTC(),
		}).Error
}

func (r *postgresRetainerRepository) CreateCoMentorSplit(ctx context.Context, split *domain.CoMentorSplitDTO) error {
	m := models.CoMentorSplit{
		ID:               split.ID,
		SessionID:        split.SessionID,
		LeadMentorID:     split.LeadMentorID,
		CoMentorID:       split.CoMentorID,
		SplitPercentLead: split.SplitPercentLead,
		SplitPercentCo:   split.SplitPercentCo,
		CreatedAt:        split.CreatedAt,
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	split.ID = m.ID
	return nil
}

func (r *postgresRetainerRepository) GetCoMentorSplitBySessionID(ctx context.Context, sessionID string) (*domain.CoMentorSplitDTO, error) {
	var m models.CoMentorSplit
	if err := r.db.WithContext(ctx).First(&m, "session_id = ?", sessionID).Error; err != nil {
		return nil, err
	}
	return &domain.CoMentorSplitDTO{
		ID:               m.ID,
		SessionID:        m.SessionID,
		LeadMentorID:     m.LeadMentorID,
		CoMentorID:       m.CoMentorID,
		SplitPercentLead: m.SplitPercentLead,
		SplitPercentCo:   m.SplitPercentCo,
		CreatedAt:        m.CreatedAt,
	}, nil
}
