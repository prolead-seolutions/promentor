package repository

import (
	"context"
	"errors"
	"time"

	"promentor/internal/content/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type postgresContentRepository struct {
	db *gorm.DB
}

func NewPostgresContentRepository(db *gorm.DB) domain.ContentRepository {
	return &postgresContentRepository{db: db}
}

func (r *postgresContentRepository) CreateContent(ctx context.Context, c *domain.Content) error {
	cat := c.Category
	if cat == "" {
		cat = "general"
	}
	m := &models.Content{
		AuthorID: c.AuthorID,
		Title:    c.Title,
		Body:     c.Body,
		Type:     c.Type,
		Category: cat,
		Tags:     c.Tags,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	c.ID = m.ID
	c.Category = m.Category
	c.CreatedAt = m.CreatedAt
	c.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresContentRepository) GetContentByID(ctx context.Context, id string) (*domain.Content, error) {
	var m models.Content
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrContentNotFound
		}
		return nil, err
	}
	return modelToContent(&m), nil
}

func (r *postgresContentRepository) UpdateContent(ctx context.Context, c *domain.Content) error {
	return r.db.WithContext(ctx).
		Model(&models.Content{}).
		Where("id = ?", c.ID).
		Updates(map[string]interface{}{
			"title":    c.Title,
			"body":     c.Body,
			"category": c.Category,
			"tags":     c.Tags,
		}).Error
}

func (r *postgresContentRepository) DeleteContent(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("content_id = ?", id).Delete(&models.Comment{}).Error; err != nil {
			return err
		}
		return tx.Where("id = ?", id).Delete(&models.Content{}).Error
	})
}

func (r *postgresContentRepository) ListContent(ctx context.Context, cType, category, tag string, limit, offset int) ([]domain.Content, error) {
	var rows []models.Content

	q := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Offset(offset)
	if cType != "" {
		q = q.Where("type = ?", cType)
	}
	if category != "" {
		q = q.Where("category ILIKE ?", category)
	}
	if tag != "" {
		q = q.Where("tags ILIKE ?", "%"+tag+"%")
	}

	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}

	result := make([]domain.Content, 0, len(rows))
	for _, m := range rows {
		result = append(result, *modelToContent(&m))
	}
	return result, nil
}

func (r *postgresContentRepository) GetTrendingContent(ctx context.Context, limit int) ([]domain.Content, error) {
	if limit <= 0 {
		limit = 10
	}
	var rows []models.Content
	err := r.db.WithContext(ctx).
		Order("likes_count DESC, created_at DESC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	result := make([]domain.Content, len(rows))
	for i, m := range rows {
		result[i] = *modelToContent(&m)
	}
	return result, nil
}

func (r *postgresContentRepository) AddComment(ctx context.Context, c *domain.Comment) error {
	m := &models.Comment{
		ContentID: c.ContentID,
		AuthorID:  c.AuthorID,
		Body:      c.Body,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	c.ID = m.ID
	c.CreatedAt = m.CreatedAt
	c.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresContentRepository) GetCommentByID(ctx context.Context, commentID string) (*domain.Comment, error) {
	var m models.Comment
	err := r.db.WithContext(ctx).Where("id = ?", commentID).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrCommentNotFound
		}
		return nil, err
	}
	return &domain.Comment{
		ID:        m.ID,
		ContentID: m.ContentID,
		AuthorID:  m.AuthorID,
		Body:      m.Body,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}, nil
}

func (r *postgresContentRepository) GetCommentsByContentID(ctx context.Context, contentID string, limit, offset int) ([]domain.Comment, error) {
	var rows []models.Comment
	err := r.db.WithContext(ctx).
		Where("content_id = ?", contentID).
		Order("created_at ASC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	result := make([]domain.Comment, 0, len(rows))
	for _, m := range rows {
		result = append(result, domain.Comment{
			ID:        m.ID,
			ContentID: m.ContentID,
			AuthorID:  m.AuthorID,
			Body:      m.Body,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		})
	}
	return result, nil
}

func (r *postgresContentRepository) DeleteComment(ctx context.Context, commentID string) error {
	return r.db.WithContext(ctx).Where("id = ?", commentID).Delete(&models.Comment{}).Error
}

func (r *postgresContentRepository) FlagContent(ctx context.Context, id, reason string) error {
	res := r.db.WithContext(ctx).Model(&models.Content{}).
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
		return domain.ErrContentNotFound
	}
	return nil
}

// Series
func (r *postgresContentRepository) CreateSeries(ctx context.Context, s *domain.ContentSeries) error {
	m := &models.ContentSeries{
		AuthorID:    s.AuthorID,
		Title:       s.Title,
		Description: s.Description,
		Slug:        s.Slug,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	s.ID = m.ID
	s.CreatedAt = m.CreatedAt
	s.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresContentRepository) GetSeriesByID(ctx context.Context, id string) (*domain.ContentSeries, error) {
	var m models.ContentSeries
	if err := r.db.WithContext(ctx).Where("id = ? OR slug = ?", id, id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrSeriesNotFound
		}
		return nil, err
	}

	var items []models.Content
	_ = r.db.WithContext(ctx).
		Joins("JOIN series_items ON series_items.content_id = content.id").
		Where("series_items.series_id = ?", m.ID).
		Order("series_items.order_index ASC").
		Find(&items)

	domainItems := make([]domain.Content, len(items))
	for i, it := range items {
		domainItems[i] = *modelToContent(&it)
	}

	return &domain.ContentSeries{
		ID:          m.ID,
		AuthorID:    m.AuthorID,
		Title:       m.Title,
		Description: m.Description,
		Slug:        m.Slug,
		Items:       domainItems,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
	}, nil
}

func (r *postgresContentRepository) AddSeriesItem(ctx context.Context, seriesID, contentID string, orderIndex int) error {
	si := &models.SeriesItem{
		SeriesID:   seriesID,
		ContentID:  contentID,
		OrderIndex: orderIndex,
		CreatedAt:  time.Now().UTC(),
	}
	return r.db.WithContext(ctx).
		Where(models.SeriesItem{SeriesID: seriesID, ContentID: contentID}).
		FirstOrCreate(si).Error
}

func (r *postgresContentRepository) UpdateSeries(ctx context.Context, s *domain.ContentSeries) error {
	return r.db.WithContext(ctx).
		Model(&models.ContentSeries{}).
		Where("id = ?", s.ID).
		Updates(map[string]interface{}{
			"title":       s.Title,
			"description": s.Description,
			"slug":        s.Slug,
			"updated_at":  time.Now(),
		}).Error
}

func (r *postgresContentRepository) DeleteSeries(ctx context.Context, id, authorID string) error {
	query := r.db.WithContext(ctx).Where("id = ?", id)
	if authorID != "" {
		query = query.Where("author_id = ?", authorID)
	}
	_ = r.db.WithContext(ctx).Where("series_id = ?", id).Delete(&models.SeriesItem{}).Error
	return query.Delete(&models.ContentSeries{}).Error
}

func (r *postgresContentRepository) ListSeries(ctx context.Context) ([]domain.ContentSeries, error) {
	var rows []models.ContentSeries
	if err := r.db.WithContext(ctx).Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.ContentSeries, len(rows))
	for i, m := range rows {
		res[i] = domain.ContentSeries{
			ID:          m.ID,
			AuthorID:    m.AuthorID,
			Title:       m.Title,
			Description: m.Description,
			Slug:        m.Slug,
			CreatedAt:   m.CreatedAt,
			UpdatedAt:   m.UpdatedAt,
		}
	}
	return res, nil
}

func (r *postgresContentRepository) ListSeriesByAuthor(ctx context.Context, authorID string) ([]domain.ContentSeries, error) {
	var rows []models.ContentSeries
	if err := r.db.WithContext(ctx).Where("author_id = ?", authorID).Order("created_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.ContentSeries, len(rows))
	for i, m := range rows {
		res[i] = domain.ContentSeries{
			ID:          m.ID,
			AuthorID:    m.AuthorID,
			Title:       m.Title,
			Description: m.Description,
			Slug:        m.Slug,
			CreatedAt:   m.CreatedAt,
			UpdatedAt:   m.UpdatedAt,
		}
	}
	return res, nil
}

// Bookmarks & Likes
func (r *postgresContentRepository) BookmarkContent(ctx context.Context, userID, contentID string) error {
	bm := &models.ContentBookmark{
		UserID:    userID,
		ContentID: contentID,
		CreatedAt: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).
		Where(models.ContentBookmark{UserID: userID, ContentID: contentID}).
		FirstOrCreate(bm).Error
}

func (r *postgresContentRepository) UnbookmarkContent(ctx context.Context, userID, contentID string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND content_id = ?", userID, contentID).
		Delete(&models.ContentBookmark{}).Error
}

func (r *postgresContentRepository) GetBookmarks(ctx context.Context, userID string) ([]domain.Content, error) {
	var items []models.Content
	err := r.db.WithContext(ctx).
		Joins("JOIN content_bookmarks ON content_bookmarks.content_id = content.id").
		Where("content_bookmarks.user_id = ?", userID).
		Order("content_bookmarks.created_at DESC").
		Find(&items).Error
	if err != nil {
		return nil, err
	}
	res := make([]domain.Content, len(items))
	for i, it := range items {
		c := modelToContent(&it)
		c.IsBookmarked = true
		res[i] = *c
	}
	return res, nil
}

func (r *postgresContentRepository) LikeContent(ctx context.Context, userID, contentID string) error {
	lk := &models.ContentLike{
		UserID:    userID,
		ContentID: contentID,
		CreatedAt: time.Now().UTC(),
	}
	err := r.db.WithContext(ctx).
		Where(models.ContentLike{UserID: userID, ContentID: contentID}).
		FirstOrCreate(lk).Error
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&models.Content{}).
		Where("id = ?", contentID).
		UpdateColumn("likes_count", gorm.Expr("likes_count + 1")).Error
}

func (r *postgresContentRepository) UnlikeContent(ctx context.Context, userID, contentID string) error {
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND content_id = ?", userID, contentID).
		Delete(&models.ContentLike{}).Error
	if err != nil {
		return err
	}
	return r.db.WithContext(ctx).Model(&models.Content{}).
		Where("id = ? AND likes_count > 0", contentID).
		UpdateColumn("likes_count", gorm.Expr("likes_count - 1")).Error
}

// Q&A
func (r *postgresContentRepository) CreateQuestion(ctx context.Context, q *domain.Question) error {
	m := &models.Question{
		AuthorID: q.AuthorID,
		Title:    q.Title,
		Body:     q.Body,
		Tags:     q.Tags,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	q.ID = m.ID
	q.CreatedAt = m.CreatedAt
	q.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresContentRepository) GetQuestionByID(ctx context.Context, id string) (*domain.Question, error) {
	var m models.Question
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrQuestionNotFound
		}
		return nil, err
	}
	var answers []models.Answer
	_ = r.db.WithContext(ctx).Where("question_id = ?", m.ID).Order("is_accepted DESC, upvotes DESC, created_at ASC").Find(&answers)

	domainAnswers := make([]domain.Answer, len(answers))
	for i, a := range answers {
		domainAnswers[i] = domain.Answer{
			ID:         a.ID,
			QuestionID: a.QuestionID,
			AuthorID:   a.AuthorID,
			Body:       a.Body,
			IsAccepted: a.IsAccepted,
			Upvotes:    a.Upvotes,
			CreatedAt:  a.CreatedAt,
			UpdatedAt:  a.UpdatedAt,
		}
	}
	return &domain.Question{
		ID:        m.ID,
		AuthorID:  m.AuthorID,
		Title:     m.Title,
		Body:      m.Body,
		Tags:      m.Tags,
		Upvotes:   m.Upvotes,
		Answers:   domainAnswers,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}, nil
}

func (r *postgresContentRepository) ListQuestions(ctx context.Context, tag string, limit, offset int) ([]domain.Question, error) {
	var rows []models.Question
	q := r.db.WithContext(ctx).Order("created_at DESC").Limit(limit).Offset(offset)
	if tag != "" {
		q = q.Where("tags ILIKE ?", "%"+tag+"%")
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.Question, len(rows))
	for i, m := range rows {
		res[i] = domain.Question{
			ID:        m.ID,
			AuthorID:  m.AuthorID,
			Title:     m.Title,
			Body:      m.Body,
			Tags:      m.Tags,
			Upvotes:   m.Upvotes,
			CreatedAt: m.CreatedAt,
			UpdatedAt: m.UpdatedAt,
		}
	}
	return res, nil
}

func (r *postgresContentRepository) CreateAnswer(ctx context.Context, a *domain.Answer) error {
	m := &models.Answer{
		QuestionID: a.QuestionID,
		AuthorID:   a.AuthorID,
		Body:       a.Body,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	a.ID = m.ID
	a.CreatedAt = m.CreatedAt
	a.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresContentRepository) AcceptAnswer(ctx context.Context, questionID, answerID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		_ = tx.Model(&models.Answer{}).Where("question_id = ?", questionID).Update("is_accepted", false).Error
		return tx.Model(&models.Answer{}).Where("id = ? AND question_id = ?", answerID, questionID).Update("is_accepted", true).Error
	})
}

func modelToContent(m *models.Content) *domain.Content {
	return &domain.Content{
		ID:         m.ID,
		AuthorID:   m.AuthorID,
		Title:      m.Title,
		Body:       m.Body,
		Type:       m.Type,
		Category:   m.Category,
		Tags:       m.Tags,
		LikesCount: m.LikesCount,
		IsFlagged:  m.IsFlagged,
		FlagReason: m.FlagReason,
		CreatedAt:  m.CreatedAt,
		UpdatedAt:  m.UpdatedAt,
	}
}
