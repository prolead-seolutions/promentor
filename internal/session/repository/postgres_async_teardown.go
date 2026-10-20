package repository

import (
	"context"
	"time"

	"promentor/internal/session/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type postgresAsyncTeardownRepository struct {
	db *gorm.DB
}

func NewPostgresAsyncTeardownRepository(db *gorm.DB) domain.AsyncTeardownRepository {
	return &postgresAsyncTeardownRepository{db: db}
}

func (r *postgresAsyncTeardownRepository) CreateTeardown(ctx context.Context, t *domain.AsyncTeardownDTO) error {
	m := models.AsyncTeardown{
		MenteeID:       t.MenteeID,
		MentorID:       t.MentorID,
		Title:          t.Title,
		Description:    t.Description,
		RepoOrAssetURL: t.RepoOrAssetURL,
		Status:         "requested",
		PriceCents:     t.PriceCents,
	}
	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	t.ID = m.ID
	t.CreatedAt = m.CreatedAt
	t.Status = m.Status
	return nil
}

func (r *postgresAsyncTeardownRepository) GetTeardownByID(ctx context.Context, id string) (*domain.AsyncTeardownDTO, error) {
	var m models.AsyncTeardown
	if err := r.db.WithContext(ctx).First(&m, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &domain.AsyncTeardownDTO{
		ID:               m.ID,
		MenteeID:         m.MenteeID,
		MentorID:         m.MentorID,
		Title:            m.Title,
		Description:      m.Description,
		RepoOrAssetURL:   m.RepoOrAssetURL,
		VideoResponseURL: m.VideoResponseURL,
		FeedbackText:     m.FeedbackText,
		Status:           m.Status,
		PriceCents:       m.PriceCents,
		Rating:           m.Rating,
		CreatedAt:        m.CreatedAt,
		CompletedAt:      m.CompletedAt,
	}, nil
}

func (r *postgresAsyncTeardownRepository) ListTeardowns(ctx context.Context, userID, role, status string) ([]domain.AsyncTeardownDTO, error) {
	q := r.db.WithContext(ctx).Model(&models.AsyncTeardown{})
	if role == "mentor" {
		q = q.Where("mentor_id = ?", userID)
	} else {
		q = q.Where("mentee_id = ?", userID)
	}
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var rows []models.AsyncTeardown
	if err := q.Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}

	res := make([]domain.AsyncTeardownDTO, len(rows))
	for i, m := range rows {
		res[i] = domain.AsyncTeardownDTO{
			ID:               m.ID,
			MenteeID:         m.MenteeID,
			MentorID:         m.MentorID,
			Title:            m.Title,
			Description:      m.Description,
			RepoOrAssetURL:   m.RepoOrAssetURL,
			VideoResponseURL: m.VideoResponseURL,
			FeedbackText:     m.FeedbackText,
			Status:           m.Status,
			PriceCents:       m.PriceCents,
			Rating:           m.Rating,
			CreatedAt:        m.CreatedAt,
			CompletedAt:      m.CompletedAt,
		}
	}
	return res, nil
}

func (r *postgresAsyncTeardownRepository) DeliverTeardown(ctx context.Context, id, videoURL, feedback string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.AsyncTeardown{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"video_response_url": videoURL,
			"feedback_text":      feedback,
			"status":             "completed",
			"completed_at":       now,
		}).Error
}

func (r *postgresAsyncTeardownRepository) RateTeardown(ctx context.Context, id string, rating int) error {
	return r.db.WithContext(ctx).Model(&models.AsyncTeardown{}).
		Where("id = ?", id).
		Update("rating", rating).Error
}
