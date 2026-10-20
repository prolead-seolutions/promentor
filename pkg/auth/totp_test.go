package auth

import (
	"testing"
	"time"
)

func TestTOTPSecretAndVerification(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret failed: %v", err)
	}

	if len(secret) == 0 {
		t.Fatal("expected non-empty secret")
	}

	url := GenerateTOTPURL(secret, "test@promentor.io", "ProMentor")
	if len(url) == 0 {
		t.Fatal("expected non-empty TOTP URL")
	}

	now := time.Now()
	code, err := GenerateTOTPCode(secret, now)
	if err != nil {
		t.Fatalf("GenerateTOTPCode failed: %v", err)
	}

	if len(code) != 6 {
		t.Fatalf("expected 6-digit code, got %s", code)
	}

	if !ValidateTOTP(secret, code) {
		t.Errorf("expected valid TOTP code to validate successfully")
	}

	if ValidateTOTP(secret, "000000") && code != "000000" {
		t.Errorf("expected bogus code to fail validation")
	}
}
