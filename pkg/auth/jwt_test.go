package auth

import (
	"testing"
	"time"
)

func TestGenerateAndValidateToken(t *testing.T) {
	userID := "user-123"
	role := "mentor"

	tokenStr, err := GenerateToken(userID, role)
	if err != nil {
		t.Fatalf("unexpected error generating token: %v", err)
	}
	if tokenStr == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := ValidateToken(tokenStr)
	if err != nil {
		t.Fatalf("unexpected error validating token: %v", err)
	}

	if claims.UserID != userID {
		t.Errorf("expected userID %s, got %s", userID, claims.UserID)
	}
	if claims.Role != role {
		t.Errorf("expected role %s, got %s", role, claims.Role)
	}
	if claims.ExpiresAt.Time.Before(time.Now()) {
		t.Error("expected token to be valid in future")
	}
}

func TestValidateInvalidToken(t *testing.T) {
	_, err := ValidateToken("invalid.jwt.token")
	if err == nil {
		t.Error("expected error for invalid token, got nil")
	}
}

func TestTokenRevocation(t *testing.T) {
	token, err := GenerateToken("user-revoke-1", "mentee")
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}
	if IsTokenRevoked(t.Context(), token) {
		t.Fatalf("newly issued token should not be revoked")
	}
	if err := RevokeToken(t.Context(), token); err != nil {
		t.Fatalf("RevokeToken failed: %v", err)
	}
	if !IsTokenRevoked(t.Context(), token) {
		t.Fatalf("token should be marked revoked after RevokeToken")
	}
}
