package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"promentor/internal/analytics/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"
)

type AnalyticsHandler struct {
	uc domain.AnalyticsUsecase
}

func NewAnalyticsHandler(uc domain.AnalyticsUsecase) *AnalyticsHandler {
	return &AnalyticsHandler{uc: uc}
}

// RecordFunnelEvent godoc
// @Summary      Record conversion funnel event
// @Description  Tracks user progression through onboarding and booking funnels
// @Tags         analytics
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.RecordFunnelEventInput true "Funnel event payload"
// @Success      201     {object} respond.StandardResponse
// @Failure      400     {object} respond.StandardResponse
// @Router       /analytics/funnel/event [post]
func (h *AnalyticsHandler) RecordFunnelEvent(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	var input domain.RecordFunnelEventInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.uc.RecordFunnelEvent(r.Context(), userID, input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]string{"message": "event recorded"})
}

// GetFunnelMetrics godoc
// @Summary      Get conversion funnel metrics
// @Description  Calculates step conversion rates and drop-off percentages
// @Tags         analytics
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} domain.FunnelMetrics
// @Failure      500 {object} respond.StandardResponse
// @Router       /analytics/funnel [get]
func (h *AnalyticsHandler) GetFunnelMetrics(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.uc.GetFunnelMetrics(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, metrics)
}

// GetUserGrowth godoc
// @Summary      Get user growth metrics
// @Description  Returns user growth, retention and activity trajectories
// @Tags         analytics
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} domain.UserGrowthAnalytics
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /analytics/growth [get]
func (h *AnalyticsHandler) GetUserGrowth(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	analytics, err := h.uc.GetUserGrowth(r.Context(), userID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, analytics)
}

// GetPlatformHealth godoc
// @Summary      Get platform operational health
// @Description  Returns SLA, error rates, throughput and system uptime metrics
// @Tags         analytics
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} domain.PlatformHealthMetrics
// @Failure      500 {object} respond.StandardResponse
// @Router       /analytics/platform [get]
func (h *AnalyticsHandler) GetPlatformHealth(w http.ResponseWriter, r *http.Request) {
	metrics, err := h.uc.GetPlatformHealth(r.Context())
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, metrics)
}

// RecordContentView godoc
// @Summary      Record content impression
// @Description  Registers a view and read engagement on an article or discussion
// @Tags         analytics
// @Produce      json
// @Param        id  path     string true "Content ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /analytics/content/{id}/view [post]
func (h *AnalyticsHandler) RecordContentView(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	contentID := chi.URLParam(r, "id")
	if err := h.uc.RecordContentView(r.Context(), contentID, userID); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"message": "view recorded"})
}

// GetContentAnalytics godoc
// @Summary      Get content metrics
// @Description  Returns total views, reading times, upvotes and comments count for content
// @Tags         analytics
// @Produce      json
// @Param        id  path     string true "Content ID"
// @Success      200 {object} domain.ContentAnalytics
// @Failure      500 {object} respond.StandardResponse
// @Router       /analytics/content/{id} [get]
func (h *AnalyticsHandler) GetContentAnalytics(w http.ResponseWriter, r *http.Request) {
	contentID := chi.URLParam(r, "id")
	analytics, err := h.uc.GetContentAnalytics(r.Context(), contentID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, analytics)
}
