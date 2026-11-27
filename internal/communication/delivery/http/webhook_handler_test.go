package http

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestHandleProLeadWebhook_SignatureVerification(t *testing.T) {
	os.Setenv("PROLEAD_MEET_SECRET", "test_webhook_secret_key")
	defer os.Unsetenv("PROLEAD_MEET_SECRET")

	h := NewCommunicationHandler(&mockCommUsecase{})

	payload := `{"id":"evt-123","type":"room.closed","timestamp":"2026-11-27T12:00:00Z","data":{"room_code":"pro-test-123","duration_seconds":360,"duration_formatted":"6m 0s"}}`

	// 1. Invalid signature
	req := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/prolead-meet", bytes.NewBufferString(payload))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-ProLead-Signature", "sha256=invalidsignaturehere")
	rec := httptest.NewRecorder()

	h.HandleProLeadWebhook(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for invalid signature, got %d", rec.Code)
	}

	// 2. Valid signature
	mac := hmac.New(sha256.New, []byte("test_webhook_secret_key"))
	mac.Write([]byte(payload))
	validSig := "sha256=" + hex.EncodeToString(mac.Sum(nil))

	req2 := httptest.NewRequest(http.MethodPost, "/api/v1/webhooks/prolead-meet", bytes.NewBufferString(payload))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("X-ProLead-Signature", validSig)
	rec2 := httptest.NewRecorder()

	h.HandleProLeadWebhook(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Errorf("expected 200 for valid signature, got %d: %s", rec2.Code, rec2.Body.String())
	}
}
