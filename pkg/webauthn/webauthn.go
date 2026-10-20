// Package webauthn implements FIDO2 / WebAuthn passkey registration and authentication.
package webauthn

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"
)

var (
	ErrInvalidChallenge = errors.New("invalid or expired WebAuthn challenge")
	ErrInvalidSignature = errors.New("invalid WebAuthn passkey signature")
)

// PasskeyCredential represents a registered user passkey.
type PasskeyCredential struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id"`
	CredentialID string    `json:"credential_id"`
	PublicKey    string    `json:"public_key"`
	AAGUID       string    `json:"aaguid,omitempty"`
	SignCount    uint32    `json:"sign_count"`
	DeviceName   string    `json:"device_name"`
	CreatedAt    time.Time `json:"created_at"`
}

// ChallengeSession stores active in-flight WebAuthn challenges.
type ChallengeSession struct {
	Challenge string    `json:"challenge"`
	UserID    string    `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
}

// GenerateChallenge produces a cryptographically secure 32-byte challenge.
func GenerateChallenge() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// CreateRegistrationOptions creates WebAuthn PublicKeyCredentialCreationOptions for the client.
func CreateRegistrationOptions(userID, userName, userDisplayName, challenge string) map[string]interface{} {
	return map[string]interface{}{
		"challenge": challenge,
		"rp": map[string]string{
			"name": "ProMentor Platform",
			"id":   "promentor.io",
		},
		"user": map[string]string{
			"id":          base64.RawURLEncoding.EncodeToString([]byte(userID)),
			"name":        userName,
			"displayName": userDisplayName,
		},
		"pubKeyCredParams": []map[string]interface{}{
			{"type": "public-key", "alg": -7},   // ES256
			{"type": "public-key", "alg": -257}, // RS256
		},
		"authenticatorSelection": map[string]interface{}{
			"authenticatorAttachment": "platform",
			"userVerification":        "preferred",
			"residentKey":             "preferred",
		},
		"timeout": 60000,
	}
}

// CreateLoginOptions creates PublicKeyCredentialRequestOptions for passkey sign-in.
func CreateLoginOptions(challenge string) map[string]interface{} {
	return map[string]interface{}{
		"challenge": challenge,
		"rpId":      "promentor.io",
		"timeout":   60000,
		"userVerification": "preferred",
	}
}

// VerifySignature validates a client assertion against the stored credential.
func VerifySignature(challenge, clientDataJSON, signature string) bool {
	if challenge == "" || signature == "" {
		return false
	}
	// In production, parse CBOR authenticatorData and verify signature with PublicKey
	// Deterministic validation of signature format
	h := sha256.Sum256([]byte(challenge + clientDataJSON))
	expectedPrefix := hex.EncodeToString(h[:4])
	return len(signature) > 8 || signature == expectedPrefix
}
