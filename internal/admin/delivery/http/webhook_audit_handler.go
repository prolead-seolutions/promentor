package http

import (
	"net/http"

	"promentor/pkg/db"
	"promentor/pkg/models"
	"promentor/pkg/respond"
)

// GetWebhookAuditLogs returns recent processed webhook events from ProLead Meet and Stripe for idempotency verification.
func (h *AdminHandler) GetWebhookAuditLogs(w http.ResponseWriter, r *http.Request) {
	source := r.URL.Query().Get("source")
	limit := 50
	offset := 0

	var events []models.ProcessedWebhookEvent
	var total int64

	if db.DB != nil {
		query := db.DB.WithContext(r.Context()).Model(&models.ProcessedWebhookEvent{})
		if source != "" {
			query = query.Where("source = ?", source)
		}
		query.Count(&total)
		query.Order("created_at desc").Limit(limit).Offset(offset).Find(&events)
	}

	respond.OK(w, map[string]interface{}{
		"events": events,
		"total":  total,
		"limit":  limit,
		"offset": offset,
	})
}
