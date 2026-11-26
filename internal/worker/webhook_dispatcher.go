package worker

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"time"

	"promentor/internal/developer/domain"
	"promentor/pkg/logger"
	"promentor/pkg/telemetry"

	"go.uber.org/zap"
)

type WebhookDispatcher struct {
	repo       domain.DeveloperRepository
	httpClient *http.Client
	breaker    *telemetry.CircuitBreaker
}

func NewWebhookDispatcher(repo domain.DeveloperRepository) *WebhookDispatcher {
	return &WebhookDispatcher{
		repo: repo,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		breaker: telemetry.NewCircuitBreaker(5, 30*time.Second),
	}
}

// ProcessPendingDeliveries fetches pending webhook deliveries, sends HTTP POST with HMAC signature,
// and manages retry backoff (max 3 attempts).
func (d *WebhookDispatcher) ProcessPendingDeliveries(ctx context.Context) {
	deliveries, err := d.repo.GetPendingDeliveries(ctx, 20)
	if err != nil {
		logger.Log.Error("failed to get pending webhook deliveries", zap.Error(err))
		return
	}

	for _, del := range deliveries {
		wh, err := d.repo.GetWebhookByID(ctx, del.WebhookID)
		if err != nil || !wh.IsActive {
			_ = d.repo.UpdateDeliveryStatus(ctx, del.ID, 0, del.Attempts+1, "failed", nil)
			continue
		}

		mac := hmac.New(sha256.New, []byte(wh.Secret))
		mac.Write([]byte(del.Payload))
		signature := hex.EncodeToString(mac.Sum(nil))

		req, err := http.NewRequestWithContext(ctx, "POST", wh.URL, bytes.NewBufferString(del.Payload))
		if err != nil {
			_ = d.repo.UpdateDeliveryStatus(ctx, del.ID, 0, del.Attempts+1, "failed", nil)
			continue
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-ProMentor-Signature", signature)
		req.Header.Set("X-ProMentor-Event", del.EventType)

		var statusCode int
		err = d.breaker.Execute(func() error {
			resp, httpErr := d.httpClient.Do(req)
			if httpErr != nil {
				return httpErr
			}
			statusCode = resp.StatusCode
			_ = resp.Body.Close()
			if statusCode >= 500 {
				return telemetry.ErrCircuitOpen
			}
			return nil
		})

		attempts := del.Attempts + 1
		if err == nil && statusCode >= 200 && statusCode < 300 {
			_ = d.repo.UpdateDeliveryStatus(ctx, del.ID, statusCode, attempts, "success", nil)
		} else {
			if attempts >= 3 {
				_ = d.repo.UpdateDeliveryStatus(ctx, del.ID, statusCode, attempts, "failed", nil)
			} else {
				// Exponential backoff: 2min, 10min
				delay := time.Duration(attempts*attempts*2) * time.Minute
				nextRetry := time.Now().UTC().Add(delay)
				_ = d.repo.UpdateDeliveryStatus(ctx, del.ID, statusCode, attempts, "pending", &nextRetry)
			}
		}
	}
}
