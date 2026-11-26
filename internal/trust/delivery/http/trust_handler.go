package http

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"promentor/internal/trust/domain"
	"promentor/pkg/middleware"
	_ "promentor/pkg/models"
	"promentor/pkg/respond"
)

type TrustHandler struct {
	uc domain.TrustUsecase
}

func NewTrustHandler(uc domain.TrustUsecase) *TrustHandler {
	return &TrustHandler{uc: uc}
}

// SubmitIDVerification godoc
// @Summary      Submit ID verification
// @Description  Submits identity document or credentials for mentor ID verification
// @Tags         trust
// @Security     BearerAuth
// @Accept       json,multipart/form-data
// @Produce      json
// @Param        request body     domain.SubmitIDVerificationInput true "ID verification payload"
// @Success      201     {object} models.IdentityVerification
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /identity/verify [post]
func (h *TrustHandler) SubmitIDVerification(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input domain.SubmitIDVerificationInput
	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			respond.Error(w, http.StatusBadRequest, "failed to parse multipart form")
			return
		}
		file, handler, err := r.FormFile("document")
		if err == nil {
			defer file.Close()
			uploadDir := os.Getenv("UPLOAD_DIR")
			if uploadDir == "" {
				uploadDir = "./uploads"
			}
			_ = os.MkdirAll(uploadDir, 0755)

			ext := strings.ToLower(filepath.Ext(handler.Filename))
			if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".pdf" && ext != ".webp" {
				respond.Error(w, http.StatusBadRequest, "invalid file type: only jpg, png, webp, pdf allowed")
				return
			}
			filename := fmt.Sprintf("id_verify_%s_%d%s", userID, time.Now().UnixNano(), ext)
			dstPath := filepath.Join(uploadDir, filename)
			dst, err := os.Create(dstPath)
			if err != nil {
				respond.Error(w, http.StatusInternalServerError, "failed to save document")
				return
			}
			defer dst.Close()
			if _, err := io.Copy(dst, file); err != nil {
				respond.Error(w, http.StatusInternalServerError, "failed to write document")
				return
			}
			input.DocumentURL = "/uploads/" + filename
		}
		if dt := r.FormValue("doc_type"); dt != "" {
			input.DocType = dt
		} else {
			input.DocType = "government_id"
		}
		if input.DocumentURL == "" {
			input.DocumentURL = r.FormValue("document_url")
		}
	} else {
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			respond.Error(w, http.StatusBadRequest, "invalid request body")
			return
		}
	}

	if input.DocumentURL == "" {
		respond.Error(w, http.StatusBadRequest, "document is required")
		return
	}
	if input.DocType == "" {
		input.DocType = "government_id"
	}

	iv, err := h.uc.SubmitIDVerification(r.Context(), userID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, map[string]interface{}{
		"success":        true,
		"verificationId": iv.ID,
		"id":             iv.ID,
		"status":         iv.Status,
		"document_url":   iv.DocumentURL,
		"doc_type":       iv.DocType,
	})
}

// GetIDVerificationStatus godoc
// @Summary      Get ID verification status
// @Description  Returns the current identity verification badge/status
// @Tags         trust
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} models.IdentityVerification
// @Failure      401 {object} respond.StandardResponse
// @Failure      404 {object} respond.StandardResponse
// @Router       /identity/status [get]
func (h *TrustHandler) GetIDVerificationStatus(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	iv, err := h.uc.GetIDVerificationStatus(r.Context(), userID)
	if err != nil {
		respond.JSON(w, http.StatusOK, map[string]interface{}{
			"user_id": userID,
			"userId":  userID,
			"status":  "not_submitted",
		})
		return
	}
	respond.JSON(w, http.StatusOK, map[string]interface{}{
		"id":              iv.ID,
		"user_id":         iv.UserID,
		"userId":          iv.UserID,
		"status":          iv.Status,
		"document_url":    iv.DocumentURL,
		"doc_type":        iv.DocType,
		"review_note":     iv.ReviewNote,
		"rejectionReason": iv.ReviewNote,
		"submitted_at":    iv.CreatedAt,
		"submittedAt":     iv.CreatedAt,
		"verified_at":     iv.ReviewedAt,
		"verifiedAt":      iv.ReviewedAt,
	})
}

// OpenDispute godoc
// @Summary      Open a session dispute
// @Description  Files a dispute/refund request for an unsatisfactory session
// @Tags         trust
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.OpenDisputeInput true "Dispute payload"
// @Success      201     {object} models.Dispute
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /disputes [post]
func (h *TrustHandler) OpenDispute(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input domain.OpenDisputeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	d, err := h.uc.OpenDispute(r.Context(), userID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, d)
}

// GetDispute godoc
// @Summary      Get dispute details
// @Description  Returns dispute details and resolution progress
// @Tags         trust
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Dispute ID"
// @Success      200 {object} models.Dispute
// @Failure      404 {object} respond.StandardResponse
// @Router       /disputes/{id} [get]
func isTrustAdminRole(role string) bool {
	switch role {
	case "admin", "super_admin", "support_agent", "compliance_officer":
		return true
	default:
		return false
	}
}

func (h *TrustHandler) GetDispute(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	id := chi.URLParam(r, "id")
	d, err := h.uc.GetDispute(r.Context(), id)
	if err != nil {
		respond.Error(w, http.StatusNotFound, "dispute not found")
		return
	}
	if d.OpenedBy != userID && !isTrustAdminRole(role) {
		respond.Forbidden(w, "you do not have permission to view this dispute")
		return
	}
	respond.JSON(w, http.StatusOK, d)
}

func (h *TrustHandler) ListMyDisputes(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	list, err := h.uc.ListUserDisputes(r.Context(), userID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load disputes")
		return
	}
	respond.JSON(w, http.StatusOK, list)
}

func (h *TrustHandler) ListAdminDisputes(w http.ResponseWriter, r *http.Request) {
	role, _ := middleware.RoleFromCtx(r)
	if !isTrustAdminRole(role) {
		respond.Forbidden(w, "admin privileges required")
		return
	}
	status := r.URL.Query().Get("status")
	list, err := h.uc.ListDisputes(r.Context(), status)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load disputes")
		return
	}
	respond.OK(w, list)
}

func (h *TrustHandler) ListIDVerifications(w http.ResponseWriter, r *http.Request) {
	role, _ := middleware.RoleFromCtx(r)
	if !isTrustAdminRole(role) {
		respond.Forbidden(w, "admin privileges required")
		return
	}
	status := r.URL.Query().Get("status")
	list, err := h.uc.ListIDVerifications(r.Context(), status)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, "failed to load identity verifications")
		return
	}
	respond.OK(w, list)
}

func (h *TrustHandler) ReviewIDVerification(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromCtx(r)
	if !ok || adminID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	if !isTrustAdminRole(role) {
		respond.Forbidden(w, "admin privileges required")
		return
	}
	id := chi.URLParam(r, "id")
	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.uc.ReviewIDVerification(r.Context(), adminID, id, req.Status, req.Note); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "identity verification reviewed", "status": req.Status})
}

// ResolveDispute godoc
// @Summary      Resolve dispute (admin)
// @Description  Admin decision (refund, partial, reject) on a session dispute
// @Tags         trust
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path     string                     true "Dispute ID"
// @Param        request body     domain.ResolveDisputeInput true "Resolution payload"
// @Success      200     {object} respond.StandardResponse
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /disputes/{id} [patch]
func (h *TrustHandler) ResolveDispute(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromCtx(r)
	if !ok || adminID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	if !isTrustAdminRole(role) {
		respond.Forbidden(w, "only authorized administrators can resolve disputes")
		return
	}

	id := chi.URLParam(r, "id")
	var input domain.ResolveDisputeInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.uc.ResolveDispute(r.Context(), adminID, id, input); err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"message": "dispute resolved"})
}

// SetRecordingConsent godoc
// @Summary      Set session recording consent
// @Description  Records 2-party recording consent for a video session
// @Tags         trust
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string true "Session ID"
// @Param        body body     object true "Consent flag"
// @Success      200  {object} respond.StandardResponse
// @Failure      400  {object} respond.StandardResponse
// @Failure      401  {object} respond.StandardResponse
// @Router       /sessions/{id}/recording-consent [post]
func (h *TrustHandler) SetRecordingConsent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	sessionID := chi.URLParam(r, "id")
	var body struct {
		Consented bool `json:"consented"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.uc.SetRecordingConsent(r.Context(), sessionID, userID, body.Consented); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]interface{}{"session_id": sessionID, "consented": body.Consented})
}

// GetRecordingConsent godoc
// @Summary      Get session recording consent status
// @Description  Checks if both participants have consented to call recording
// @Tags         trust
// @Produce      json
// @Param        id  path     string true "Session ID"
// @Success      200 {object} domain.RecordingConsentStatus
// @Failure      500 {object} respond.StandardResponse
// @Router       /sessions/{id}/recording-consent [get]
func (h *TrustHandler) GetRecordingConsent(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "id")
	status, err := h.uc.GetRecordingConsentStatus(r.Context(), sessionID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, status)
}

// CreateReport godoc
// @Summary      Report user or incident
// @Description  Files an abuse, harassment or safety incident report
// @Tags         trust
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateReportInput true "Report payload"
// @Success      201     {object} models.Report
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /reports [post]
func (h *TrustHandler) CreateReport(w http.ResponseWriter, r *http.Request) {
	reporterID, ok := middleware.UserIDFromCtx(r)
	if !ok || reporterID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input domain.CreateReportInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	report, err := h.uc.CreateReport(r.Context(), reporterID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, report)
}

// GetAdminReports godoc
// @Summary      List incident reports (admin)
// @Description  Returns user incident reports filtered by status
// @Tags         trust
// @Security     BearerAuth
// @Produce      json
// @Param        status query    string false "Status filter"
// @Success      200    {object} []models.Report
// @Failure      500    {object} respond.StandardResponse
// @Router       /admin/reports [get]
func (h *TrustHandler) GetAdminReports(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	reports, err := h.uc.GetAdminReports(r.Context(), status)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, reports)
}
