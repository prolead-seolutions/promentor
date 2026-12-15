package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"promentor/internal/marketplace/domain"
	"promentor/pkg/middleware"
	_ "promentor/pkg/models"
	"promentor/pkg/respond"
)

type MarketplaceHandler struct {
	uc domain.MarketplaceUsecase
}

func NewMarketplaceHandler(uc domain.MarketplaceUsecase) *MarketplaceHandler {
	return &MarketplaceHandler{uc: uc}
}

// GetSpotlight godoc
// @Summary      Get spotlight featured mentors
// @Description  Returns curated and spotlighted featured mentors for the marketplace
// @Tags         marketplace
// @Produce      json
// @Param        category query    string false "Category filter"
// @Success      200      {object} []domain.FeaturedMentorDTO
// @Failure      500      {object} respond.StandardResponse
// @Router       /marketplace/spotlight [get]
func (h *MarketplaceHandler) GetSpotlight(w http.ResponseWriter, r *http.Request) {
	category := r.URL.Query().Get("category")
	list, err := h.uc.GetSpotlightMentors(r.Context(), category)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, list)
}

// CreatePackage godoc
// @Summary      Create mentorship package
// @Description  Mentors create bundled session packages with discount pricing
// @Tags         marketplace
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreatePackageInput true "Package details"
// @Success      201     {object} models.SessionPackage
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /marketplace/packages [post]
func (h *MarketplaceHandler) CreatePackage(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok || mentorID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input domain.CreatePackageInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	pkg, err := h.uc.CreatePackage(r.Context(), mentorID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, pkg)
}

// GetMentorPackages godoc
// @Summary      Get mentor packages
// @Description  Returns bundled session packages offered by a mentor
// @Tags         marketplace
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} []models.SessionPackage
// @Failure      500      {object} respond.StandardResponse
// @Router       /marketplace/packages/{mentorID} [get]
func (h *MarketplaceHandler) GetMentorPackages(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	pkgs, err := h.uc.GetPackagesByMentor(r.Context(), mentorID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, pkgs)
}

// DeletePackage deactivates a mentorship package owned by the authenticated mentor.
func (h *MarketplaceHandler) DeletePackage(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok || mentorID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	packageID := chi.URLParam(r, "id")
	if err := h.uc.DeactivatePackage(r.Context(), packageID, mentorID); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]interface{}{"success": true})
}

// BuyPackage godoc
// @Summary      Purchase mentorship package
// @Description  Purchases package credits for sessions with a mentor
// @Tags         marketplace
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Package ID"
// @Success      200 {object} models.SessionCredit
// @Failure      400 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Router       /marketplace/packages/{id}/buy [post]
func (h *MarketplaceHandler) BuyPackage(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok || menteeID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	packageID := chi.URLParam(r, "id")
	credit, err := h.uc.BuyPackage(r.Context(), menteeID, packageID)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, credit)
}

// GetUserCredits godoc
// @Summary      Get package credits
// @Description  Returns user's purchased remaining package session credits
// @Tags         marketplace
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} []models.SessionCredit
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /marketplace/credits [get]
func (h *MarketplaceHandler) GetUserCredits(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	credits, err := h.uc.GetUserCredits(r.Context(), userID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, credits)
}

// JoinWaitlist godoc
// @Summary      Join mentor waitlist
// @Description  Adds mentee to waitlist for fully-booked mentor
// @Tags         marketplace
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} models.MentorWaitlist
// @Failure      400      {object} respond.StandardResponse
// @Failure      401      {object} respond.StandardResponse
// @Router       /marketplace/waitlist/{mentorID} [post]
func (h *MarketplaceHandler) JoinWaitlist(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok || menteeID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	mentorID := chi.URLParam(r, "mentorID")
	wl, err := h.uc.JoinWaitlist(r.Context(), menteeID, mentorID)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, wl)
}

// LeaveWaitlist godoc
// @Summary      Leave mentor waitlist
// @Description  Removes mentee from a mentor waitlist
// @Tags         marketplace
// @Security     BearerAuth
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} respond.StandardResponse
// @Failure      401      {object} respond.StandardResponse
// @Failure      500      {object} respond.StandardResponse
// @Router       /marketplace/waitlist/{mentorID} [delete]
func (h *MarketplaceHandler) LeaveWaitlist(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok || menteeID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	mentorID := chi.URLParam(r, "mentorID")
	if err := h.uc.LeaveWaitlist(r.Context(), menteeID, mentorID); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"message": "removed from waitlist"})
}

// GetWaitlist godoc
// @Summary      Get mentor waitlist
// @Description  Returns the queue of mentees waiting for open slots
// @Tags         marketplace
// @Produce      json
// @Param        mentorID path     string true "Mentor ID"
// @Success      200      {object} []models.MentorWaitlist
// @Failure      500      {object} respond.StandardResponse
// @Router       /marketplace/waitlist/{mentorID} [get]
func (h *MarketplaceHandler) GetWaitlist(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "mentorID")
	list, err := h.uc.GetWaitlist(r.Context(), mentorID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, list)
}
