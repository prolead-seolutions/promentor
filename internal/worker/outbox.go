package worker

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"

	"promentor/pkg/logger"
	"promentor/pkg/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

const (
	maxOutboxRetries = 5
	outboxBatchLimit = 50
)

// ProcessOutboxEvents processes pending outbox events using exponential backoff and DLQ.
func ProcessOutboxEvents(ctx context.Context, db *gorm.DB) {
	now := time.Now().UTC()
	var events []models.OutboxEvent

	// Mute routine polling query logging when rows = 0
	pollDB := db.Session(&gorm.Session{
		Logger: db.Logger.LogMode(gormlogger.Warn),
	})

	err := pollDB.WithContext(ctx).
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

func dispatchOutboxEvent(ctx context.Context, db *gorm.DB, evt *models.OutboxEvent) error {
	var webhooks []models.Webhook
	if err := db.WithContext(ctx).Where("is_active = ?", true).Find(&webhooks).Error; err != nil {
		return err
	}

	client := &http.Client{Timeout: 5 * time.Second}
	var deliveryErrors []string

	for _, wh := range webhooks {
		var subscribedEvents []string
		_ = json.Unmarshal([]byte(wh.Events), &subscribedEvents)

		matches := false
		for _, e := range subscribedEvents {
			if e == "*" || e == evt.EventType {
				matches = true
				break
			}
		}
		if !matches && strings.Contains(wh.Events, evt.EventType) {
			matches = true
		}

		if !matches {
			continue
		}

		// Prevent re-delivering to endpoints that already succeeded for this event/payload
		var existingCount int64
		if err := db.WithContext(ctx).Model(&models.WebhookDelivery{}).
			Where("webhook_id = ? AND event_type = ? AND payload = ? AND status = 'success'", wh.ID, evt.EventType, evt.Payload).
			Count(&existingCount).Error; err == nil && existingCount > 0 {
			continue
		}

		mac := hmac.New(sha256.New, []byte(wh.Secret))
		mac.Write([]byte(evt.Payload))
		signature := hex.EncodeToString(mac.Sum(nil))

		req, err := http.NewRequestWithContext(ctx, "POST", wh.URL, bytes.NewBufferString(evt.Payload))
		if err != nil {
			_ = db.WithContext(ctx).Create(&models.WebhookDelivery{
				WebhookID:  wh.ID,
				EventType:  evt.EventType,
				Payload:    evt.Payload,
				StatusCode: 0,
				Attempts:   1,
				Status:     "failed",
				CreatedAt:  time.Now().UTC(),
				UpdatedAt:  time.Now().UTC(),
			}).Error
			deliveryErrors = append(deliveryErrors, "webhook init failed: "+err.Error())
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-ProMentor-Signature", signature)
		req.Header.Set("X-ProMentor-Event", evt.EventType)

		resp, reqErr := client.Do(req)
		statusCode := 0
		if resp != nil {
			statusCode = resp.StatusCode
			_ = resp.Body.Close()
		}

		status := "failed"
		if reqErr == nil && statusCode >= 200 && statusCode < 300 {
			status = "success"
		} else {
			if reqErr != nil {
				deliveryErrors = append(deliveryErrors, "network error: "+reqErr.Error())
			} else {
				deliveryErrors = append(deliveryErrors, fmt.Sprintf("HTTP status %d", statusCode))
			}
		}

		_ = db.WithContext(ctx).Create(&models.WebhookDelivery{
			WebhookID:  wh.ID,
			EventType:  evt.EventType,
			Payload:    evt.Payload,
			StatusCode: statusCode,
			Attempts:   1,
			Status:     status,
			CreatedAt:  time.Now().UTC(),
			UpdatedAt:  time.Now().UTC(),
		}).Error
	}

	if len(deliveryErrors) > 0 {
		return errors.New(strings.Join(deliveryErrors, "; "))
	}

	return nil
}
