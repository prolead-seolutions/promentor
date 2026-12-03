package usecase

import (
	"context"
	"errors"
	"testing"

	"promentor/internal/content/domain"
)

type mockContentRepo struct {
	contents map[string]*domain.Content
	comments map[string]*domain.Comment
}

func newMockContentRepo() *mockContentRepo {
	return &mockContentRepo{
		contents: make(map[string]*domain.Content),
		comments: make(map[string]*domain.Comment),
	}
}

func (m *mockContentRepo) CreateContent(ctx context.Context, c *domain.Content) error {
	c.ID = "content-1"
	m.contents[c.ID] = c
	return nil
}

func (m *mockContentRepo) GetContentByID(ctx context.Context, id string) (*domain.Content, error) {
	if c, ok := m.contents[id]; ok {
		return c, nil
	}
	return nil, domain.ErrContentNotFound
}

func (m *mockContentRepo) UpdateContent(ctx context.Context, c *domain.Content) error {
	m.contents[c.ID] = c
	return nil
}

func (m *mockContentRepo) DeleteContent(ctx context.Context, id string) error {
	delete(m.contents, id)
	return nil
}

func (m *mockContentRepo) ListContent(ctx context.Context, cType, category, tag string, limit, offset int) ([]domain.Content, error) {
	var list []domain.Content
	for _, c := range m.contents {
		list = append(list, *c)
	}
	return list, nil
}

func (m *mockContentRepo) AddComment(ctx context.Context, c *domain.Comment) error {
	c.ID = "comment-1"
	m.comments[c.ID] = c
	return nil
}

func (m *mockContentRepo) GetCommentByID(ctx context.Context, commentID string) (*domain.Comment, error) {
	if c, ok := m.comments[commentID]; ok {
		return c, nil
	}
	return nil, domain.ErrCommentNotFound
}

func (m *mockContentRepo) GetCommentsByContentID(ctx context.Context, contentID string, limit, offset int) ([]domain.Comment, error) {
	var list []domain.Comment
	for _, c := range m.comments {
		if c.ContentID == contentID {
			list = append(list, *c)
		}
	}
	return list, nil
}

func (m *mockContentRepo) DeleteComment(ctx context.Context, commentID string) error {
	delete(m.comments, commentID)
	return nil
}

func (m *mockContentRepo) FlagContent(ctx context.Context, id, reason string) error {
	if c, ok := m.contents[id]; ok {
		c.IsFlagged = true
		c.FlagReason = reason
		return nil
	}
	return domain.ErrContentNotFound
}

func (m *mockContentRepo) GetTrendingContent(ctx context.Context, limit int) ([]domain.Content, error) {
	return nil, nil
}
func (m *mockContentRepo) CreateSeries(ctx context.Context, s *domain.ContentSeries) error {
	s.ID = "series-1"
	return nil
}
func (m *mockContentRepo) GetSeriesByID(ctx context.Context, id string) (*domain.ContentSeries, error) {
	return &domain.ContentSeries{ID: id, Title: "Go Series"}, nil
}
func (m *mockContentRepo) UpdateSeries(ctx context.Context, s *domain.ContentSeries) error {
	return nil
}
func (m *mockContentRepo) DeleteSeries(ctx context.Context, id, authorID string) error {
	return nil
}
func (m *mockContentRepo) AddSeriesItem(ctx context.Context, seriesID, contentID string, orderIndex int) error {
	return nil
}
func (m *mockContentRepo) ListSeries(ctx context.Context) ([]domain.ContentSeries, error) {
	return nil, nil
}
func (m *mockContentRepo) ListSeriesByAuthor(ctx context.Context, authorID string) ([]domain.ContentSeries, error) {
	return []domain.ContentSeries{{ID: "series-1", AuthorID: authorID, Title: "Go Series"}}, nil
}
func (m *mockContentRepo) BookmarkContent(ctx context.Context, userID, contentID string) error {
	return nil
}
func (m *mockContentRepo) UnbookmarkContent(ctx context.Context, userID, contentID string) error {
	return nil
}
func (m *mockContentRepo) GetBookmarks(ctx context.Context, userID string) ([]domain.Content, error) {
	return nil, nil
}
func (m *mockContentRepo) LikeContent(ctx context.Context, userID, contentID string) error {
	return nil
}
func (m *mockContentRepo) UnlikeContent(ctx context.Context, userID, contentID string) error {
	return nil
}
func (m *mockContentRepo) CreateQuestion(ctx context.Context, q *domain.Question) error {
	q.ID = "q-1"
	return nil
}
func (m *mockContentRepo) GetQuestionByID(ctx context.Context, id string) (*domain.Question, error) {
	return &domain.Question{ID: id, AuthorID: "author-1", Title: "Help with Go"}, nil
}
func (m *mockContentRepo) ListQuestions(ctx context.Context, tag string, limit, offset int) ([]domain.Question, error) {
	return nil, nil
}
func (m *mockContentRepo) CreateAnswer(ctx context.Context, a *domain.Answer) error {
	a.ID = "ans-1"
	return nil
}
func (m *mockContentRepo) AcceptAnswer(ctx context.Context, questionID, answerID string) error {
	return nil
}


func TestContent_PublishUpdateDeleteAndComments(t *testing.T) {
	repo := newMockContentRepo()
	uc := NewContentUsecase(repo)
	ctx := context.Background()

	authorID := "author-1"
	otherUser := "user-2"

	// 1. Publish content
	content, err := uc.PublishContent(ctx, authorID, &domain.CreateContentRequest{
		Title:    "Introduction to Go",
		Body:     "Go is an open source programming language...",
		Type:     "article",
		Category: "programming",
	})
	if err != nil {
		t.Fatalf("unexpected publish error: %v", err)
	}

	// 2. Non-author cannot update content (Gap 12)
	newTitle := "Updated Title"
	_, err = uc.UpdateContent(ctx, content.ID, otherUser, "mentee", &domain.UpdateContentRequest{Title: &newTitle})
	if !errors.Is(err, domain.ErrContentForbidden) {
		t.Errorf("expected ErrContentForbidden when other user updates content, got %v", err)
	}

	// Author can update content
	updated, err := uc.UpdateContent(ctx, content.ID, authorID, "mentor", &domain.UpdateContentRequest{Title: &newTitle})
	if err != nil {
		t.Fatalf("unexpected update error: %v", err)
	}
	if updated.Title != newTitle {
		t.Errorf("expected title %s, got %s", newTitle, updated.Title)
	}

	// 3. Add comment
	comment, err := uc.AddComment(ctx, content.ID, otherUser, &domain.CreateCommentRequest{Body: "Great article!"})
	if err != nil {
		t.Fatalf("unexpected comment error: %v", err)
	}

	// 4. Non-author cannot delete comment (Gap 13)
	err = uc.DeleteComment(ctx, content.ID, comment.ID, "intruder", "mentee")
	if !errors.Is(err, domain.ErrContentForbidden) {
		t.Errorf("expected ErrContentForbidden deleting comment, got %v", err)
	}

	// Author of comment can delete it
	err = uc.DeleteComment(ctx, content.ID, comment.ID, otherUser, "mentee")
	if err != nil {
		t.Fatalf("unexpected delete comment error: %v", err)
	}

	// 5. Author can delete content
	err = uc.DeleteContent(ctx, content.ID, authorID, "mentor")
	if err != nil {
		t.Fatalf("unexpected delete content error: %v", err)
	}
}
