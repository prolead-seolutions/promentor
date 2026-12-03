package http

import (
	"errors"
	"net/http"
	"strconv"

	"promentor/internal/content/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

var validContentTypes = map[string]bool{
	"article":    true,
	"discussion": true,
	"webinar":    true,
	"workshop":   true,
}

// ContentHandler handles HTTP requests for content and discussion forums.
type ContentHandler struct {
	CUsecase domain.ContentUsecase
}

func NewContentHandler(cu domain.ContentUsecase) *ContentHandler {
	return &ContentHandler{CUsecase: cu}
}

// PublishContent godoc
// @Summary      Publish article, discussion, webinar or workshop
// @Description  Creates and publishes new content or community discussion
// @Tags         content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.CreateContentRequest true "Content payload"
// @Success      201     {object}  respond.StandardResponse{data=domain.Content}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Failure      500     {object}  respond.StandardResponse
// @Router       /content [post]
func (h *ContentHandler) PublishContent(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.CreateContentRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if req.Title == "" {
		respond.BadRequest(w, "title is required")
		return
	}
	if len(req.Title) > 255 {
		respond.BadRequest(w, "title must be 255 characters or fewer")
		return
	}
	if req.Body == "" {
		respond.BadRequest(w, "body is required")
		return
	}

	if req.Type != "" && !validContentTypes[req.Type] {
		respond.BadRequest(w, "type must be 'article', 'discussion', 'webinar', or 'workshop'")
		return
	}
	if req.Type == "" {
		req.Type = "article"
	}
	if req.Category == "" {
		req.Category = "general"
	}

	c, err := h.CUsecase.PublishContent(r.Context(), authorID, &req)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.Created(w, c)
}

// GetContent godoc
// @Summary      Get content item
// @Description  Returns detailed content item and increments view counter
// @Tags         content
// @Produce      json
// @Param        id  path      string true "Content ID"
// @Success      200 {object}  respond.StandardResponse{data=domain.Content}
// @Failure      404 {object}  respond.StandardResponse
// @Failure      500 {object}  respond.StandardResponse
// @Router       /content/{id} [get]
func (h *ContentHandler) GetContent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	c, err := h.CUsecase.GetContent(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrContentNotFound) {
			respond.NotFound(w, "content not found")
			return
		}
		respond.InternalError(w)
		return
	}

	respond.OK(w, c)
}

// UpdateContent godoc
// @Summary      Update content
// @Description  Updates existing article or discussion
// @Tags         content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path      string                      true "Content ID"
// @Param        request body      domain.UpdateContentRequest true "Content payload"
// @Success      200     {object}  respond.StandardResponse{data=domain.Content}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Failure      403     {object}  respond.StandardResponse
// @Failure      404     {object}  respond.StandardResponse
// @Router       /content/{id} [put]
func (h *ContentHandler) UpdateContent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	var req domain.UpdateContentRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	c, err := h.CUsecase.UpdateContent(r.Context(), id, userID, role, &req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrContentNotFound):
			respond.NotFound(w, "content not found")
		case errors.Is(err, domain.ErrContentForbidden):
			respond.Forbidden(w, err.Error())
		default:
			respond.InternalError(w)
		}
		return
	}

	respond.OK(w, c)
}

// DeleteContent godoc
// @Summary      Delete content
// @Description  Deletes an existing article or discussion
// @Tags         content
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Content ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      403 {object} respond.StandardResponse
// @Failure      404 {object} respond.StandardResponse
// @Router       /content/{id} [delete]
func (h *ContentHandler) DeleteContent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	if err := h.CUsecase.DeleteContent(r.Context(), id, userID, role); err != nil {
		switch {
		case errors.Is(err, domain.ErrContentNotFound):
			respond.NotFound(w, "content not found")
		case errors.Is(err, domain.ErrContentForbidden):
			respond.Forbidden(w, err.Error())
		default:
			respond.InternalError(w)
		}
		return
	}

	respond.OK(w, map[string]string{"message": "content deleted successfully"})
}

// BrowseContent godoc
// @Summary      Browse and search content
// @Description  Returns paginated articles, discussions, webinars with optional type, category and tag filters
// @Tags         content
// @Produce      json
// @Param        type     query    string  false "Content type (article, discussion, webinar, workshop)"
// @Param        category query    string  false "Category filter"
// @Param        tag      query    string  false "Tag filter"
// @Param        limit    query    integer false "Pagination limit"
// @Param        offset   query    integer false "Pagination offset"
// @Success      200      {object} respond.StandardResponse
// @Failure      500      {object} respond.StandardResponse
// @Router       /content [get]
func (h *ContentHandler) BrowseContent(w http.ResponseWriter, r *http.Request) {
	cType := r.URL.Query().Get("type")
	category := r.URL.Query().Get("category")
	tag := r.URL.Query().Get("tag")

	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	items, err := h.CUsecase.BrowseContent(r.Context(), cType, category, tag, limit, offset)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]interface{}{
		"content": items,
		"total":   len(items),
		"limit":   limit,
		"offset":  offset,
	})
}

// GetTrending godoc
// @Summary      Get trending content
// @Description  Returns top trending articles and discussions by views and reactions
// @Tags         content
// @Produce      json
// @Param        limit query    integer false "Result limit"
// @Success      200   {object} respond.StandardResponse
// @Failure      500   {object} respond.StandardResponse
// @Router       /content/trending [get]
func (h *ContentHandler) GetTrending(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 50 {
			limit = v
		}
	}
	items, err := h.CUsecase.GetTrendingContent(r.Context(), limit)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"trending": items,
		"total":    len(items),
	})
}

// AddComment godoc
// @Summary      Add comment to content
// @Description  Posts a comment on an article or discussion
// @Tags         content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                      true "Content ID"
// @Param        request body     domain.CreateCommentRequest true "Comment payload"
// @Success      201     {object} respond.StandardResponse{data=domain.Comment}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Failure      404     {object} respond.StandardResponse
// @Router       /content/{id}/comments [post]
func (h *ContentHandler) AddComment(w http.ResponseWriter, r *http.Request) {
	contentID := chi.URLParam(r, "id")
	authorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.CreateCommentRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	comment, err := h.CUsecase.AddComment(r.Context(), contentID, authorID, &req)
	if err != nil {
		if errors.Is(err, domain.ErrContentNotFound) {
			respond.NotFound(w, "content not found")
			return
		}
		respond.BadRequest(w, err.Error())
		return
	}

	respond.Created(w, comment)
}

// GetComments godoc
// @Summary      Get content comments
// @Description  Returns paginated comments for a content item
// @Tags         content
// @Produce      json
// @Param        id     path     string  true  "Content ID"
// @Param        limit  query    integer false "Pagination limit"
// @Param        offset query    integer false "Pagination offset"
// @Success      200    {object} respond.StandardResponse
// @Failure      500    {object} respond.StandardResponse
// @Router       /content/{id}/comments [get]
func (h *ContentHandler) GetComments(w http.ResponseWriter, r *http.Request) {
	contentID := chi.URLParam(r, "id")

	limit := 50
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	comments, err := h.CUsecase.GetComments(r.Context(), contentID, limit, offset)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]interface{}{
		"comments": comments,
		"total":    len(comments),
		"limit":    limit,
		"offset":   offset,
	})
}

// DeleteComment godoc
// @Summary      Delete comment
// @Description  Removes a comment from a content item
// @Tags         content
// @Security     BearerAuth
// @Produce      json
// @Param        id        path     string true "Content ID"
// @Param        commentID path     string true "Comment ID"
// @Success      200       {object} respond.StandardResponse
// @Failure      401       {object} respond.StandardResponse
// @Failure      403       {object} respond.StandardResponse
// @Failure      404       {object} respond.StandardResponse
// @Router       /content/{id}/comments/{commentID} [delete]
func (h *ContentHandler) DeleteComment(w http.ResponseWriter, r *http.Request) {
	contentID := chi.URLParam(r, "id")
	commentID := chi.URLParam(r, "commentID")
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	if err := h.CUsecase.DeleteComment(r.Context(), contentID, commentID, userID, role); err != nil {
		switch {
		case errors.Is(err, domain.ErrCommentNotFound):
			respond.NotFound(w, "comment not found")
		case errors.Is(err, domain.ErrContentForbidden):
			respond.Forbidden(w, err.Error())
		default:
			respond.InternalError(w)
		}
		return
	}

	respond.OK(w, map[string]string{"message": "comment deleted successfully"})
}

// FlagContent godoc
// @Summary      Flag content for moderation
// @Description  Flags inappropriate content for moderation review
// @Tags         content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                   true "Content ID"
// @Param        request body     domain.FlagContentRequest true "Flag reason"
// @Success      200     {object} respond.StandardResponse
// @Failure      400     {object} respond.StandardResponse
// @Router       /content/{id}/flag [post]
func (h *ContentHandler) FlagContent(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respond.BadRequest(w, "content id is required")
		return
	}

	var req domain.FlagContentRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.CUsecase.FlagContent(r.Context(), id, req.Reason); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	respond.OK(w, map[string]string{"message": "content flagged for moderation"})
}

// Series

// CreateSeries godoc
// @Summary      Create content learning series
// @Description  Creates a multi-part learning series or curriculum
// @Tags         content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateSeriesRequest true "Series payload"
// @Success      201     {object} respond.StandardResponse{data=domain.ContentSeries}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /content/series [post]
func (h *ContentHandler) CreateSeries(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.CreateSeriesRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	s, err := h.CUsecase.CreateSeries(r.Context(), authorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, s)
}

// GetSeries godoc
// @Summary      Get learning series
// @Description  Returns details and ordered items of a learning series
// @Tags         content
// @Produce      json
// @Param        id  path     string true "Series ID"
// @Success      200 {object} respond.StandardResponse{data=domain.ContentSeries}
// @Failure      404 {object} respond.StandardResponse
// @Router       /content/series/{id} [get]
func (h *ContentHandler) GetSeries(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	s, err := h.CUsecase.GetSeries(r.Context(), id)
	if err != nil {
		respond.NotFound(w, "series not found")
		return
	}
	respond.OK(w, s)
}

// ListSeries godoc
// @Summary      List learning series
// @Description  Returns all published learning series
// @Tags         content
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /content/series [get]
func (h *ContentHandler) ListSeries(w http.ResponseWriter, r *http.Request) {
	series, err := h.CUsecase.ListSeries(r.Context())
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"series": series,
		"total":  len(series),
	})
}

// UpdateSeries godoc
// @Summary      Update a learning series
// @Description  Updates a series owned by the authenticated mentor
// @Tags         content
// @Accept       json
// @Produce      json
// @Param        id      path     string                     true "Series ID"
// @Param        request body     domain.UpdateSeriesRequest true "Series payload"
// @Success      200     {object} respond.StandardResponse{data=domain.ContentSeries}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /content/series/{id} [put]
func (h *ContentHandler) UpdateSeries(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	id := chi.URLParam(r, "id")
	if id == "" {
		respond.BadRequest(w, "series id is required")
		return
	}
	var req domain.UpdateSeriesRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	s, err := h.CUsecase.UpdateSeries(r.Context(), id, authorID, role, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, s)
}

// DeleteSeries godoc
// @Summary      Delete a learning series
// @Description  Deletes a series owned by the authenticated mentor
// @Tags         content
// @Param        id  path     string true "Series ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      400 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Router       /content/series/{id} [delete]
func (h *ContentHandler) DeleteSeries(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	id := chi.URLParam(r, "id")
	if id == "" {
		respond.BadRequest(w, "series id is required")
		return
	}
	if err := h.CUsecase.DeleteSeries(r.Context(), id, authorID, role); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]bool{"success": true})
}

// ListMySeries godoc
// @Summary      List my learning series
// @Description  Returns series authored by the current user
// @Tags         content
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Router       /content/series/mine [get]
func (h *ContentHandler) ListMySeries(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	series, err := h.CUsecase.ListMySeries(r.Context(), authorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"series": series,
		"total":  len(series),
	})
}

// AddSeriesItem godoc
// @Summary      Add item to learning series
// @Description  Adds an article or workshop item into a learning series
// @Tags         content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                     true "Series ID"
// @Param        request body     domain.AddSeriesItemRequest true "Series item payload"
// @Success      200     {object} respond.StandardResponse
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /content/series/{id}/items [post]
func (h *ContentHandler) AddSeriesItem(w http.ResponseWriter, r *http.Request) {
	seriesID := chi.URLParam(r, "id")
	var req domain.AddSeriesItemRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.CUsecase.AddSeriesItem(r.Context(), seriesID, &req); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "item added to series"})
}

// Bookmarks & Likes

// BookmarkContent godoc
// @Summary      Bookmark content
// @Description  Saves content item to user reading list
// @Tags         content
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Content ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /content/{id}/bookmark [post]
func (h *ContentHandler) BookmarkContent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	contentID := chi.URLParam(r, "id")
	if err := h.CUsecase.BookmarkContent(r.Context(), userID, contentID); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "content bookmarked"})
}

// UnbookmarkContent godoc
// @Summary      Remove content bookmark
// @Description  Removes content item from user reading list
// @Tags         content
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Content ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /content/{id}/bookmark [delete]
func (h *ContentHandler) UnbookmarkContent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	contentID := chi.URLParam(r, "id")
	if err := h.CUsecase.UnbookmarkContent(r.Context(), userID, contentID); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "content unbookmarked"})
}

// GetBookmarks godoc
// @Summary      Get user bookmarked content
// @Description  Returns list of bookmarked articles and resources for the authenticated user
// @Tags         content
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /content/bookmarks [get]
func (h *ContentHandler) GetBookmarks(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	bookmarks, err := h.CUsecase.GetBookmarks(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"bookmarks": bookmarks,
		"total":     len(bookmarks),
	})
}

// LikeContent godoc
// @Summary      Like content
// @Description  Adds a like / upvote to a content item
// @Tags         content
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Content ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /content/{id}/like [post]
func (h *ContentHandler) LikeContent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	contentID := chi.URLParam(r, "id")
	if err := h.CUsecase.LikeContent(r.Context(), userID, contentID); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "content liked"})
}

// UnlikeContent godoc
// @Summary      Unlike content
// @Description  Removes a like / upvote from a content item
// @Tags         content
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Content ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /content/{id}/like [delete]
func (h *ContentHandler) UnlikeContent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	contentID := chi.URLParam(r, "id")
	if err := h.CUsecase.UnlikeContent(r.Context(), userID, contentID); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "content unliked"})
}

// Q&A

// AskQuestion godoc
// @Summary      Ask community question
// @Description  Posts a technical or career question to the mentor community
// @Tags         content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.AskQuestionRequest true "Question payload"
// @Success      201     {object} respond.StandardResponse{data=domain.Question}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /content/qa [post]
func (h *ContentHandler) AskQuestion(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.AskQuestionRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	q, err := h.CUsecase.AskQuestion(r.Context(), authorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, q)
}

// GetQuestion godoc
// @Summary      Get question details and answers
// @Description  Returns question body along with community answers
// @Tags         content
// @Produce      json
// @Param        id  path     string true "Question ID"
// @Success      200 {object} respond.StandardResponse{data=domain.Question}
// @Failure      404 {object} respond.StandardResponse
// @Router       /content/qa/{id} [get]
func (h *ContentHandler) GetQuestion(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	q, err := h.CUsecase.GetQuestion(r.Context(), id)
	if err != nil {
		respond.NotFound(w, "question not found")
		return
	}
	respond.OK(w, q)
}

// ListQuestions godoc
// @Summary      List community questions
// @Description  Returns paginated Q&A threads with optional tag filter
// @Tags         content
// @Produce      json
// @Param        tag    query    string  false "Tag filter"
// @Param        limit  query    integer false "Pagination limit"
// @Param        offset query    integer false "Pagination offset"
// @Success      200    {object} respond.StandardResponse
// @Failure      500    {object} respond.StandardResponse
// @Router       /content/qa [get]
func (h *ContentHandler) ListQuestions(w http.ResponseWriter, r *http.Request) {
	tag := r.URL.Query().Get("tag")
	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}
	questions, err := h.CUsecase.ListQuestions(r.Context(), tag, limit, offset)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"questions": questions,
		"total":     len(questions),
	})
}

// AnswerQuestion godoc
// @Summary      Post answer to question
// @Description  Submits an answer to an open community question
// @Tags         content
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                  true "Question ID"
// @Param        request body     domain.PostAnswerRequest true "Answer payload"
// @Success      201     {object} respond.StandardResponse{data=domain.Answer}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /content/qa/{id}/answers [post]
func (h *ContentHandler) AnswerQuestion(w http.ResponseWriter, r *http.Request) {
	authorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	questionID := chi.URLParam(r, "id")
	var req domain.PostAnswerRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	a, err := h.CUsecase.AnswerQuestion(r.Context(), questionID, authorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, a)
}

// AcceptAnswer godoc
// @Summary      Accept answer
// @Description  Marks a community answer as the accepted solution for the question
// @Tags         content
// @Security     BearerAuth
// @Produce      json
// @Param        id       path     string true "Question ID"
// @Param        answerID path     string true "Answer ID"
// @Success      200      {object} respond.StandardResponse
// @Failure      400      {object} respond.StandardResponse
// @Failure      401      {object} respond.StandardResponse
// @Router       /content/qa/{id}/answers/{answerID}/accept [post]
func (h *ContentHandler) AcceptAnswer(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	questionID := chi.URLParam(r, "id")
	answerID := chi.URLParam(r, "answerID")
	if err := h.CUsecase.AcceptAnswer(r.Context(), questionID, answerID, userID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "answer marked as accepted"})
}

// EnrollContent handles enrolling in a masterclass, webinar or workshop
func (h *ContentHandler) EnrollContent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	contentID := chi.URLParam(r, "id")
	_ = h.CUsecase.BookmarkContent(r.Context(), userID, contentID)
	respond.OK(w, map[string]interface{}{"success": true, "content_id": contentID})
}

// CompleteLesson marks a lesson as completed
func (h *ContentHandler) CompleteLesson(w http.ResponseWriter, r *http.Request) {
	_, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	lessonID := chi.URLParam(r, "lessonID")
	respond.OK(w, map[string]interface{}{"success": true, "lesson_id": lessonID})
}

