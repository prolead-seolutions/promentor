package middleware

import (
	"context"
	"net/http"
	"strings"

	"promentor/internal/developer/domain"
	"promentor/pkg/respond"
)

// APIKeyAuthMiddleware verifies API keys and sets the user context.
func APIKeyAuthMiddleware(devUsecase domain.DeveloperUsecase) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawKey := r.Header.Get("X-API-Key")
			if rawKey == "" {
				authHeader := r.Header.Get("Authorization")
				if strings.HasPrefix(authHeader, "ApiKey ") {
					rawKey = strings.TrimPrefix(authHeader, "ApiKey ")
				}
			}

			if rawKey != "" {
				userID, err := devUsecase.ValidateAPIKey(r.Context(), rawKey)
				if err != nil {
					respond.Error(w, http.StatusUnauthorized, "invalid or expired API key: "+err.Error())
					return
				}
				ctx := context.WithValue(r.Context(), UserIDKey, userID)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// If no API key provided, pass to next middleware (e.g. JWT Auth)
			next.ServeHTTP(w, r)
		})
	}
}
