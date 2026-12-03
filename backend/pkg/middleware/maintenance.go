package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"promentor/pkg/cache"
	"promentor/pkg/db"
	"promentor/pkg/models"
)

const maintenanceCacheKey = "system:maintenance_mode"

type maintenanceState struct {
	Enabled bool   `json:"enabled"`
	Message string `json:"message"`
}

// InvalidateMaintenanceCache clears the cached maintenance flag immediately after admin updates.
func InvalidateMaintenanceCache(ctx context.Context) {
	_ = cache.Default().Delete(ctx, maintenanceCacheKey)
}

func getMaintenanceState(ctx context.Context) maintenanceState {
	if raw, ok := cache.Default().Get(ctx, maintenanceCacheKey); ok {
		var st maintenanceState
		if err := json.Unmarshal([]byte(raw), &st); err == nil {
			return st
		}
	}

	st := maintenanceState{Enabled: false}
	if db.DB != nil {
		var setting models.SystemSetting
		if err := db.DB.WithContext(ctx).Where("key = ?", "maintenance_mode").First(&setting).Error; err == nil {
			st.Enabled = setting.Value == "true"
			st.Message = setting.Description
		}
	}

	if b, err := json.Marshal(st); err == nil {
		_ = cache.Default().Set(ctx, maintenanceCacheKey, string(b), 15*time.Second)
	}
	return st
}

// MaintenanceMode enforces the platform maintenance_mode setting on non-admin traffic.
// Health probes, metrics, login, config/flags, and /api/v1/admin/* remain accessible.
func MaintenanceMode(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		if p == "/health" || p == "/healthz" || p == "/ready" || p == "/live" || p == "/metrics" ||
			strings.HasPrefix(p, "/api/v1/admin") ||
			strings.HasPrefix(p, "/api/v1/auth/login") ||
			strings.HasPrefix(p, "/api/v1/auth/refresh") ||
			strings.HasPrefix(p, "/api/v1/config") {
			next.ServeHTTP(w, r)
			return
		}

		st := getMaintenanceState(r.Context())
		if st.Enabled {
			msg := st.Message
			if msg == "" {
				msg = "Platform is currently undergoing scheduled maintenance. Please try again shortly."
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Retry-After", "300")
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]interface{}{
				"error":            "maintenance_mode",
				"message":          msg,
				"maintenance_mode": true,
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
