package http

import (
	"net/http"
	"strconv"

	"promentor/internal/content/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

type AssessmentHandler struct {
	AUsecase domain.AssessmentUsecase
}

func NewAssessmentHandler(au domain.AssessmentUsecase) *AssessmentHandler {
	return &AssessmentHandler{AUsecase: au}
}

// CreateAssessment godoc
// @Summary      Create benchmark assessment
// @Description  Creates a new skill test or coding quiz with multiple choice questions
// @Tags         assessments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateAssessmentRequest true "Assessment details"
// @Success      201     {object} respond.StandardResponse
// @Router       /assessments [post]
func (h *AssessmentHandler) CreateAssessment(w http.ResponseWriter, r *http.Request) {
	creatorID, _ := middleware.UserIDFromCtx(r)
	var req domain.CreateAssessmentRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	asm, err := h.AUsecase.CreateAssessment(r.Context(), creatorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, asm)
}

// ListAssessments godoc
// @Summary      List benchmark assessments
// @Description  Returns available skill quizzes with category and difficulty filters
// @Tags         assessments
// @Security     BearerAuth
// @Produce      json
// @Param        category   query    string false "Category filter"
// @Param        difficulty query    string false "Difficulty filter (beginner, intermediate, advanced)"
// @Param        limit      query    int    false "Limit"
// @Param        offset     query    int    false "Offset"
// @Success      200        {object} respond.StandardResponse
// @Router       /assessments [get]
func (h *AssessmentHandler) ListAssessments(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	difficulty := r.URL.Query().Get("difficulty")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	list, total, err := h.AUsecase.ListAssessments(r.Context(), category, difficulty, limit, offset)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"assessments": list,
		"total":       total,
	})
}

// GetAssessment godoc
// @Summary      Get assessment details
// @Description  Retrieves assessment metadata and questions for testing
// @Tags         assessments
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Assessment ID"
// @Success      200 {object} respond.StandardResponse
// @Router       /assessments/{id} [get]
func (h *AssessmentHandler) GetAssessment(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	asm, err := h.AUsecase.GetAssessment(r.Context(), id)
	if err != nil {
		respond.NotFound(w, "assessment not found")
		return
	}
	respond.OK(w, asm)
}

// SubmitAttempt godoc
// @Summary      Submit assessment answers
// @Description  Submits answers for automatic grading and certificate scoring
// @Tags         assessments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                         true "Assessment ID"
// @Param        request body     domain.SubmitAssessmentRequest true "User answers"
// @Success      200     {object} respond.StandardResponse
// @Router       /assessments/{id}/submit [post]
func (h *AssessmentHandler) SubmitAttempt(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	id := chi.URLParam(r, "id")

	var req domain.SubmitAssessmentRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	result, err := h.AUsecase.SubmitAttempt(r.Context(), userID, id, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, result)
}

// ListMyAttempts godoc
// @Summary      List my assessment attempts
// @Description  Returns user's completed test scores and pass/fail history
// @Tags         assessments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Router       /assessments/my-attempts [get]
func (h *AssessmentHandler) ListMyAttempts(w http.ResponseWriter, r *http.Request) {
	userID, _ := middleware.UserIDFromCtx(r)
	attempts, err := h.AUsecase.ListMyAttempts(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, attempts)
}
