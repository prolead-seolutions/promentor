package middleware

import (
	"context"
	"net/http"
	"strings"

	"promentor/internal/developer/domain"
	"promentor/pkg/db"
	"promentor/pkg/models"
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

				role := "mentor"
				if db.DB != nil {
					var u models.User
					if err := db.DB.WithContext(r.Context()).Select("role, is_active").Where("id = ?", userID).First(&u).Error; err == nil {
						if !u.IsActive {
							respond.Error(w, http.StatusUnauthorized, "account is deactivated")
							return
						}
						if u.Role != "" {
							role = u.Role
						}
					}
				}

				ctx := context.WithValue(r.Context(), UserIDKey, userID)
				ctx = context.WithValue(ctx, RoleKey, role)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}

			// If no API key provided, pass to next middleware (e.g. JWT Auth)
			next.ServeHTTP(w, r)
		})
	}
}
