// Package audit provides helpers for recording security and administrative audit events with tamper-proof HMAC signatures.
package audit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"

	"promentor/pkg/config"
	"promentor/pkg/logger"
	"promentor/pkg/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// CalculateHMAC computes SHA-256 HMAC digest for an audit entry to guarantee immutability.
func CalculateHMAC(secret, actorID, action, targetType, targetID, details, ip, timestamp string) string {
	payload := fmt.Sprintf("%s|%s|%s|%s|%s|%s|%s", actorID, action, targetType, targetID, details, ip, timestamp)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return hex.EncodeToString(mac.Sum(nil))
}

// LogSecurityEvent asynchronously persists an audit log record into the database.
func LogSecurityEvent(db *gorm.DB, actorID, action, targetType, targetID, details, ip string) {
	if db == nil {
		logger.Log.Info("audit event (no db)",
			zap.String("actor", actorID),
			zap.String("action", action),
			zap.String("target_type", targetType),
			zap.String("target_id", targetID),
		)
		return
	}

	secret := config.Get("AUDIT_HMAC_SECRET", "promentor-audit-tamper-proof-secret-2026")
	now := time.Now().UTC()
	sig := CalculateHMAC(secret, actorID, action, targetType, targetID, details, ip, now.Format(time.RFC3339))

	go func() {
		entry := &models.AuditLog{
			ActorID:       actorID,
			Action:        action,
			TargetType:    targetType,
			TargetID:      targetID,
			Details:       details,
			IPAddress:     ip,
			HMACSignature: sig,
			CreatedAt:     now,
		}
		if err := db.WithContext(context.Background()).Create(entry).Error; err != nil {
			logger.Log.Warn("failed to persist audit log entry", zap.Error(err))
		}
	}()
}

// VerifyAuditEntry validates if an audit record has been tampered with.
func VerifyAuditEntry(secret string, entry *models.AuditLog) bool {
	expected := CalculateHMAC(secret, entry.ActorID, entry.Action, entry.TargetType, entry.TargetID, entry.Details, entry.IPAddress, entry.CreatedAt.Format(time.RFC3339))
	return hmac.Equal([]byte(entry.HMACSignature), []byte(expected))
}
