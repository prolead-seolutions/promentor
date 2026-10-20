package http

import (
	"net/http"
	"strconv"

	"promentor/internal/notification/domain"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

type NotificationHandler struct {
	NUsecase domain.NotificationUsecase
}

func NewNotificationHandler(nu domain.NotificationUsecase) *NotificationHandler {
	return &NotificationHandler{NUsecase: nu}
}

// GetNotifications godoc
// @Summary      Get user notifications
// @Description  Returns paginated in-app notifications and unread count for current user
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Param        limit  query     integer false "Pagination limit"
// @Param        offset query     integer false "Pagination offset"
// @Success      200    {object}  respond.StandardResponse
// @Failure      401    {object}  respond.StandardResponse
// @Failure      500    {object}  respond.StandardResponse
// @Router       /notifications [get]
func (h *NotificationHandler) GetNotifications(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	limit := 20
	offset := 0
	if l := r.URL.Query().Get("limit"); l != "" {
		if v, err := strconv.Atoi(l); err == nil && v > 0 && v <= 100 {
			limit = v
		}
	}
	if o := r.URL.Query().Get("offset"); o != "" {
		if v, err := strconv.Atoi(o); err == nil && v >= 0 {
			offset = v
		}
	}

	notifs, total, err := h.NUsecase.GetUserNotifications(r.Context(), userID, limit, offset)
	if err != nil {
		respond.InternalError(w)
		return
	}

	unreadCount, _ := h.NUsecase.GetUnreadCount(r.Context(), userID)

	respond.OK(w, map[string]interface{}{
		"notifications": notifs,
		"total":         total,
		"unread_count":  unreadCount,
		"limit":         limit,
		"offset":        offset,
	})
}

// GetUnreadCount godoc
// @Summary      Get unread notifications count
// @Description  Returns count of unread notifications for badge display
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /notifications/unread-count [get]
func (h *NotificationHandler) GetUnreadCount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	unreadCount, err := h.NUsecase.GetUnreadCount(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]int64{
		"unread_count": unreadCount,
	})
}

// MarkAsRead godoc
// @Summary      Mark notification as read
// @Description  Marks a specific notification as read
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Notification ID"
// @Success      200 {object} respond.StandardResponse
// @Failure      400 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /notifications/{id}/read [put]
func (h *NotificationHandler) MarkAsRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	id := chi.URLParam(r, "id")
	if id == "" {
		respond.BadRequest(w, "notification id is required")
		return
	}

	if err := h.NUsecase.MarkAsRead(r.Context(), id, userID); err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]string{"message": "notification marked as read"})
}

// MarkAllAsRead godoc
// @Summary      Mark all notifications as read
// @Description  Marks all user notifications as read
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /notifications/read-all [put]
func (h *NotificationHandler) MarkAllAsRead(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	if err := h.NUsecase.MarkAllAsRead(r.Context(), userID); err != nil {
		respond.InternalError(w)
		return
	}

	respond.OK(w, map[string]string{"message": "all notifications marked as read"})
}

// SubscribePush godoc
// @Summary      Subscribe to Web Push notifications
// @Description  Registers a Web Push subscription endpoint and keys for the user
// @Tags         notifications
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.SubscribePushRequest true "Push subscription payload"
// @Success      201     {object} respond.StandardResponse
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /notifications/push/subscribe [post]
func (h *NotificationHandler) SubscribePush(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.SubscribePushRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.NUsecase.SubscribePush(r.Context(), userID, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, map[string]string{"message": "push subscription registered"})
}

// UnsubscribePush godoc
// @Summary      Unsubscribe from Web Push notifications
// @Description  Removes a Web Push subscription endpoint
// @Tags         notifications
// @Security     BearerAuth
// @Produce      json
// @Param        endpoint query    string true "Push endpoint"
// @Success      200      {object} respond.StandardResponse
// @Failure      400      {object} respond.StandardResponse
// @Failure      401      {object} respond.StandardResponse
// @Router       /notifications/push/unsubscribe [delete]
func (h *NotificationHandler) UnsubscribePush(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	endpoint := r.URL.Query().Get("endpoint")
	if endpoint == "" {
		respond.BadRequest(w, "endpoint is required")
		return
	}
	if err := h.NUsecase.UnsubscribePush(r.Context(), userID, endpoint); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "push subscription removed"})
}
