package repository

import (
	"context"
	"errors"
	"sort"
	"time"

	"promentor/internal/review/domain"
	"promentor/pkg/models"
	"promentor/pkg/vector"

	"gorm.io/gorm"
)

type postgresReviewRepository struct {
	db *gorm.DB
}

func NewPostgresReviewRepository(db *gorm.DB) domain.ReviewRepository {
	return &postgresReviewRepository{db: db}
}

func (r *postgresReviewRepository) CreateReview(ctx context.Context, rev *domain.Review) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		comm := rev.RatingCommunication
		if comm <= 0 {
			comm = rev.Rating
		}
		exp := rev.RatingExpertise
		if exp <= 0 {
			exp = rev.Rating
		}
		prep := rev.RatingPreparedness
		if prep <= 0 {
			prep = rev.Rating
		}
		val := rev.RatingValue
		if val <= 0 {
			val = rev.Rating
		}

		m := &models.Review{
			SessionID:           rev.SessionID,
			ReviewerID:          rev.ReviewerID,
			RevieweeID:          rev.RevieweeID,
			Rating:              rev.Rating,
			RatingCommunication: comm,
			RatingExpertise:     exp,
			RatingPreparedness:  prep,
			RatingValue:         val,
			Comment:             rev.Comment,
			IsVerified:          true,
			VideoTestimonialURL: rev.VideoTestimonialURL,
		}
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		rev.ID = m.ID
		rev.IsVerified = m.IsVerified
		rev.CreatedAt = m.CreatedAt
		rev.UpdatedAt = m.UpdatedAt

		type RatingStats struct {
			AvgRating float64
			AvgComm   float64
			AvgExp    float64
			AvgPrep   float64
			AvgVal    float64
			Count     int
		}
		var stats RatingStats
		if err := tx.Model(&models.Review{}).
			Select(`
				COALESCE(AVG(rating), 0) as avg_rating,
				COALESCE(AVG(rating_communication), 0) as avg_comm,
				COALESCE(AVG(rating_expertise), 0) as avg_exp,
				COALESCE(AVG(rating_preparedness), 0) as avg_prep,
				COALESCE(AVG(rating_value), 0) as avg_val,
				COUNT(*) as count
			`).
			Where("reviewee_id = ?", rev.RevieweeID).
			Scan(&stats).Error; err != nil {
			return err
		}

		return tx.Model(&models.Profile{}).
			Where("user_id = ?", rev.RevieweeID).
			Updates(map[string]interface{}{
				"average_rating":                stats.AvgRating,
				"review_count":                  stats.Count,
				"category_rating_communication": stats.AvgComm,
				"category_rating_expertise":     stats.AvgExp,
				"category_rating_preparedness":  stats.AvgPrep,
				"category_rating_value":         stats.AvgVal,
			}).Error
	})
}

func (r *postgresReviewRepository) GetReviewsByUser(ctx context.Context, userID string, limit, offset int) ([]domain.Review, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	var rows []models.Review
	err := r.db.WithContext(ctx).
		Where("reviewee_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]domain.Review, 0, len(rows))
	for _, m := range rows {
		result = append(result, modelToReview(&m))
	}
	return result, nil
}

func (r *postgresReviewRepository) GetReviewBySession(ctx context.Context, sessionID, reviewerID string) (*domain.Review, error) {
	var m models.Review
	err := r.db.WithContext(ctx).
		Where("session_id = ? AND reviewer_id = ?", sessionID, reviewerID).
		First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrReviewNotFound
		}
		return nil, err
	}
	rev := modelToReview(&m)
	return &rev, nil
}

func (r *postgresReviewRepository) GetReviewByID(ctx context.Context, id string) (*domain.Review, error) {
	var m models.Review
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrReviewNotFound
		}
		return nil, err
	}
	rev := modelToReview(&m)
	return &rev, nil
}

func (r *postgresReviewRepository) AddMentorReply(ctx context.Context, id, reply string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&models.Review{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"mentor_reply":      reply,
			"mentor_replied_at": &now,
			"updated_at":        now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrReviewNotFound
	}
	return nil
}

func (r *postgresReviewRepository) FlagReview(ctx context.Context, id, reason string) error {
	res := r.db.WithContext(ctx).Model(&models.Review{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"is_flagged":  true,
			"flag_reason": reason,
			"updated_at":  time.Now().UTC(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrReviewNotFound
	}
	return nil
}

func (r *postgresReviewRepository) RecalculateUserRating(ctx context.Context, userID string) error {
	type RatingStats struct {
		AvgRating float64
		Count     int
	}
	var stats RatingStats
	if err := r.db.WithContext(ctx).Model(&models.Review{}).
		Select("COALESCE(AVG(rating), 0) as avg_rating, COUNT(*) as count").
		Where("reviewee_id = ?", userID).
		Scan(&stats).Error; err != nil {
		return err
	}

	return r.db.WithContext(ctx).Model(&models.Profile{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"average_rating": stats.AvgRating,
			"review_count":   stats.Count,
		}).Error
}

func (r *postgresReviewRepository) HasReviewedSession(ctx context.Context, sessionID, reviewerID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&models.Review{}).
		Where("session_id = ? AND reviewer_id = ?", sessionID, reviewerID).
		Count(&count).Error
	return count > 0, err
}

func (r *postgresReviewRepository) GetSuggestedTemplates(ctx context.Context, queryVec []float64, topK int) ([]domain.ResponseTemplate, error) {
	defaultTemplates := []domain.ResponseTemplate{
		{
			ID:           "tpl-1",
			Category:     "gratitude",
			Title:        "Thank You & Next Steps",
			TemplateText: "Thank you so much for the thoughtful review! It was an absolute pleasure working with you, and I look forward to seeing your progress on your goals.",
		},
		{
			ID:           "tpl-2",
			Category:     "career",
			Title:        "Career Milestone Encouragement",
			TemplateText: "Thank you for the kind feedback! You have made remarkable strides in your career journey. Keep pushing forward and reach out whenever you need further guidance.",
		},
		{
			ID:           "tpl-3",
			Category:     "feedback",
			Title:        "Constructive Appreciation",
			TemplateText: "Thank you for taking the time to share your feedback. I really appreciate your dedication and will continue tailoring our sessions to your learning pace.",
		},
	}

	var rows []models.ResponseTemplate
	_ = r.db.WithContext(ctx).Find(&rows)

	if len(rows) == 0 {
		return defaultTemplates, nil
	}

	type ScoredTpl struct {
		Tpl   domain.ResponseTemplate
		Score float64
	}
	var scored []ScoredTpl
	for _, row := range rows {
		tplVec := vector.StringToVector(row.EmbeddingVector)
		sim := vector.CosineSimilarity(queryVec, tplVec)
		scored = append(scored, ScoredTpl{
			Tpl: domain.ResponseTemplate{
				ID:           row.ID,
				Category:     row.Category,
				Title:        row.Title,
				TemplateText: row.TemplateText,
			},
			Score: sim,
		})
	}

	sort.Slice(scored, func(i, j int) bool {
		return scored[i].Score > scored[j].Score
	})

	if len(scored) > topK {
		scored = scored[:topK]
	}

	results := make([]domain.ResponseTemplate, len(scored))
	for i, s := range scored {
		results[i] = s.Tpl
	}
	return results, nil
}

func modelToReview(m *models.Review) domain.Review {
	return domain.Review{
		ID:                  m.ID,
		SessionID:           m.SessionID,
		ReviewerID:          m.ReviewerID,
		RevieweeID:          m.RevieweeID,
		Rating:              m.Rating,
		RatingCommunication: m.RatingCommunication,
		RatingExpertise:     m.RatingExpertise,
		RatingPreparedness:  m.RatingPreparedness,
		RatingValue:         m.RatingValue,
		Comment:             m.Comment,
		MentorReply:         m.MentorReply,
		MentorRepliedAt:     m.MentorRepliedAt,
		IsVerified:          m.IsVerified,
		VideoTestimonialURL: m.VideoTestimonialURL,
		IsFlagged:           m.IsFlagged,
		FlagReason:          m.FlagReason,
		CreatedAt:           m.CreatedAt,
		UpdatedAt:           m.UpdatedAt,
	}
}
