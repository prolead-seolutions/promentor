package http

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"promentor/internal/insights/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"
)

// InsightsHandler handles local-vector AI insight endpoints.
type InsightsHandler struct{ uc domain.InsightsUsecase }

func NewInsightsHandler(uc domain.InsightsUsecase) *InsightsHandler {
	return &InsightsHandler{uc: uc}
}

// ComputeFitScore godoc
// @Summary      Compute mentor-mentee fit score
// @Description  Calculates AI vector cosine compatibility fit score between mentor and mentee
// @Tags         insights
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} domain.FitScore
// @Failure      500      {object} respond.StandardResponse
// @Router       /insights/fit-score/{mentorID} [get]
func (h *InsightsHandler) ComputeFitScore(w http.ResponseWriter, r *http.Request) {
	menteeID, _ := middleware.UserIDFromCtx(r)
	mentorID := chi.URLParam(r, "mentorID")
	fs, err := h.uc.ComputeFitScore(r.Context(), mentorID, menteeID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, fs)
}

// GetProfileGaps godoc
// @Summary      Get mentor profile gap analysis
// @Description  Identifies missing skills or experience keywords in mentor profile compared to market demand
// @Tags         insights
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} []domain.ProfileGap
// @Failure      500 {object} respond.StandardResponse
// @Router       /insights/profile-gaps [get]
func (h *InsightsHandler) GetProfileGaps(w http.ResponseWriter, r *http.Request) {
	mentorID, _ := middleware.UserIDFromCtx(r)
	gaps, err := h.uc.GetProfileGaps(r.Context(), mentorID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, gaps)
}

// GetSimilarSessions godoc
// @Summary      Find similar sessions
// @Description  Searches past sessions with similar topic vector embeddings
// @Tags         insights
// @Security     BearerAuth
// @Produce      json
// @Param        sessionID path     string  true  "Session ID"
// @Param        top_k     query    integer false "Top K results"
// @Success      200       {object} []domain.SimilarSession
// @Failure      500       {object} respond.StandardResponse
// @Router       /insights/similar-sessions/{sessionID} [get]
func (h *InsightsHandler) GetSimilarSessions(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	topK := 5
	if v := r.URL.Query().Get("top_k"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			topK = n
		}
	}
	results, err := h.uc.GetSimilarSessions(r.Context(), sessionID, topK)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, results)
}

// GetPersonalisedFeed godoc
// @Summary      Get personalized content feed
// @Description  Returns content items ordered by vector similarity to user interest profile
// @Tags         insights
// @Security     BearerAuth
// @Produce      json
// @Param        limit query    integer false "Result limit"
// @Success      200   {object} []domain.FeedItem
// @Failure      500   {object} respond.StandardResponse
// @Router       /insights/feed [get]
func (h *InsightsHandler) GetPersonalisedFeed(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	limit := 20
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			limit = n
		}
	}
	feed, err := h.uc.GetPersonalisedFeed(r.Context(), userID, limit)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, feed)
}

// GetGoalEstimate godoc
// @Summary      Estimate goal completion time
// @Description  Predicts required session hours and milestones based on historical velocity
// @Tags         insights
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} domain.GoalEstimate
// @Failure      500      {object} respond.StandardResponse
// @Router       /insights/goal-estimate/{mentorID} [get]
func (h *InsightsHandler) GetGoalEstimate(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	est, err := h.uc.GetGoalCompletionEstimate(r.Context(), mentorID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, est)
}

// GetAutoTags godoc
// @Summary      Get session auto tags
// @Description  Extracts semantic topic tags from session notes and transcripts
// @Tags         insights
// @Security     BearerAuth
// @Produce      json
// @Param        sessionID path     string true "Session ID"
// @Success      200       {object} []domain.AutoTag
// @Failure      500       {object} respond.StandardResponse
// @Router       /insights/session/{sessionID}/tags [get]
func (h *InsightsHandler) GetAutoTags(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	tags, err := h.uc.GetAutoTags(r.Context(), sessionID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, tags)
}

// GetSentimentDensity godoc
// @Summary      Get session sentiment timeline
// @Description  Computes sentiment scores across key moments of a session
// @Tags         insights
// @Security     BearerAuth
// @Produce      json
// @Param        sessionID path     string true "Session ID"
// @Success      200       {object} domain.SentimentDensity
// @Failure      500       {object} respond.StandardResponse
// @Router       /insights/session/{sessionID}/sentiment [get]
func (h *InsightsHandler) GetSentimentDensity(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	sd, err := h.uc.GetSentimentDensity(r.Context(), sessionID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, sd)
}
