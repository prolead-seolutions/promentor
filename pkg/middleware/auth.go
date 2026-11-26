package middleware

import (
	"context"
	"net/http"
	"promentor/pkg/auth"
	"promentor/pkg/db"
	"promentor/pkg/models"
	"strings"
)

type contextKey string

const UserIDKey contextKey = "userID"
const RoleKey contextKey = "role"

func AuthRequired(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// If already authenticated by upstream middleware (e.g. APIKeyAuthMiddleware)
		if uid, ok := UserIDFromCtx(r); ok && uid != "" {
			if _, okRole := RoleFromCtx(r); okRole {
				next.ServeHTTP(w, r)
				return
			}
		}

		tokenStr := ""
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				tokenStr = parts[1]
			} else {
				http.Error(w, `{"error":"invalid authorization format, expected Bearer <token>"}`, http.StatusUnauthorized)
				return
			}
		} else if qToken := r.URL.Query().Get("token"); qToken != "" {
			tokenStr = qToken
		} else if cookie, err := r.Cookie("token"); err == nil && cookie.Value != "" {
			tokenStr = cookie.Value
		}

		if tokenStr == "" {
			http.Error(w, `{"error":"authorization required"}`, http.StatusUnauthorized)
			return
		}

		claims, err := auth.ValidateToken(tokenStr)
		if err != nil {
			http.Error(w, `{"error":"invalid or expired token"}`, http.StatusUnauthorized)
			return
		}
		if auth.IsTokenRevoked(r.Context(), tokenStr) {
			http.Error(w, `{"error":"token has been revoked"}`, http.StatusUnauthorized)
			return
		}

		if db.DB != nil {
			var u models.User
			if err := db.DB.WithContext(r.Context()).Select("is_active").Where("id = ?", claims.UserID).First(&u).Error; err == nil {
				if !u.IsActive {
					http.Error(w, `{"error":"account is deactivated or suspended"}`, http.StatusUnauthorized)
					return
				}
			}
		}

		ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, RoleKey, claims.Role)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OptionalAuth extracts token claims if present, but does not block requests without token.
func OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader != "" {
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) == 2 && parts[0] == "Bearer" {
				claims, err := auth.ValidateToken(parts[1])
				if err == nil && !auth.IsTokenRevoked(r.Context(), parts[1]) {
					ctx := context.WithValue(r.Context(), UserIDKey, claims.UserID)
					ctx = context.WithValue(ctx, RoleKey, claims.Role)
					next.ServeHTTP(w, r.WithContext(ctx))
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

// UserIDFromCtx safely extracts the userID from the request context.
// Returns ("", false) if not present (e.g., middleware was skipped).
func UserIDFromCtx(r *http.Request) (string, bool) {
	v, ok := r.Context().Value(UserIDKey).(string)
	return v, ok
}

// RoleFromCtx safely extracts the role from the request context.
// Returns ("", false) if not present.
func RoleFromCtx(r *http.Request) (string, bool) {
	v, ok := r.Context().Value(RoleKey).(string)
	return v, ok
}

// RequireRole returns a middleware that allows only users with the given role.
func RequireRole(role string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			userRole, ok := RoleFromCtx(r)
			if !ok || userRole != role {
				w.Header().Set("Content-Type", "application/json")
				http.Error(w, `{"error":"forbidden"}`, http.StatusForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
