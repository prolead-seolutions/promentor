package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"promentor/internal/content/domain"
	"promentor/pkg/sanitize"
)

type contentUsecase struct {
	repo domain.ContentRepository
}

func NewContentUsecase(r domain.ContentRepository) domain.ContentUsecase {
	return &contentUsecase{repo: r}
}

func (u *contentUsecase) PublishContent(ctx context.Context, authorID string, req *domain.CreateContentRequest) (*domain.Content, error) {
	c := &domain.Content{
		AuthorID: authorID,
		Title:    sanitize.PlainText(req.Title),
		Body:     sanitize.HTML(req.Body),
		Type:     req.Type,
		Category: sanitize.PlainText(req.Category),
		Tags:     req.Tags,
	}

	if err := u.repo.CreateContent(ctx, c); err != nil {
		return nil, err
	}

	return c, nil
}

func (u *contentUsecase) GetContent(ctx context.Context, id string) (*domain.Content, error) {
	return u.repo.GetContentByID(ctx, id)
}

func (u *contentUsecase) UpdateContent(ctx context.Context, id, userID, role string, req *domain.UpdateContentRequest) (*domain.Content, error) {
	c, err := u.repo.GetContentByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if role != "admin" && c.AuthorID != userID {
		return nil, domain.ErrContentForbidden
	}

	if req.Title != nil && *req.Title != "" {
		c.Title = sanitize.PlainText(*req.Title)
	}
	if req.Body != nil && *req.Body != "" {
		c.Body = sanitize.HTML(*req.Body)
	}
	if req.Category != nil && *req.Category != "" {
		c.Category = sanitize.PlainText(*req.Category)
	}
	if req.Tags != nil {
		c.Tags = *req.Tags
	}

	if err := u.repo.UpdateContent(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (u *contentUsecase) DeleteContent(ctx context.Context, id, userID, role string) error {
	c, err := u.repo.GetContentByID(ctx, id)
	if err != nil {
		return err
	}

	if role != "admin" && c.AuthorID != userID {
		return domain.ErrContentForbidden
	}

	return u.repo.DeleteContent(ctx, id)
}

func (u *contentUsecase) BrowseContent(ctx context.Context, cType, category, tag string, limit, offset int) ([]domain.Content, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return u.repo.ListContent(ctx, cType, category, tag, limit, offset)
}

func (u *contentUsecase) GetTrendingContent(ctx context.Context, limit int) ([]domain.Content, error) {
	return u.repo.GetTrendingContent(ctx, limit)
}

func (u *contentUsecase) AddComment(ctx context.Context, contentID, authorID string, req *domain.CreateCommentRequest) (*domain.Comment, error) {
	cleanBody := sanitize.HTML(req.Body)
	if cleanBody == "" {
		return nil, errors.New("comment body is required")
	}

	if _, err := u.repo.GetContentByID(ctx, contentID); err != nil {
		return nil, err
	}

	c := &domain.Comment{
		ContentID: contentID,
		AuthorID:  authorID,
		Body:      cleanBody,
	}

	if err := u.repo.AddComment(ctx, c); err != nil {
		return nil, err
	}

	return c, nil
}

func (u *contentUsecase) GetComments(ctx context.Context, contentID string, limit, offset int) ([]domain.Comment, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}
	return u.repo.GetCommentsByContentID(ctx, contentID, limit, offset)
}

func (u *contentUsecase) DeleteComment(ctx context.Context, contentID, commentID, userID, role string) error {
	c, err := u.repo.GetCommentByID(ctx, commentID)
	if err != nil {
		return err
	}

	if role != "admin" && c.AuthorID != userID {
		return domain.ErrContentForbidden
	}

	return u.repo.DeleteComment(ctx, commentID)
}

func (u *contentUsecase) FlagContent(ctx context.Context, id, reason string) error {
	if reason == "" {
		return errors.New("reason is required to flag content")
	}
	return u.repo.FlagContent(ctx, id, reason)
}

// Series
func (u *contentUsecase) CreateSeries(ctx context.Context, authorID string, req *domain.CreateSeriesRequest) (*domain.ContentSeries, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, errors.New("title is required")
	}

	slug := strings.TrimSpace(req.Slug)
	if slug == "" {
		base := strings.ToLower(strings.Map(func(r rune) rune {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
				return r
			}
			return '-'
		}, req.Title))
		base = strings.Trim(base, "-")
		if base == "" {
			base = "series"
		}
		slug = fmt.Sprintf("%s-%d", base, time.Now().UnixNano()%1000000)
	}

	desc := req.Description
	// If the description is valid JSON (e.g. masterclass metadata), preserve without HTML-escaping
	if !json.Valid([]byte(desc)) {
		desc = sanitize.PlainText(desc)
	}

	s := &domain.ContentSeries{
		AuthorID:    authorID,
		Title:       sanitize.PlainText(req.Title),
		Description: desc,
		Slug:        slug,
	}
	if err := u.repo.CreateSeries(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

func (u *contentUsecase) GetSeries(ctx context.Context, id string) (*domain.ContentSeries, error) {
	return u.repo.GetSeriesByID(ctx, id)
}

func (u *contentUsecase) UpdateSeries(ctx context.Context, id, authorID, role string, req *domain.UpdateSeriesRequest) (*domain.ContentSeries, error) {
	existing, err := u.repo.GetSeriesByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if role != "admin" && existing.AuthorID != authorID {
		return nil, errors.New("forbidden: cannot edit series owned by another user")
	}

	if strings.TrimSpace(req.Title) != "" {
		existing.Title = sanitize.PlainText(req.Title)
	}
	if strings.TrimSpace(req.Slug) != "" {
		existing.Slug = strings.TrimSpace(req.Slug)
	}
	if req.Description != "" {
		desc := req.Description
		if !json.Valid([]byte(desc)) {
			desc = sanitize.PlainText(desc)
		}
		existing.Description = desc
	}

	if err := u.repo.UpdateSeries(ctx, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

func (u *contentUsecase) DeleteSeries(ctx context.Context, id, authorID, role string) error {
	existing, err := u.repo.GetSeriesByID(ctx, id)
	if err != nil {
		return err
	}
	targetAuthor := authorID
	if role == "admin" {
		targetAuthor = ""
	} else if existing.AuthorID != authorID {
		return errors.New("forbidden: cannot delete series owned by another user")
	}
	return u.repo.DeleteSeries(ctx, id, targetAuthor)
}

func (u *contentUsecase) AddSeriesItem(ctx context.Context, seriesID string, req *domain.AddSeriesItemRequest) error {
	return u.repo.AddSeriesItem(ctx, seriesID, req.ContentID, req.OrderIndex)
}

func (u *contentUsecase) ListSeries(ctx context.Context) ([]domain.ContentSeries, error) {
	return u.repo.ListSeries(ctx)
}

func (u *contentUsecase) ListMySeries(ctx context.Context, authorID string) ([]domain.ContentSeries, error) {
	return u.repo.ListSeriesByAuthor(ctx, authorID)
}

// Bookmarks & Likes
func (u *contentUsecase) BookmarkContent(ctx context.Context, userID, contentID string) error {
	return u.repo.BookmarkContent(ctx, userID, contentID)
}

func (u *contentUsecase) UnbookmarkContent(ctx context.Context, userID, contentID string) error {
	return u.repo.UnbookmarkContent(ctx, userID, contentID)
}

func (u *contentUsecase) GetBookmarks(ctx context.Context, userID string) ([]domain.Content, error) {
	return u.repo.GetBookmarks(ctx, userID)
}

func (u *contentUsecase) LikeContent(ctx context.Context, userID, contentID string) error {
	return u.repo.LikeContent(ctx, userID, contentID)
}

func (u *contentUsecase) UnlikeContent(ctx context.Context, userID, contentID string) error {
	return u.repo.UnlikeContent(ctx, userID, contentID)
}

// Q&A
func (u *contentUsecase) AskQuestion(ctx context.Context, authorID string, req *domain.AskQuestionRequest) (*domain.Question, error) {
	cleanTitle := sanitize.PlainText(req.Title)
	cleanBody := sanitize.HTML(req.Body)
	if cleanTitle == "" || cleanBody == "" {
		return nil, errors.New("title and body are required")
	}
	q := &domain.Question{
		AuthorID: authorID,
		Title:    cleanTitle,
		Body:     cleanBody,
		Tags:     req.Tags,
	}
	if err := u.repo.CreateQuestion(ctx, q); err != nil {
		return nil, err
	}
	return q, nil
}

func (u *contentUsecase) GetQuestion(ctx context.Context, id string) (*domain.Question, error) {
	return u.repo.GetQuestionByID(ctx, id)
}

func (u *contentUsecase) ListQuestions(ctx context.Context, tag string, limit, offset int) ([]domain.Question, error) {
	if limit <= 0 {
		limit = 20
	}
	return u.repo.ListQuestions(ctx, tag, limit, offset)
}

func (u *contentUsecase) AnswerQuestion(ctx context.Context, questionID, authorID string, req *domain.PostAnswerRequest) (*domain.Answer, error) {
	cleanBody := sanitize.HTML(req.Body)
	if cleanBody == "" {
		return nil, errors.New("answer body is required")
	}
	a := &domain.Answer{
		QuestionID: questionID,
		AuthorID:   authorID,
		Body:       cleanBody,
	}
	if err := u.repo.CreateAnswer(ctx, a); err != nil {
		return nil, err
	}
	return a, nil
}

func (u *contentUsecase) AcceptAnswer(ctx context.Context, questionID, answerID, userID string) error {
	q, err := u.repo.GetQuestionByID(ctx, questionID)
	if err != nil {
		return err
	}
	if q.AuthorID != userID {
		return errors.New("only the question author can accept an answer")
	}
	return u.repo.AcceptAnswer(ctx, questionID, answerID)
}
