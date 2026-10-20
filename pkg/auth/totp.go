package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpStepSeconds = 30
	totpDigits      = 6
)

// GenerateTOTPSecret generates a new cryptographically secure base32 TOTP secret.
func GenerateTOTPSecret() (string, error) {
	bytes := make([]byte, 20) // 160-bit key
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(bytes), nil
}

// GenerateTOTPURL creates an otpauth:// URI suitable for rendering as a QR code.
func GenerateTOTPURL(secret, userEmail, issuer string) string {
	if issuer == "" {
		issuer = "ProMentor"
	}
	label := fmt.Sprintf("%s:%s", issuer, userEmail)
	v := url.Values{}
	v.Set("secret", secret)
	v.Set("issuer", issuer)
	v.Set("algorithm", "SHA1")
	v.Set("digits", "6")
	v.Set("period", "30")

	return fmt.Sprintf("otpauth://totp/%s?%s", url.PathEscape(label), v.Encode())
}

// GenerateTOTPCode computes the standard 6-digit TOTP code for a secret at a given timestamp.
func GenerateTOTPCode(secret string, t time.Time) (string, error) {
	secret = strings.ToUpper(strings.TrimSpace(secret))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return "", fmt.Errorf("invalid base32 secret: %w", err)
	}

	counter := uint64(t.Unix() / totpStepSeconds)
	buf := make([]byte, 8)
	binary.BigEndian.PutUint64(buf, counter)

	mac := hmac.New(sha1.New, key)
	mac.Write(buf)
	hash := mac.Sum(nil)

	offset := hash[len(hash)-1] & 0x0f
	binaryCode := binary.BigEndian.Uint32(hash[offset : offset+4])
	binaryCode &= 0x7fffffff

	code := binaryCode % 1000000
	return fmt.Sprintf("%06d", code), nil
}

// ValidateTOTP verifies whether the given code matches the secret, allowing a ±1 step clock drift (±30 seconds).
func ValidateTOTP(secret, code string) bool {
	code = strings.TrimSpace(code)
	if len(code) != totpDigits {
		return false
	}

	now := time.Now()
	// Check current time, previous window (-30s), and next window (+30s)
	windows := []time.Time{
		now,
		now.Add(-totpStepSeconds * time.Second),
		now.Add(totpStepSeconds * time.Second),
	}

	for _, t := range windows {
		expected, err := GenerateTOTPCode(secret, t)
		if err == nil && subtleConstantTimeCompare(expected, code) {
			return true
		}
	}
	return false
}

func subtleConstantTimeCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := 0; i < len(a); i++ {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}
