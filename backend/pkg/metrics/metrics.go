package metrics

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	httpRequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "promentor_http_requests_total",
			Help: "Total number of HTTP requests processed, partitioned by status code and method.",
		},
		[]string{"method", "path", "status"},
	)

	httpRequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "promentor_http_request_duration_seconds",
			Help:    "Histogram of response latency for HTTP requests.",
			Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5, 10},
		},
		[]string{"method", "path"},
	)

	activeWebSockets = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "promentor_active_websocket_connections",
			Help: "Number of currently connected WebSocket clients.",
		},
	)

	authzDenialsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "promentor_authz_denials_total",
			Help: "Total number of 403 authorization denials by role and permission.",
		},
		[]string{"role", "permission"},
	)
)

// IncAuthzDenial increments the 403 authorization denial telemetry metric.
func IncAuthzDenial(role, permission string) {
	authzDenialsTotal.WithLabelValues(role, permission).Inc()
}

// Middleware records HTTP metrics for Prometheus.
func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		next.ServeHTTP(ww, r)

		duration := time.Since(start).Seconds()
		statusStr := strconv.Itoa(ww.Status())
		path := r.URL.Path

		httpRequestsTotal.WithLabelValues(r.Method, path, statusStr).Inc()
		httpRequestDuration.WithLabelValues(r.Method, path).Observe(duration)
	})
}

// IncActiveWebSockets increments the gauge of connected WS clients.
func IncActiveWebSockets() {
	activeWebSockets.Inc()
}

// DecActiveWebSockets decrements the gauge of connected WS clients.
func DecActiveWebSockets() {
	activeWebSockets.Dec()
}

// Handler returns the Prometheus HTTP metrics handler.
func Handler() http.Handler {
	return promhttp.Handler()
}
