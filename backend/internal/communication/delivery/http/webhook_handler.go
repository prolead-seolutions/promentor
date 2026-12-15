package http

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"promentor/pkg/config"
	"promentor/pkg/db"
	"promentor/pkg/logger"
	"promentor/pkg/models"
	"promentor/pkg/respond"

	"go.uber.org/zap"
)

// ProLeadWebhookEvent represents a signed incoming webhook event from ProLead Meet.
type ProLeadWebhookEvent struct {
	ID        string          `json:"id"`
	Type      string          `json:"type"` // e.g. "room.closed", "participant.left"
	Timestamp string          `json:"timestamp"`
	Data      json.RawMessage `json:"data"`
}

// ProLeadRoomClosedData carries metrics payload when a room closes.
type ProLeadRoomClosedData struct {
	RoomCode               string `json:"room_code"`
	DurationSeconds        int64  `json:"duration_seconds"`
	DurationFormatted      string `json:"duration_formatted"`
	ActiveParticipantCount int    `json:"active_participant_count"`
	TotalParticipantsSeen  int    `json:"total_participants_seen"`
}

// HandleProLeadWebhook receives and processes real-time meeting events from ProLead Meet.
// POST /api/v1/webhooks/prolead-meet
func (h *CommunicationHandler) HandleProLeadWebhook(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respond.Error(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		respond.BadRequest(w, "failed to read webhook body")
		return
	}

	// 1. Signature Verification via HMAC-SHA256 with Candidate Secrets Rotation Support
	sigHeader := r.Header.Get("X-ProLead-Signature")
	if sigHeader == "" {
		sigHeader = r.Header.Get("X-ProLead-Signature-256")
	}

	primarySecret := config.Get("PROLEAD_MEET_SECRET", "")
	prevSecret := config.Get("PROLEAD_MEET_SECRET_PREVIOUS", "")
	multipleSecrets := config.Get("PROLEAD_MEET_SECRETS", "")

	candidateSecrets := make([]string, 0, 4)
	if primarySecret != "" {
		candidateSecrets = append(candidateSecrets, primarySecret)
	}
	if prevSecret != "" {
		candidateSecrets = append(candidateSecrets, prevSecret)
	}
	if multipleSecrets != "" {
		for _, s := range strings.Split(multipleSecrets, ",") {
			s = strings.TrimSpace(s)
			if s != "" {
				candidateSecrets = append(candidateSecrets, s)
			}
		}
	}

	env := strings.ToLower(strings.TrimSpace(config.Get("APP_ENV", "development")))
	isStrictEnv := env == "production" || env == "prod" || env == "staging" || env == "stage"
	if isStrictEnv && len(candidateSecrets) == 0 {
		respond.Unauthorized(w, "webhook verification secret is required in production")
		return
	}

	if len(candidateSecrets) > 0 {
		if sigHeader == "" {
			logger.Log.Warn("ProLead Meet webhook missing signature header")
			respond.Unauthorized(w, "missing webhook signature")
			return
		}

		sigValid := false
		for _, secret := range candidateSecrets {
			mac := hmac.New(sha256.New, []byte(secret))
			mac.Write(bodyBytes)
			computedSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
			if hmac.Equal([]byte(sigHeader), []byte(computedSig)) {
				sigValid = true
				break
			}
		}

		if !sigValid {
			logger.Log.Warn("ProLead Meet webhook signature verification failed across all candidate keys",
				zap.String("received_sig", sigHeader),
			)
			respond.Unauthorized(w, "invalid webhook signature")
			return
		}
	}

	// 2. Unmarshal event
	var event ProLeadWebhookEvent
	if err := json.Unmarshal(bodyBytes, &event); err != nil {
		respond.BadRequest(w, "malformed webhook json payload")
		return
	}

	logger.Log.Info("Received ProLead Meet webhook event",
		zap.String("event_type", event.Type),
		zap.String("event_id", event.ID),
	)

	// Idempotency: verify if event was already processed
	if db.DB != nil && event.ID != "" {
		var count int64
		_ = db.DB.WithContext(r.Context()).
			Model(&models.ProcessedWebhookEvent{}).
			Where("event_id = ? AND source = 'prolead-meet'", event.ID).
			Count(&count).Error

		if count > 0 {
			logger.Log.Info("Ignoring already processed ProLead Meet webhook event (idempotency)",
				zap.String("event_id", event.ID),
			)
			respond.OK(w, map[string]interface{}{
				"status":    "already_processed",
				"event_id":  event.ID,
				"duplicate": true,
			})
			return
		}

		// Record event as processed
		_ = db.DB.WithContext(r.Context()).Create(&models.ProcessedWebhookEvent{
			EventID: event.ID,
			Source:  "prolead-meet",
		}).Error
	}

	// 3. Process event types
	switch event.Type {
	case "room.closed":
		var roomData ProLeadRoomClosedData
		if err := json.Unmarshal(event.Data, &roomData); err == nil && roomData.RoomCode != "" {
			h.processRoomClosedEvent(r.Context(), &roomData)
		}
	case "recording.ready":
		var recData struct {
			RoomCode     string `json:"room_code"`
			RecordingURL string `json:"recording_url"`
			SizeBytes    int64  `json:"size_bytes"`
		}
		if err := json.Unmarshal(event.Data, &recData); err == nil && recData.RoomCode != "" && recData.RecordingURL != "" {
			h.processRecordingReadyEvent(r.Context(), recData.RoomCode, recData.RecordingURL)
		}
	case "participant.left":
		logger.Log.Debug("Participant left ProLead room", zap.ByteString("data", event.Data))
	}

	respond.OK(w, map[string]interface{}{
		"status":   "processed",
		"event_id": event.ID,
		"type":     event.Type,
	})
}

func (h *CommunicationHandler) processRoomClosedEvent(ctx context.Context, data *ProLeadRoomClosedData) {
	if db.DB == nil {
		return
	}

	// Locate session by matching room code in MeetingLink (e.g., "pro-sess-123" or "sess-123")
	var session models.Session
	code := strings.ToLower(strings.TrimSpace(data.RoomCode))

	err := db.DB.WithContext(ctx).
		Where("LOWER(meeting_link) LIKE ?", "%"+code+"%").
		Order("created_at desc").
		First(&session).Error

	if err != nil {
		// Try matching by stripping common "pro-" prefix
		shortCode := strings.TrimPrefix(code, "pro-")
		err = db.DB.WithContext(ctx).
			Where("id = ? OR LOWER(meeting_link) LIKE ?", shortCode, "%"+shortCode+"%").
			Order("created_at desc").
			First(&session).Error
	}

	if err != nil {
		logger.Log.Warn("No ProMentor session found for closed room",
			zap.String("room_code", data.RoomCode),
		)
		return
	}

	// Auto-complete session if currently scheduled
	if session.Status == "scheduled" || session.Status == "pending" {
		updates := map[string]interface{}{
			"status": "completed",
		}
		if data.DurationFormatted != "" {
			noteAppend := "\n[Call Completed via ProLead Meet - Duration: " + data.DurationFormatted + "]"
			updates["notes"] = strings.TrimSpace(session.Notes + noteAppend)
		}
		if err := db.DB.WithContext(ctx).Model(&models.Session{}).Where("id = ?", session.ID).Updates(updates).Error; err != nil {
			logger.Log.Error("Failed to auto-complete session on room.closed", zap.Error(err))
		} else {
			logger.Log.Info("ProMentor session automatically completed from ProLead Meet room.closed webhook",
				zap.String("session_id", session.ID),
				zap.Int64("duration_seconds", data.DurationSeconds),
			)
		}
	}
}

func (h *CommunicationHandler) processRecordingReadyEvent(ctx context.Context, roomCode string, recordingURL string) {
	if db.DB == nil {
		return
	}

	var session models.Session
	code := strings.ToLower(strings.TrimSpace(roomCode))

	err := db.DB.WithContext(ctx).
		Where("LOWER(meeting_link) LIKE ?", "%"+code+"%").
		Order("created_at desc").
		First(&session).Error

	if err != nil {
		shortCode := strings.TrimPrefix(code, "pro-")
		err = db.DB.WithContext(ctx).
			Where("id = ? OR LOWER(meeting_link) LIKE ?", shortCode, "%"+shortCode+"%").
			Order("created_at desc").
			First(&session).Error
	}

	if err != nil {
		logger.Log.Warn("No ProMentor session found for recording.ready", zap.String("room_code", roomCode))
		return
	}

	if err := db.DB.WithContext(ctx).
		Model(&models.Session{}).
		Where("id = ?", session.ID).
		Update("recording_url", recordingURL).Error; err != nil {
		logger.Log.Error("Failed to update session recording URL", zap.Error(err))
	} else {
		logger.Log.Info("Linked ProLead Meet recording URL to session",
			zap.String("session_id", session.ID),
			zap.String("recording_url", recordingURL),
		)
	}
}
