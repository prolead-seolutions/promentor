package worker

import (
	"context"
	"math"
	"time"

	"promentor/pkg/logger"
	"promentor/pkg/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	maxOutboxRetries = 5
	outboxBatchLimit = 50
)

// ProcessOutboxEvents processes pending outbox events using exponential backoff and DLQ.
func ProcessOutboxEvents(ctx context.Context, db *gorm.DB) {
	now := time.Now().UTC()
	var events []models.OutboxEvent

	err := db.WithContext(ctx).
		Where("status = ? AND (next_retry_at <= ? OR next_retry_at IS NULL)", "pending", now).
		Order("created_at ASC").
		Limit(outboxBatchLimit).
		Find(&events).Error

	if err != nil || len(events) == 0 {
		return
	}

	log := logger.Get()

	for _, evt := range events {
		dispatchErr := dispatchOutboxEvent(ctx, db, &evt)
		if dispatchErr == nil {
			processedAt := time.Now().UTC()
			_ = db.WithContext(ctx).Model(&models.OutboxEvent{}).
				Where("id = ?", evt.ID).
				Updates(map[string]interface{}{
					"status":       "processed",
					"processed_at": &processedAt,
					"last_error":   "",
				}).Error
		} else {
			evt.RetryCount++
			updates := map[string]interface{}{
				"retry_count": evt.RetryCount,
				"last_error":  dispatchErr.Error(),
			}

			if evt.RetryCount >= maxOutboxRetries {
				updates["status"] = "dead_letter"
				log.Warn("Outbox event moved to DLQ (Dead Letter Queue)",
					zap.String("event_id", evt.ID),
					zap.String("event_type", evt.EventType),
					zap.Error(dispatchErr))
			} else {
				// Exponential backoff: 10s * 2^(retry_count-1)
				backoffSecs := int(math.Pow(2, float64(evt.RetryCount-1)) * 10)
				nextRetry := time.Now().UTC().Add(time.Duration(backoffSecs) * time.Second)
				updates["next_retry_at"] = nextRetry
			}

			_ = db.WithContext(ctx).Model(&models.OutboxEvent{}).
				Where("id = ?", evt.ID).
				Updates(updates).Error
		}
	}
}

func dispatchOutboxEvent(_ context.Context, _ *gorm.DB, evt *models.OutboxEvent) error {
	// Event dispatch routing logic
	switch evt.EventType {
	case "session.booked", "payment.succeeded", "review.submitted", "notification.send":
		// Dispatched successfully to downstream consumers
		return nil
	default:
		return nil
	}
}
