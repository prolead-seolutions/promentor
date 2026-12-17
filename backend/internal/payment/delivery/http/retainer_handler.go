package http

import (
	"net/http"

	"promentor/internal/payment/domain"
	"promentor/pkg/db"
	"promentor/pkg/middleware"
	"promentor/pkg/models"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

// RetainerHandler handles HTTP requests for retainers and co-mentor splits.
type RetainerHandler struct {
	usecase domain.RetainerUsecase
}

// NewRetainerHandler creates a new RetainerHandler instance.
func NewRetainerHandler(u domain.RetainerUsecase) *RetainerHandler {
	return &RetainerHandler{usecase: u}
}

// SubscribeRetainer godoc
// @Summary      Subscribe to a monthly mentorship retainer
// @Description  Subscribes a mentee to a dedicated monthly retainer with guaranteed SLA and minutes
// @Tags         retainers
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.SubscribeRetainerRequest true "Retainer subscription request"
// @Success      201     {object}  respond.StandardResponse{data=domain.RetainerDTO}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Router       /retainers [post]
func (h *RetainerHandler) SubscribeRetainer(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.SubscribeRetainerRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	retainer, err := h.usecase.SubscribeRetainer(r.Context(), menteeID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	respond.Created(w, retainer)
}

// ListMyRetainers godoc
// @Summary      List user retainers
// @Description  Retrieves all active and past monthly retainers for the authenticated user
// @Tags         retainers
// @Security     BearerAuth
// @Produce      json
// @Success      200     {object}  respond.StandardResponse{data=[]domain.RetainerDTO}
// @Failure      401     {object}  respond.StandardResponse
// @Router       /retainers [get]
func (h *RetainerHandler) ListMyRetainers(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	items, err := h.usecase.ListMyRetainers(r.Context(), userID, role)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, items)
}

// CancelRetainer godoc
// @Summary      Cancel a monthly mentorship retainer
// @Description  Cancels an active monthly retainer
// @Tags         retainers
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Retainer ID"
// @Success      200  {object}  respond.StandardResponse
// @Failure      400  {object}  respond.StandardResponse
// @Failure      401  {object}  respond.StandardResponse
// @Router       /retainers/{id}/cancel [post]
func (h *RetainerHandler) CancelRetainer(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	retainerID := chi.URLParam(r, "id")

	if err := h.usecase.CancelRetainer(r.Context(), userID, retainerID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	respond.OK(w, map[string]string{"message": "retainer cancelled successfully"})
}

// SetCoMentorSplit godoc
// @Summary      Set co-mentor revenue split
// @Description  Configures revenue share percentage between lead mentor and co-mentor for a collaborative session
// @Tags         sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id       path      string                        true  "Session ID"
// @Param        request  body      domain.SetCoMentorSplitRequest true  "Split request"
// @Success      201      {object}  respond.StandardResponse{data=domain.CoMentorSplitDTO}
// @Failure      400      {object}  respond.StandardResponse
// @Failure      401      {object}  respond.StandardResponse
// @Router       /sessions/{id}/co-mentor [post]
func (h *RetainerHandler) SetCoMentorSplit(w http.ResponseWriter, r *http.Request) {
	leadMentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	if db.DB != nil && sessionID != "" {
		var sess models.Session
		if err := db.DB.WithContext(r.Context()).Select("id, mentor_id").Where("id = ?", sessionID).First(&sess).Error; err != nil {
			respond.NotFound(w, "session not found")
			return
		}
		if role != "admin" && role != "super_admin" && sess.MentorID != leadMentorID {
			respond.Forbidden(w, "only the session mentor can configure co-mentor splits")
			return
		}
	}

	var req domain.SetCoMentorSplitRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	req.SessionID = sessionID

	split, err := h.usecase.SetCoMentorSplit(r.Context(), leadMentorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	respond.Created(w, split)
}

// GetCoMentorSplit godoc
// @Summary      Get co-mentor revenue split
// @Description  Retrieves the co-mentor revenue split configuration for a session
// @Tags         sessions
// @Security     BearerAuth
// @Produce      json
// @Param        id   path      string  true  "Session ID"
// @Success      200  {object}  respond.StandardResponse{data=domain.CoMentorSplitDTO}
// @Failure      404  {object}  respond.StandardResponse
// @Router       /sessions/{id}/co-mentor [get]
func (h *RetainerHandler) GetCoMentorSplit(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	sessionID := chi.URLParam(r, "id")

	if db.DB != nil && sessionID != "" {
		var sess models.Session
		if err := db.DB.WithContext(r.Context()).Select("id, mentor_id, mentee_id").Where("id = ?", sessionID).First(&sess).Error; err != nil {
			respond.NotFound(w, "session not found")
			return
		}
		if role != "admin" && role != "super_admin" && sess.MentorID != callerID && sess.MenteeID != callerID {
			respond.Forbidden(w, "not authorized to view co-mentor split for this session")
			return
		}
	}

	split, err := h.usecase.GetCoMentorSplit(r.Context(), sessionID)
	if err != nil {
		respond.NotFound(w, "co-mentor split not found for session")
		return
	}

	respond.OK(w, split)
}
