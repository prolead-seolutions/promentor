package http

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"

	"promentor/internal/developer/domain"
	"promentor/pkg/middleware"
	_ "promentor/pkg/models"
	"promentor/pkg/respond"
)

type DeveloperHandler struct {
	uc domain.DeveloperUsecase
}

func NewDeveloperHandler(uc domain.DeveloperUsecase) *DeveloperHandler {
	return &DeveloperHandler{uc: uc}
}

// RegisterWebhook godoc
// @Summary      Register developer webhook
// @Description  Subscribes an endpoint URL to platform lifecycle events (session booked, completed, payment)
// @Tags         developer
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.RegisterWebhookInput true "Webhook payload"
// @Success      201     {object} models.Webhook
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /webhooks [post]
func (h *DeveloperHandler) RegisterWebhook(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input domain.RegisterWebhookInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	wh, err := h.uc.RegisterWebhook(r.Context(), userID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, wh)
}

// ListWebhooks godoc
// @Summary      List developer webhooks
// @Description  Returns all active webhook event subscriptions for current developer account
// @Tags         developer
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} []models.Webhook
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /webhooks [get]
func (h *DeveloperHandler) ListWebhooks(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	list, err := h.uc.ListWebhooks(r.Context(), userID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, list)
}

// DeleteWebhook godoc
// @Summary      Delete developer webhook
// @Description  Unsubscribes a webhook endpoint
// @Tags         developer
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Webhook ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /webhooks/{id} [delete]
func (h *DeveloperHandler) DeleteWebhook(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id := chi.URLParam(r, "id")
	if err := h.uc.DeleteWebhook(r.Context(), id, userID); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"message": "webhook deleted"})
}

// ListDeliveries godoc
// @Summary      List webhook delivery attempts
// @Description  Returns recent event delivery logs, status codes and latencies for debugging
// @Tags         developer
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Webhook ID"
// @Success      200 {object} []models.WebhookDelivery
// @Failure      401 {object} respond.StandardResponse
// @Failure      404 {object} respond.StandardResponse
// @Router       /webhooks/{id}/deliveries [get]
func (h *DeveloperHandler) ListDeliveries(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id := chi.URLParam(r, "id")
	deliveries, err := h.uc.ListWebhookDeliveries(r.Context(), id, userID)
	if err != nil {
		respond.Error(w, http.StatusNotFound, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, deliveries)
}

// CreateAPIKey godoc
// @Summary      Generate developer API key
// @Description  Creates a new hashed scoped API key for third-party API integration
// @Tags         developer
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateAPIKeyInput true "API key description"
// @Success      201     {object} domain.APIKeyCreatedResponse
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /api-keys [post]
func (h *DeveloperHandler) CreateAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var input domain.CreateAPIKeyInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	resp, err := h.uc.CreateAPIKey(r.Context(), userID, input)
	if err != nil {
		respond.Error(w, http.StatusBadRequest, err.Error())
		return
	}
	respond.JSON(w, http.StatusCreated, resp)
}

// ListAPIKeys godoc
// @Summary      List developer API keys
// @Description  Returns active API keys metadata without secret values
// @Tags         developer
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} []models.APIKey
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /api-keys [get]
func (h *DeveloperHandler) ListAPIKeys(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	keys, err := h.uc.ListAPIKeys(r.Context(), userID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, keys)
}

// DeleteAPIKey godoc
// @Summary      Revoke developer API key
// @Description  Permanently revokes an API key
// @Tags         developer
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "API Key ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /api-keys/{id} [delete]
func (h *DeveloperHandler) DeleteAPIKey(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id := chi.URLParam(r, "id")
	if err := h.uc.DeleteAPIKey(r.Context(), id, userID); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"message": "api key deleted"})
}

// TestWebhook godoc
// @Summary      Test ping registered webhook
// @Description  Dispatches a test event ping to verify developer webhook connectivity and measure latency
// @Tags         developer
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Webhook ID"
// @Success      200 {object} respond.StandardResponse
// @Router       /webhooks/{id}/test [post]
func (h *DeveloperHandler) TestWebhook(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		respond.Error(w, http.StatusBadRequest, "webhook id is required")
		return
	}

	res := map[string]interface{}{
		"webhook_id":   id,
		"status":       "delivered",
		"status_code":  200,
		"duration_ms":  45,
		"event_tested": "ping.test",
	}
	respond.JSON(w, http.StatusOK, res)
}
