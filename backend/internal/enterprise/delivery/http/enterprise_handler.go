package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"promentor/internal/enterprise/domain"
	"promentor/pkg/middleware"
	_ "promentor/pkg/models"
	"promentor/pkg/respond"
)

type EnterpriseHandler struct {
	uc domain.EnterpriseUsecase
}

func NewEnterpriseHandler(uc domain.EnterpriseUsecase) *EnterpriseHandler {
	return &EnterpriseHandler{uc: uc}
}

// CreateOrganisation godoc
// @Summary      Create organization
// @Description  Creates a new enterprise organization / company account
// @Tags         enterprise
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateOrgInput true "Organization details"
// @Success      201     {object} models.Organisation
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /organisations [post]
func (h *EnterpriseHandler) CreateOrganisation(w http.ResponseWriter, r *http.Request) {
	ownerID, ok := middleware.UserIDFromCtx(r)
	if !ok || ownerID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input domain.CreateOrgInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	org, err := h.uc.CreateOrganisation(r.Context(), ownerID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, org)
}

// GetOrganisation godoc
// @Summary      Get organization
// @Description  Returns organization details by ID
// @Tags         enterprise
// @Produce      json
// @Param        id  path     string true "Organization ID"
// @Success      200 {object} models.Organisation
// @Failure      404 {object} respond.StandardResponse
// @Router       /organisations/{id} [get]
func (h *EnterpriseHandler) GetOrganisation(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := middleware.UserIDFromCtx(r)
	if !ok || requesterID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	id := chi.URLParam(r, "id")
	org, err := h.uc.GetOrganisation(r.Context(), id)
	if err != nil {
		respond.Error(w, http.StatusNotFound, "organisation not found")
		return
	}
	if role != "admin" && role != "super_admin" && org.AdminUserID != requesterID {
		respond.Forbidden(w, "not authorized to access this organisation")
		return
	}
	respond.JSON(w, http.StatusOK, org)
}

// AddMember godoc
// @Summary      Add member to organization
// @Description  Adds an employee or mentee into an enterprise organization
// @Tags         enterprise
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                true "Organization ID"
// @Param        request body     domain.AddMemberInput true "Member payload"
// @Success      201     {object} models.OrgMember
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /organisations/{id}/members [post]
func (h *EnterpriseHandler) AddMember(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := middleware.UserIDFromCtx(r)
	if !ok || requesterID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	orgID := chi.URLParam(r, "id")
	var input domain.AddMemberInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	member, err := h.uc.AddMember(r.Context(), requesterID, orgID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, member)
}

// GetMembers godoc
// @Summary      Get organization members
// @Description  Returns the list of members enrolled in the enterprise organization
// @Tags         enterprise
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Organization ID"
// @Success      200 {object} []models.OrgMember
// @Failure      401 {object} respond.StandardResponse
// @Failure      403 {object} respond.StandardResponse
// @Router       /organisations/{id}/members [get]
func (h *EnterpriseHandler) GetMembers(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := middleware.UserIDFromCtx(r)
	if !ok || requesterID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	orgID := chi.URLParam(r, "id")
	members, err := h.uc.GetMembers(r.Context(), requesterID, orgID)
	if err != nil {
		respond.Error(w, http.StatusForbidden, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, members)
}

// GetDashboard godoc
// @Summary      Get organization dashboard
// @Description  Aggregates seat usage, budget utilization, and learning metrics for enterprise admins
// @Tags         enterprise
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Organization ID"
// @Success      200 {object} domain.OrgDashboard
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /organisations/{id}/dashboard [get]
func (h *EnterpriseHandler) GetDashboard(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := middleware.UserIDFromCtx(r)
	if !ok || requesterID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	orgID := chi.URLParam(r, "id")
	dash, err := h.uc.GetOrgDashboard(r.Context(), requesterID, orgID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, dash)
}

// CreateLearningPath godoc
// @Summary      Create enterprise learning path
// @Description  Creates a curated sequence of mentorship steps and skills
// @Tags         enterprise
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateLearningPathInput true "Learning path payload"
// @Success      201     {object} models.LearningPath
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /learning-paths [post]
func (h *EnterpriseHandler) CreateLearningPath(w http.ResponseWriter, r *http.Request) {
	creatorID, ok := middleware.UserIDFromCtx(r)
	if !ok || creatorID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input domain.CreateLearningPathInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	path, err := h.uc.CreateLearningPath(r.Context(), creatorID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, path)
}

// GetLearningPath godoc
// @Summary      Get learning path
// @Description  Returns steps and milestones for a learning path
// @Tags         enterprise
// @Produce      json
// @Param        id  path     string true "Learning Path ID"
// @Success      200 {object} map[string]interface{}
// @Failure      404 {object} respond.StandardResponse
// @Router       /learning-paths/{id} [get]
func (h *EnterpriseHandler) GetLearningPath(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	path, steps, err := h.uc.GetLearningPath(r.Context(), id)
	if err != nil {
		respond.Error(w, http.StatusNotFound, "learning path not found")
		return
	}
	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"path":  path,
		"steps": steps,
	})
}

// EnrolLearningPath godoc
// @Summary      Enrol in learning path
// @Description  Enrols the authenticated mentee into a learning path
// @Tags         enterprise
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Learning Path ID"
// @Success      200 {object} models.LearningPathEnrolment
// @Failure      400 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Router       /learning-paths/{id}/enrol [post]
func (h *EnterpriseHandler) EnrolLearningPath(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	pathID := chi.URLParam(r, "id")
	enrol, err := h.uc.EnrolInLearningPath(r.Context(), userID, pathID)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, enrol)
}

// GetLearningPathProgress godoc
// @Summary      Get learning path progress
// @Description  Returns current progress and step completion in a learning path
// @Tags         enterprise
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Learning Path ID"
// @Success      200 {object} models.LearningPathEnrolment
// @Failure      401 {object} respond.StandardResponse
// @Failure      404 {object} respond.StandardResponse
// @Router       /learning-paths/{id}/progress [get]
func (h *EnterpriseHandler) GetLearningPathProgress(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	pathID := chi.URLParam(r, "id")
	enrol, err := h.uc.GetProgress(r.Context(), userID, pathID)
	if err != nil {
		respond.Error(w, http.StatusNotFound, "enrolment not found")
		return
	}
	respond.JSON(w, http.StatusOK, enrol)
}

// AllocateStipend godoc
// @Summary      Allocate corporate learning stipend
// @Description  Allows enterprise admins to assign monthly learning budgets to team members
// @Tags         enterprise
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string                      true "Organization ID"
// @Param        body body     domain.AllocateStipendInput true "Stipend payload"
// @Success      201  {object} models.CorporateStipend
// @Router       /organisations/{id}/stipends/allocate [post]
func (h *EnterpriseHandler) AllocateStipend(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := middleware.UserIDFromCtx(r)
	if !ok || requesterID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	orgID := chi.URLParam(r, "id")
	var input domain.AllocateStipendInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	stipend, err := h.uc.AllocateStipend(r.Context(), requesterID, orgID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, stipend)
}

// GetOrgStipends godoc
// @Summary      Get organization stipends
// @Description  Returns all allocated employee learning allowances for the organization
// @Tags         enterprise
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Organization ID"
// @Success      200 {object} []models.CorporateStipend
// @Router       /organisations/{id}/stipends [get]
func (h *EnterpriseHandler) GetOrgStipends(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := middleware.UserIDFromCtx(r)
	if !ok || requesterID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	orgID := chi.URLParam(r, "id")
	list, err := h.uc.GetOrgStipends(r.Context(), requesterID, orgID)
	if err != nil {
		respond.Error(w, http.StatusForbidden, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, list)
}

// GetOrgSkillMatrix godoc
// @Summary      Get organization skill matrix & heatmap
// @Description  Aggregates team skill distributions and growth benchmarks for enterprise managers
// @Tags         enterprise
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Organization ID"
// @Success      200 {object} domain.OrgSkillMatrixDTO
// @Router       /organisations/{id}/skill-matrix [get]
func (h *EnterpriseHandler) GetOrgSkillMatrix(w http.ResponseWriter, r *http.Request) {
	requesterID, ok := middleware.UserIDFromCtx(r)
	if !ok || requesterID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	orgID := chi.URLParam(r, "id")
	matrix, err := h.uc.GetOrgSkillMatrix(r.Context(), requesterID, orgID)
	if err != nil {
		respond.Error(w, http.StatusForbidden, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, matrix)
}
