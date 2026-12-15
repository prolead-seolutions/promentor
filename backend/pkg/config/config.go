package config

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func Load() {
	for _, path := range []string{".env", "../.env", "../../.env"} {
		if _, err := os.Stat(path); err == nil {
			if err := godotenv.Load(path); err == nil {
				return
			}
		}
	}
	log.Println("No .env file found, relying on environment variables.")
}

func Get(key string, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

// Require panics at startup if any of the given environment variable keys are
// missing or empty. Call this immediately after Load() in main().
func Require(keys ...string) {
	var missing []string
	for _, k := range keys {
		if strings.TrimSpace(os.Getenv(k)) == "" {
			missing = append(missing, k)
		}
	}
	if len(missing) > 0 {
		panic(fmt.Sprintf("FATAL: required environment variable(s) not set: %s", strings.Join(missing, ", ")))
	}
}

// ValidateSecurity validates critical security posture of environment variables.
// When APP_ENV is set to "production", "prod", "staging", or "stage", strict checks are enforced.
func ValidateSecurity() error {
	env := strings.ToLower(Get("APP_ENV", "development"))
	if env == "production" || env == "prod" || env == "staging" || env == "stage" {
		jwtSec := Get("JWT_SECRET", "")
		if len(jwtSec) < 32 || strings.Contains(jwtSec, "super-secret") || strings.Contains(jwtSec, "local-key") {
			return fmt.Errorf("insecure JWT_SECRET configured in %s environment: must be >=32 characters and not use placeholder values", env)
		}

		encKey := Get("ENCRYPTION_KEY", "")
		if len(encKey) != 32 || strings.Contains(encKey, "super-secret") {
			return fmt.Errorf("insecure ENCRYPTION_KEY configured in %s environment: must be exactly 32 bytes and not use placeholder values", env)
		}

		allowedOrigins := Get("ALLOWED_ORIGINS", "")
		if allowedOrigins == "*" || allowedOrigins == "" {
			return fmt.Errorf("insecure ALLOWED_ORIGINS in %s environment: wildcard '*' is forbidden", env)
		}

		dbURL := Get("DATABASE_URL", "")
		if strings.Contains(dbURL, "sslmode=disable") && env == "production" {
			return fmt.Errorf("insecure DATABASE_URL in production: sslmode=disable is forbidden")
		}

		meetSecret := Get("PROLEAD_MEET_SECRET", "")
		meetSecretLower := strings.ToLower(meetSecret)
		if len(meetSecret) < 32 ||
			strings.Contains(meetSecretLower, "default_secret") ||
			strings.Contains(meetSecretLower, "change_in_prod") ||
			strings.Contains(meetSecretLower, "change_me") ||
			meetSecret == "prolead_secret_participant_token_auth_key_2026" {
			return fmt.Errorf("insecure PROLEAD_MEET_SECRET in %s: must be >=32 characters and not use placeholder or default values", env)
		}

		meetKey := Get("PROLEAD_MEET_API_KEY", "")
		meetKeyLower := strings.ToLower(meetKey)
		if len(meetKey) < 16 ||
			strings.Contains(meetKeyLower, "placeholder") ||
			strings.Contains(meetKeyLower, "change_me") ||
			meetKey == "plk_live_7c17415ae783207c5ad1b235f760abf9" {
			return fmt.Errorf("insecure PROLEAD_MEET_API_KEY in %s: must be configured without placeholder or default values", env)
		}

		storageProvider := strings.ToLower(Get("STORAGE_PROVIDER", "local"))
		fileKey := Get("PROLEAD_FILE_API_KEY", "")
		if (storageProvider == "prolead" || storageProvider == "prolead-file" || storageProvider == "prolead_file" || storageProvider == "gostore" || fileKey != "") &&
			(len(fileKey) < 16 || fileKey == "gostore-master-secret-key" || strings.Contains(strings.ToLower(fileKey), "placeholder") || strings.Contains(strings.ToLower(fileKey), "change_me")) {
			return fmt.Errorf("insecure PROLEAD_FILE_API_KEY in %s: must be >=16 characters and not use default or placeholder values", env)
		}

		loggerURL := strings.TrimSpace(Get("PROLEAD_LOGGER_URL", ""))
		loggerKey := Get("PROLEAD_LOGGER_API_KEY", "")
		if (loggerURL != "" || loggerKey != "") &&
			(len(loggerKey) < 16 || loggerKey == "pl_live_50f1b95e52d7ce62d06a17c61be46fd1" || strings.Contains(strings.ToLower(loggerKey), "placeholder") || strings.Contains(strings.ToLower(loggerKey), "change_me")) {
			return fmt.Errorf("insecure PROLEAD_LOGGER_API_KEY in %s: must be >=16 characters and not use default or placeholder values", env)
		}

		for _, stripeKey := range []string{"STRIPE_WEBHOOK_SECRET", "STRIPE_PRICE_PREMIUM_MONTHLY", "STRIPE_PRICE_PREMIUM_ANNUAL"} {
			val := strings.ToLower(Get(stripeKey, ""))
			if val != "" && (strings.Contains(val, "mock") || strings.Contains(val, "placeholder")) {
				return fmt.Errorf("insecure %s in %s: mock or placeholder values are forbidden", stripeKey, env)
			}
		}
	}
	return nil
}

// GoogleCallbackURI returns the consistent OAuth 2.0 callback URL used for both
// initiating Google authorization and exchanging the authorization code.
func GoogleCallbackURI() string {
	if uri := strings.TrimSpace(Get("GOOGLE_REDIRECT_URI", "")); uri != "" && strings.HasSuffix(uri, "/api/v1/auth/oauth/google/callback") {
		return uri
	}
	apiBaseURL := strings.TrimRight(Get("API_BASE_URL", "http://localhost:8080"), "/")
	return apiBaseURL + "/api/v1/auth/oauth/google/callback"
}

