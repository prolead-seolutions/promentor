package http

import (
	"errors"
	"net/http"
	"strconv"

	"promentor/internal/review/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

// ReviewHandler handles HTTP requests for reviews.
type ReviewHandler struct {
	RUsecase domain.ReviewUsecase
}

func NewReviewHandler(ru domain.ReviewUsecase) *ReviewHandler {
	return &ReviewHandler{RUsecase: ru}
}

// SubmitReview godoc
// @Summary      Submit a session review
// @Description  Submits rating, feedback, and skill tags for a completed session
// @Tags         reviews
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.CreateReviewRequest true "Review payload"
// @Success      201     {object}  respond.StandardResponse{data=domain.Review}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Failure      403     {object}  respond.StandardResponse
// @Router       /reviews [post]
func (h *ReviewHandler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	reviewerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.CreateReviewRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if req.SessionID == "" {
		respond.BadRequest(w, "session_id is required")
		return
	}
	if req.RevieweeID == "" {
		respond.BadRequest(w, "reviewee_id is required")
		return
	}
	if req.Rating < 1 || req.Rating > 5 {
		respond.BadRequest(w, "rating must be between 1 and 5")
		return
	}

	rev, err := h.RUsecase.SubmitReview(r.Context(), reviewerID, &req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrUncompletedSession):
			respond.BadRequest(w, err.Error())
		case errors.Is(err, domain.ErrInvalidParticipant):
			respond.Forbidden(w, err.Error())
		case errors.Is(err, domain.ErrDuplicateReview):
			respond.BadRequest(w, err.Error())
		default:
			respond.BadRequest(w, err.Error())
		}
		return
	}

	respond.Created(w, rev)
}

// Reply godoc
// @Summary      Reply to review
// @Description  Allows mentor to publicly reply to a review
// @Tags         reviews
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path      string                   true "Review ID"
// @Param        request body      domain.ReplyReviewRequest true "Reply payload"
// @Success      200     {object}  respond.StandardResponse{data=domain.Review}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Failure      403     {object}  respond.StandardResponse
// @Failure      404     {object}  respond.StandardResponse
// @Router       /reviews/{id}/reply [post]
func (h *ReviewHandler) Reply(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	reviewID := chi.URLParam(r, "id")
	if reviewID == "" {
		respond.BadRequest(w, "review id is required")
		return
	}

	var req domain.ReplyReviewRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	rev, err := h.RUsecase.ReplyReview(r.Context(), reviewID, mentorID, &req)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrMentorReplyForbidden):
			respond.Forbidden(w, err.Error())
		case errors.Is(err, domain.ErrReviewNotFound):
			respond.NotFound(w, "review not found")
		default:
			respond.BadRequest(w, err.Error())
		}
		return
	}

	respond.OK(w, rev)
}

// GetUserReviews godoc
// @Summary      Get user reviews
// @Description  Returns paginated public reviews for a mentor or mentee
// @Tags         reviews
// @Produce      json
// @Param        userID query     string  false "User ID filter"
// @Param        limit  query     integer false "Pagination limit"
// @Param        offset query     integer false "Pagination offset"
// @Success      200    {object}  respond.StandardResponse
// @Failure      500    {object}  respond.StandardResponse
// @Router       /reviews/user/{userID} [get]
func (h *ReviewHandler) GetUserReviews(w http.ResponseWriter, r *http.Request) {
	userID := chi.URLParam(r, "userID")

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

	reviews, err := h.RUsecase.GetUserReviews(r.Context(), userID, limit, offset)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]interface{}{
		"reviews": reviews,
		"total":   len(reviews),
		"limit":   limit,
		"offset":  offset,
	})
}

// GetSessionReview godoc
// @Summary      Get review for a session
// @Description  Returns the review associated with a session
// @Tags         reviews
// @Security     BearerAuth
// @Produce      json
// @Param        sessionID path     string true  "Session ID"
// @Param        reviewer_id query  string false "Reviewer ID filter"
// @Success      200       {object} respond.StandardResponse{data=domain.Review}
// @Failure      404       {object} respond.StandardResponse
// @Failure      500       {object} respond.StandardResponse
// @Router       /reviews/session/{sessionID} [get]
func (h *ReviewHandler) GetSessionReview(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	reviewerID := r.URL.Query().Get("reviewer_id")
	if reviewerID == "" {
		reviewerID, _ = middleware.UserIDFromCtx(r)
	}

	rev, err := h.RUsecase.GetSessionReview(r.Context(), sessionID, reviewerID)
	if err != nil {
		if errors.Is(err, domain.ErrReviewNotFound) {
			respond.NotFound(w, "review not found")
			return
		}
		respond.InternalError(w)
		return
	}

	respond.OK(w, rev)
}

// FlagReview godoc
// @Summary      Flag review for moderation
// @Description  Flags inappropriate review content for platform administrator moderation
// @Tags         reviews
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path      string                   true "Review ID"
// @Param        request body      domain.FlagReviewRequest true "Flag reason"
// @Success      200     {object}  respond.StandardResponse
// @Failure      400     {object}  respond.StandardResponse
// @Router       /reviews/{id}/flag [post]
func (h *ReviewHandler) FlagReview(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respond.BadRequest(w, "review id is required")
		return
	}

	var req domain.FlagReviewRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.RUsecase.FlagReview(r.Context(), id, req.Reason); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	respond.OK(w, map[string]string{"message": "review flagged for moderation"})
}

// SuggestTemplates godoc
// @Summary      Get AI reply suggestions
// @Description  Generates AI suggested response templates for a mentor replying to a review
// @Tags         reviews
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Review ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /reviews/{id}/templates [get]
func (h *ReviewHandler) SuggestTemplates(w http.ResponseWriter, r *http.Request) {
	reviewID := chi.URLParam(r, "id")
	templates, err := h.RUsecase.SuggestReplyTemplates(r.Context(), reviewID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"review_id": reviewID,
		"templates": templates,
	})
}

