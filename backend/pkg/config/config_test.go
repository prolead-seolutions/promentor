package config_test

import (
	"os"
	"testing"

	"promentor/pkg/config"
)

func TestGetAndFallback(t *testing.T) {
	os.Setenv("TEST_KEY_EXISTING", "hello_world")
	defer os.Unsetenv("TEST_KEY_EXISTING")

	if val := config.Get("TEST_KEY_EXISTING", "fallback"); val != "hello_world" {
		t.Errorf("expected hello_world, got %s", val)
	}

	if val := config.Get("TEST_KEY_NONEXISTENT", "fallback"); val != "fallback" {
		t.Errorf("expected fallback, got %s", val)
	}
}

func TestValidateSecurity_Development(t *testing.T) {
	os.Setenv("APP_ENV", "development")
	defer os.Unsetenv("APP_ENV")

	if err := config.ValidateSecurity(); err != nil {
		t.Fatalf("expected nil error in development, got: %v", err)
	}
}

func TestValidateSecurity_ProductionRejectsInsecureSecrets(t *testing.T) {
	os.Setenv("APP_ENV", "production")
	defer os.Unsetenv("APP_ENV")

	// Missing / weak JWT secret
	os.Setenv("JWT_SECRET", "super-secret-local-key")
	os.Setenv("ENCRYPTION_KEY", "12345678901234567890123456789012")
	os.Setenv("ALLOWED_ORIGINS", "https://app.promentor.io")
	os.Setenv("DATABASE_URL", "postgres://user:pass@db:5432/db?sslmode=require")

	if err := config.ValidateSecurity(); err == nil {
		t.Errorf("expected error for placeholder JWT_SECRET in production, got nil")
	}

	// Valid JWT secret, but placeholder encryption key
	os.Setenv("JWT_SECRET", "a-very-long-and-secure-random-token-exceeding-64-characters-generated-securely")
	os.Setenv("ENCRYPTION_KEY", "super-secret-32-byte-key-here-xx")

	if err := config.ValidateSecurity(); err == nil {
		t.Errorf("expected error for placeholder ENCRYPTION_KEY in production, got nil")
	}

	// Valid keys, but wildcard CORS
	os.Setenv("ENCRYPTION_KEY", "0123456789abcdef0123456789abcdef")
	os.Setenv("ALLOWED_ORIGINS", "*")

	if err := config.ValidateSecurity(); err == nil {
		t.Errorf("expected error for wildcard ALLOWED_ORIGINS in production, got nil")
	}

	// Valid keys, but disabled SSL for production DB
	os.Setenv("ALLOWED_ORIGINS", "https://app.promentor.io")
	os.Setenv("DATABASE_URL", "postgres://user:pass@db:5432/db?sslmode=disable")
	os.Setenv("PROLEAD_MEET_SECRET", "super-secret-production-meet-secret-32-bytes!")
	os.Setenv("PROLEAD_MEET_API_KEY", "plk_live_test_api_key_valid")

	if err := config.ValidateSecurity(); err == nil {
		t.Errorf("expected error for sslmode=disable in production, got nil")
	}

	// Insecure ProLead Meet secret
	os.Setenv("DATABASE_URL", "postgres://user:pass@db:5432/db?sslmode=require")
	os.Setenv("PROLEAD_MEET_SECRET", "change_in_prod")
	if err := config.ValidateSecurity(); err == nil {
		t.Errorf("expected error for placeholder PROLEAD_MEET_SECRET in production, got nil")
	}

	// Mock Stripe webhook secret rejected in production
	os.Setenv("PROLEAD_MEET_SECRET", "super-secret-production-meet-secret-32-bytes!")
	os.Setenv("PROLEAD_MEET_API_KEY", "plk_live_test_api_key_valid")
	os.Setenv("STRIPE_WEBHOOK_SECRET", "whsec_MockStripeWebhookSecretForLocalDevTesting")
	defer os.Unsetenv("STRIPE_WEBHOOK_SECRET")
	if err := config.ValidateSecurity(); err == nil {
		t.Errorf("expected error for mock STRIPE_WEBHOOK_SECRET in production, got nil")
	}

	// All valid production settings
	os.Unsetenv("STRIPE_WEBHOOK_SECRET")
	if err := config.ValidateSecurity(); err != nil {
		t.Errorf("expected nil error for valid production settings, got: %v", err)
	}
}
