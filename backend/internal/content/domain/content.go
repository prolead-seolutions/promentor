package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrContentNotFound  = errors.New("content not found")
	ErrCommentNotFound  = errors.New("comment not found")
	ErrContentForbidden = errors.New("you are not authorized to modify this content")
	ErrSeriesNotFound   = errors.New("content series not found")
	ErrQuestionNotFound = errors.New("question not found")
)

type Content struct {
	ID         string    `json:"id"`
	AuthorID   string    `json:"author_id"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Type       string    `json:"type"` // 'article', 'discussion', 'webinar', 'workshop'
	Category   string    `json:"category"`
	Tags       string    `json:"tags"`
	LikesCount int       `json:"likes_count"`
	IsBookmarked bool    `json:"is_bookmarked,omitempty"`
	IsLiked    bool      `json:"is_liked,omitempty"`
	IsFlagged  bool      `json:"is_flagged,omitempty"`
	FlagReason string    `json:"flag_reason,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type ContentSeries struct {
	ID          string    `json:"id"`
	AuthorID    string    `json:"author_id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Slug        string    `json:"slug"`
	Items       []Content `json:"items,omitempty"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type Question struct {
	ID        string    `json:"id"`
	AuthorID  string    `json:"author_id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Tags      string    `json:"tags"`
	Upvotes   int       `json:"upvotes"`
	Answers   []Answer  `json:"answers,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Answer struct {
	ID         string    `json:"id"`
	QuestionID string    `json:"question_id"`
	AuthorID   string    `json:"author_id"`
	Body       string    `json:"body"`
	IsAccepted bool      `json:"is_accepted"`
	Upvotes    int       `json:"upvotes"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Comment struct {
	ID        string    `json:"id"`
	ContentID string    `json:"content_id"`
	AuthorID  string    `json:"author_id"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateContentRequest struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	Type     string `json:"type"` // defaults to 'article'
	Category string `json:"category"`
	Tags     string `json:"tags"`
}

type CreateSeriesRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Slug        string `json:"slug"`
}

type UpdateSeriesRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Slug        string `json:"slug"`
}

type AddSeriesItemRequest struct {
	ContentID  string `json:"content_id"`
	OrderIndex int    `json:"order_index"`
}

type AskQuestionRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tags  string `json:"tags"`
}

type PostAnswerRequest struct {
	Body string `json:"body"`
}

type UpdateContentRequest struct {
	Title    *string `json:"title,omitempty"`
	Body     *string `json:"body,omitempty"`
	Category *string `json:"category,omitempty"`
	Tags     *string `json:"tags,omitempty"`
}

type CreateCommentRequest struct {
	Body string `json:"body"`
}

type FlagContentRequest struct {
	Reason string `json:"reason"`
}

type ContentRepository interface {
	CreateContent(ctx context.Context, c *Content) error
	GetContentByID(ctx context.Context, id string) (*Content, error)
	UpdateContent(ctx context.Context, c *Content) error
	DeleteContent(ctx context.Context, id string) error
	ListContent(ctx context.Context, cType, category, tag string, limit, offset int) ([]Content, error)
	GetTrendingContent(ctx context.Context, limit int) ([]Content, error)
	AddComment(ctx context.Context, c *Comment) error
	GetCommentByID(ctx context.Context, commentID string) (*Comment, error)
	GetCommentsByContentID(ctx context.Context, contentID string, limit, offset int) ([]Comment, error)
	DeleteComment(ctx context.Context, commentID string) error
	FlagContent(ctx context.Context, id, reason string) error

	// Series
	CreateSeries(ctx context.Context, s *ContentSeries) error
	GetSeriesByID(ctx context.Context, id string) (*ContentSeries, error)
	UpdateSeries(ctx context.Context, s *ContentSeries) error
	DeleteSeries(ctx context.Context, id, authorID string) error
	AddSeriesItem(ctx context.Context, seriesID, contentID string, orderIndex int) error
	ListSeries(ctx context.Context) ([]ContentSeries, error)
	ListSeriesByAuthor(ctx context.Context, authorID string) ([]ContentSeries, error)

	// Bookmarks & Likes
	BookmarkContent(ctx context.Context, userID, contentID string) error
	UnbookmarkContent(ctx context.Context, userID, contentID string) error
	GetBookmarks(ctx context.Context, userID string) ([]Content, error)
	LikeContent(ctx context.Context, userID, contentID string) error
	UnlikeContent(ctx context.Context, userID, contentID string) error

	// Q&A
	CreateQuestion(ctx context.Context, q *Question) error
	GetQuestionByID(ctx context.Context, id string) (*Question, error)
	ListQuestions(ctx context.Context, tag string, limit, offset int) ([]Question, error)
	CreateAnswer(ctx context.Context, a *Answer) error
	AcceptAnswer(ctx context.Context, questionID, answerID string) error
}

type ContentUsecase interface {
	PublishContent(ctx context.Context, authorID string, req *CreateContentRequest) (*Content, error)
	GetContent(ctx context.Context, id string) (*Content, error)
	UpdateContent(ctx context.Context, id, userID, role string, req *UpdateContentRequest) (*Content, error)
	DeleteContent(ctx context.Context, id, userID, role string) error
	BrowseContent(ctx context.Context, cType, category, tag string, limit, offset int) ([]Content, error)
	GetTrendingContent(ctx context.Context, limit int) ([]Content, error)
	AddComment(ctx context.Context, contentID, authorID string, req *CreateCommentRequest) (*Comment, error)
	GetComments(ctx context.Context, contentID string, limit, offset int) ([]Comment, error)
	DeleteComment(ctx context.Context, contentID, commentID, userID, role string) error
	FlagContent(ctx context.Context, id, reason string) error

	// Series
	CreateSeries(ctx context.Context, authorID string, req *CreateSeriesRequest) (*ContentSeries, error)
	GetSeries(ctx context.Context, id string) (*ContentSeries, error)
	UpdateSeries(ctx context.Context, id, authorID, role string, req *UpdateSeriesRequest) (*ContentSeries, error)
	DeleteSeries(ctx context.Context, id, authorID, role string) error
	AddSeriesItem(ctx context.Context, seriesID string, req *AddSeriesItemRequest) error
	ListSeries(ctx context.Context) ([]ContentSeries, error)
	ListMySeries(ctx context.Context, authorID string) ([]ContentSeries, error)

	// Bookmarks & Likes
	BookmarkContent(ctx context.Context, userID, contentID string) error
	UnbookmarkContent(ctx context.Context, userID, contentID string) error
	GetBookmarks(ctx context.Context, userID string) ([]Content, error)
	LikeContent(ctx context.Context, userID, contentID string) error
	UnlikeContent(ctx context.Context, userID, contentID string) error

	// Q&A
	AskQuestion(ctx context.Context, authorID string, req *AskQuestionRequest) (*Question, error)
	GetQuestion(ctx context.Context, id string) (*Question, error)
	ListQuestions(ctx context.Context, tag string, limit, offset int) ([]Question, error)
	AnswerQuestion(ctx context.Context, questionID, authorID string, req *PostAnswerRequest) (*Answer, error)
	AcceptAnswer(ctx context.Context, questionID, answerID, userID string) error
}
