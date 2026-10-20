package audit

import (
	"testing"
	"time"

	"promentor/pkg/models"
)

func TestCalculateAndVerifyAuditHMAC(t *testing.T) {
	secret := "test-secret"
	now := time.Now().UTC()

	sig := CalculateHMAC(secret, "u1", "user.login", "user", "u1", "Login successful", "127.0.0.1", now.Format(time.RFC3339))
	if sig == "" {
		t.Fatal("expected non-empty HMAC signature")
	}

	entry := &models.AuditLog{
		ActorID:       "u1",
		Action:        "user.login",
		TargetType:    "user",
		TargetID:      "u1",
		Details:       "Login successful",
		IPAddress:     "127.0.0.1",
		HMACSignature: sig,
		CreatedAt:     now,
	}

	if !VerifyAuditEntry(secret, entry) {
		t.Error("expected audit entry verification to succeed")
	}

	// Tamper with details
	entry.Details = "Tampered details"
	if VerifyAuditEntry(secret, entry) {
		t.Error("expected verification to fail after tampering")
	}
}
