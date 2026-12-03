package http

import (
	"net/http"

	"promentor/internal/session/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

type AsyncTeardownHandler struct {
	TUsecase domain.AsyncTeardownUsecase
}

func NewAsyncTeardownHandler(tu domain.AsyncTeardownUsecase) *AsyncTeardownHandler {
	return &AsyncTeardownHandler{TUsecase: tu}
}

// RequestTeardown godoc
// @Summary      Request asynchronous code or design review
// @Description  Creates a request for a mentor to record an async video/code teardown review
// @Tags         async-reviews
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.RequestAsyncTeardownRequest true "Teardown request"
// @Success      201     {object} respond.StandardResponse
// @Router       /async-reviews [post]
func (h *AsyncTeardownHandler) RequestTeardown(w http.ResponseWriter, r *http.Request) {
	menteeID, _ := middleware.UserIDFromCtx(r)
	var req domain.RequestAsyncTeardownRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	dto, err := h.TUsecase.RequestTeardown(r.Context(), menteeID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, dto)
}

// ListTeardowns godoc
// @Summary      List asynchronous teardowns
// @Description  Returns user's requested or assigned async teardown reviews
// @Tags         async-reviews
// @Security     BearerAuth
// @Produce      json
// @Param        status query    string false "Status filter (requested, in_progress, completed, rejected)"
// @Success      200    {object} respond.StandardResponse
// @Router       /async-reviews [get]
func (h *AsyncTeardownHandler) ListTeardowns(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	role, _ := middleware.RoleFromCtx(r)
	status := r.URL.Query().Get("status")

	list, err := h.TUsecase.ListTeardowns(r.Context(), userID, role, status)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, list)
}

// GetTeardown godoc
// @Summary      Get teardown details
// @Description  Returns metadata, repo link, and delivered video review URL
// @Tags         async-reviews
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Teardown ID"
// @Success      200 {object} respond.StandardResponse
// @Router       /async-reviews/{id} [get]
func (h *AsyncTeardownHandler) GetTeardown(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	id := chi.URLParam(r, "id")

	dto, err := h.TUsecase.GetTeardown(r.Context(), userID, id)
	if err != nil {
		respond.NotFound(w, "teardown not found")
		return
	}
	respond.OK(w, dto)
}

// DeliverTeardown godoc
// @Summary      Deliver async video review
// @Description  Mentor submits video recording URL and review notes
// @Tags         async-reviews
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                             true "Teardown ID"
// @Param        request body     domain.DeliverAsyncTeardownRequest true "Deliver details"
// @Success      200     {object} respond.StandardResponse
// @Router       /async-reviews/{id}/deliver [post]
func (h *AsyncTeardownHandler) DeliverTeardown(w http.ResponseWriter, r *http.Request) {
	mentorID, _ := middleware.UserIDFromCtx(r)
	id := chi.URLParam(r, "id")

	var req domain.DeliverAsyncTeardownRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.TUsecase.DeliverTeardown(r.Context(), mentorID, id, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "teardown review delivered"})
}

// RateTeardown godoc
// @Summary      Rate delivered async review
// @Description  Mentee leaves 1-5 star rating for the completed teardown review
// @Tags         async-reviews
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                          true "Teardown ID"
// @Param        request body     domain.RateAsyncTeardownRequest true "Rating details"
// @Success      200     {object} respond.StandardResponse
// @Router       /async-reviews/{id}/rate [post]
func (h *AsyncTeardownHandler) RateTeardown(w http.ResponseWriter, r *http.Request) {
	menteeID, _ := middleware.UserIDFromCtx(r)
	id := chi.URLParam(r, "id")

	var req domain.RateAsyncTeardownRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	if err := h.TUsecase.RateTeardown(r.Context(), menteeID, id, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "teardown rated successfully"})
}
