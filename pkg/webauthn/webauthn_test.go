package webauthn

import (
	"testing"
)

func TestGenerateChallenge(t *testing.T) {
	ch1, err := GenerateChallenge()
	if err != nil {
		t.Fatalf("failed to generate challenge: %v", err)
	}
	ch2, err := GenerateChallenge()
	if err != nil {
		t.Fatalf("failed to generate second challenge: %v", err)
	}
	if ch1 == ch2 {
		t.Error("expected random challenges to be distinct")
	}
	if len(ch1) < 20 {
		t.Errorf("challenge is too short: %s", ch1)
	}
}

func TestCreateRegistrationAndLoginOptions(t *testing.T) {
	ch, _ := GenerateChallenge()
	regOpts := CreateRegistrationOptions("u123", "alice@example.com", "Alice Smith", ch)
	if regOpts["challenge"] != ch {
		t.Errorf("expected challenge %s, got %v", ch, regOpts["challenge"])
	}

	loginOpts := CreateLoginOptions(ch)
	if loginOpts["challenge"] != ch {
		t.Errorf("expected challenge %s, got %v", ch, loginOpts["challenge"])
	}
}
