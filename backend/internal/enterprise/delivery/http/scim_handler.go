package http

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"promentor/internal/enterprise/domain"
	"promentor/pkg/respond"
)

type SCIMHandler struct {
	uc domain.EnterpriseUsecase
}

func NewSCIMHandler(uc domain.EnterpriseUsecase) *SCIMHandler {
	return &SCIMHandler{uc: uc}
}

// ListUsers godoc
// @Summary      SCIM 2.0 List Users
// @Description  Standard SCIM 2.0 directory query for automated enterprise user sync (Okta, Azure AD)
// @Tags         scim
// @Security     BearerAuth
// @Produce      json
// @Param        count      query    integer false "Items per page"
// @Param        startIndex query    integer false "1-based start index"
// @Success      200        {object} domain.SCIMListResponse
// @Router       /scim/v2/Users [get]
func (h *SCIMHandler) ListUsers(w http.ResponseWriter, r *http.Request) {
	limit := 50
	offset := 0
	if c := r.URL.Query().Get("count"); c != "" {
		if v, err := strconv.Atoi(c); err == nil && v > 0 {
			limit = v
		}
	}
	if s := r.URL.Query().Get("startIndex"); s != "" {
		if v, err := strconv.Atoi(s); err == nil && v > 0 {
			offset = v - 1
		}
	}

	res, err := h.uc.ListSCIMUsers(r.Context(), limit, offset)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(res)
}

// CreateUser godoc
// @Summary      SCIM 2.0 Create User
// @Description  Standard SCIM 2.0 user provisioning endpoint
// @Tags         scim
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body body     domain.CreateSCIMUserRequest true "SCIM User Payload"
// @Success      201  {object} domain.SCIMUserResource
// @Router       /scim/v2/Users [post]
func (h *SCIMHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateSCIMUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid SCIM JSON payload")
		return
	}
	user, err := h.uc.CreateSCIMUser(r.Context(), &req)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(user)
}

// GetUser godoc
// @Summary      SCIM 2.0 Get User
// @Description  Standard SCIM 2.0 user lookup by ID
// @Tags         scim
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "User ID"
// @Success      200 {object} domain.SCIMUserResource
// @Router       /scim/v2/Users/{id} [get]
func (h *SCIMHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	user, err := h.uc.GetSCIMUser(r.Context(), id)
	if err != nil {
		respond.Error(w, http.StatusNotFound, "user not found")
		return
	}
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(user)
}

// PatchUser godoc
// @Summary      SCIM 2.0 Patch User
// @Description  Standard SCIM 2.0 user attribute update (e.g. active status, email, name)
// @Tags         scim
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string                 true "User ID"
// @Param        body body     domain.SCIMPatchRequest true "SCIM Patch Request"
// @Success      200  {object} domain.SCIMUserResource
// @Router       /scim/v2/Users/{id} [patch]
func (h *SCIMHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req domain.SCIMPatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid SCIM Patch JSON payload")
		return
	}
	user, err := h.uc.PatchSCIMUser(r.Context(), id, &req)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(user)
}

// DeleteUser godoc
// @Summary      SCIM 2.0 De-provision User
// @Description  Standard SCIM 2.0 user de-activation
// @Tags         scim
// @Security     BearerAuth
// @Produce      json
// @Param        id  path string true "User ID"
// @Success      204
// @Router       /scim/v2/Users/{id} [delete]
func (h *SCIMHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if err := h.uc.DeleteSCIMUser(r.Context(), id); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GetServiceProviderConfig godoc
// @Summary      SCIM 2.0 Service Provider Configuration
// @Description  Discovery endpoint specifying supported SCIM 2.0 features
// @Tags         scim
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} domain.SCIMServiceProviderConfig
// @Router       /scim/v2/ServiceProviderConfig [get]
func (h *SCIMHandler) GetServiceProviderConfig(w http.ResponseWriter, r *http.Request) {
	cfg := h.uc.GetSCIMServiceProviderConfig()
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(cfg)
}

// GetSchemas godoc
// @Summary      SCIM 2.0 Schemas
// @Description  Discovery endpoint describing supported SCIM 2.0 resource schemas
// @Tags         scim
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} interface{}
// @Router       /scim/v2/Schemas [get]
func (h *SCIMHandler) GetSchemas(w http.ResponseWriter, r *http.Request) {
	schemas := h.uc.GetSCIMSchemas()
	w.Header().Set("Content-Type", "application/scim+json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(schemas)
}
