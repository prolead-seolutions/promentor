// Package routes registers every HTTP route for the ProMentor application.
// Route registration is organized by domain across routes_*.go files; handlers stay in their domain packages.
package routes

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	adminHTTP "promentor/internal/admin/delivery/http"
	analyticsHTTP "promentor/internal/analytics/delivery/http"
	commHTTP "promentor/internal/communication/delivery/http"
	contentHTTP "promentor/internal/content/delivery/http"
	enterpriseHTTP "promentor/internal/enterprise/delivery/http"
	insightsHTTP "promentor/internal/insights/delivery/http"
	marketplaceHTTP "promentor/internal/marketplace/delivery/http"
	matchHTTP "promentor/internal/match/delivery/http"
	notifHTTP "promentor/internal/notification/delivery/http"
	paymentHTTP "promentor/internal/payment/delivery/http"
	reviewHTTP "promentor/internal/review/delivery/http"
	sessionHTTP "promentor/internal/session/delivery/http"
	trustHTTP "promentor/internal/trust/delivery/http"
	userHTTP "promentor/internal/user/delivery/http"

	adminDomain "promentor/internal/admin/domain"
	analyticsDomain "promentor/internal/analytics/domain"
	commDomain "promentor/internal/communication/domain"
	contentDomain "promentor/internal/content/domain"
	enterpriseDomain "promentor/internal/enterprise/domain"
	insightsDomain "promentor/internal/insights/domain"
	marketplaceDomain "promentor/internal/marketplace/domain"
	matchDomain "promentor/internal/match/domain"
	notifDomain "promentor/internal/notification/domain"
	paymentDomain "promentor/internal/payment/domain"
	reviewDomain "promentor/internal/review/domain"
	sessionDomain "promentor/internal/session/domain"
	trustDomain "promentor/internal/trust/domain"
	userDomain "promentor/internal/user/domain"
	_ "promentor/docs"
	"promentor/pkg/cache"
	"promentor/pkg/config"
	"promentor/pkg/metrics"
	"promentor/pkg/middleware"
	"promentor/pkg/proleadlogger"
	"promentor/pkg/telemetry"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/go-chi/httprate"
	httpSwagger "github.com/swaggo/http-swagger"
)

// Dependencies holds every usecase the router layer depends on.
type Dependencies struct {
	UserUsecase          userDomain.UserUsecase
	MatchUsecase         matchDomain.MatchUsecase
	SessionUsecase       sessionDomain.SessionUsecase
	CommUsecase          commDomain.CommunicationUsecase
	PaymentUsecase       paymentDomain.PaymentUsecase
	ReviewUsecase        reviewDomain.ReviewUsecase
	AdminUsecase         adminDomain.AdminUsecase
	ContentUsecase       contentDomain.ContentUsecase
	NotificationUsecase  notifDomain.NotificationUsecase
	InsightsUsecase      insightsDomain.InsightsUsecase
	MarketplaceUsecase   marketplaceDomain.MarketplaceUsecase
	TrustUsecase         trustDomain.TrustUsecase
	EnterpriseUsecase    enterpriseDomain.EnterpriseUsecase
	AnalyticsUsecase     analyticsDomain.AnalyticsUsecase
	AssessmentUsecase    contentDomain.AssessmentUsecase
	GoalTaskUsecase      sessionDomain.GoalTaskUsecase
	AsyncTeardownUsecase sessionDomain.AsyncTeardownUsecase
	RetainerUsecase      paymentDomain.RetainerUsecase
}

type handlers struct {
	user          *userHTTP.UserHandler
	match         *matchHTTP.MatchHandler
	session       *sessionHTTP.SessionHandler
	comm          *commHTTP.CommunicationHandler
	payment       *paymentHTTP.PaymentHandler
	review        *reviewHTTP.ReviewHandler
	admin         *adminHTTP.AdminHandler
	content       *contentHTTP.ContentHandler
	notif         *notifHTTP.NotificationHandler
	insights      *insightsHTTP.InsightsHandler
	marketplace   *marketplaceHTTP.MarketplaceHandler
	trust         *trustHTTP.TrustHandler
	enterprise    *enterpriseHTTP.EnterpriseHandler
	sso           *enterpriseHTTP.SSOHandler
	scim          *enterpriseHTTP.SCIMHandler
	analytics     *analyticsHTTP.AnalyticsHandler
	assessment    *contentHTTP.AssessmentHandler
	goalTask      *sessionHTTP.GoalTaskHandler
	asyncTeardown *sessionHTTP.AsyncTeardownHandler
	retainer      *paymentHTTP.RetainerHandler
}

func newHandlers(deps *Dependencies) *handlers {
	return &handlers{
		user:          userHTTP.NewUserHandler(deps.UserUsecase),
		match:         matchHTTP.NewMatchHandler(deps.MatchUsecase),
		session:       sessionHTTP.NewSessionHandler(deps.SessionUsecase),
		comm:          commHTTP.NewCommunicationHandler(deps.CommUsecase),
		payment:       paymentHTTP.NewPaymentHandler(deps.PaymentUsecase),
		review:        reviewHTTP.NewReviewHandler(deps.ReviewUsecase),
		admin:         adminHTTP.NewAdminHandler(deps.AdminUsecase),
		content:       contentHTTP.NewContentHandler(deps.ContentUsecase),
		notif:         notifHTTP.NewNotificationHandler(deps.NotificationUsecase),
		insights:      insightsHTTP.NewInsightsHandler(deps.InsightsUsecase),
		marketplace:   marketplaceHTTP.NewMarketplaceHandler(deps.MarketplaceUsecase),
		trust:         trustHTTP.NewTrustHandler(deps.TrustUsecase),
		enterprise:    enterpriseHTTP.NewEnterpriseHandler(deps.EnterpriseUsecase),
		sso:           enterpriseHTTP.NewSSOHandler(),
		scim:          enterpriseHTTP.NewSCIMHandler(deps.EnterpriseUsecase),
		analytics:     analyticsHTTP.NewAnalyticsHandler(deps.AnalyticsUsecase),
		assessment:    contentHTTP.NewAssessmentHandler(deps.AssessmentUsecase),
		goalTask:      sessionHTTP.NewGoalTaskHandler(deps.GoalTaskUsecase),
		asyncTeardown: sessionHTTP.NewAsyncTeardownHandler(deps.AsyncTeardownUsecase),
		retainer:      paymentHTTP.NewRetainerHandler(deps.RetainerUsecase),
	}
}

// Register mounts all middleware and routes onto an existing chi.Router.
func Register(r chi.Router, deps *Dependencies, pingDB func(r *http.Request) bool) {
	registerGlobalMiddleware(r)
	registerInfraRoutes(r, pingDB)

	h := newHandlers(deps)
	authLimiter := middleware.NewAuthRateLimiter(60, 1*time.Minute)

	// SCIM 2.0 Enterprise Directory Sync (RFC 7644)
	r.Route("/scim/v2", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Use(middleware.RequireAnyRole("admin", "super_admin", "enterprise_admin"))
		r.Get("/Users", h.scim.ListUsers)
		r.Post("/Users", h.scim.CreateUser)
		r.Get("/Users/{id}", h.scim.GetUser)
		r.Delete("/Users/{id}", h.scim.DeleteUser)
	})

	// Public static uploads handler (ServeFile enforces auth for non-avatar files)
	r.Get("/uploads/{filename}", h.comm.ServeFile)

	// API v1
	r.Route("/api/v1", func(r chi.Router) {
		r.With(middleware.CacheControl(30)).Get("/config/flags", h.admin.GetPublicFeatureFlags)
		r.Get("/public/pages/{pageKey}/sections", h.admin.ListPublicPageSections)
		r.Get("/subscriptions/plans", h.admin.ListSubscriptionPlans)
		r.Post("/newsletter/subscribe", h.payment.SubscribeNewsletter)

		registerAuthAndUserRoutes(r, h, authLimiter)
		registerEnterpriseAndTrustRoutes(r, h)
		registerSessionAndCommRoutes(r, h)
		registerPaymentRoutes(r, h)
		registerContentAndNotifRoutes(r, h)
		registerAdminRoutes(r, h)
	})
}

func registerGlobalMiddleware(r chi.Router) {
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(telemetry.OtelMiddleware("promentor"))
	r.Use(proleadlogger.Middleware("promentor"))

	rawOrigins := config.Get("ALLOWED_ORIGINS", "*")
	appEnv := strings.ToLower(strings.TrimSpace(config.Get("APP_ENV", "development")))
	isProdEnv := appEnv == "production" || appEnv == "prod" || appEnv == "staging" || appEnv == "stage"
	var allowedOrigins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			allowedOrigins = append(allowedOrigins, trimmed)
		}
	}

	r.Use(cors.Handler(cors.Options{
		AllowOriginFunc: func(r *http.Request, origin string) bool {
			if origin == "" {
				return true
			}
			if !isProdEnv && (rawOrigins == "*" || rawOrigins == "") {
				return true
			}
			for _, ao := range allowedOrigins {
				if ao == "*" && !isProdEnv {
					return true
				}
				if ao == origin {
					return true
				}
				if !isProdEnv && (strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")) &&
					(strings.HasPrefix(ao, "http://localhost:") || strings.HasPrefix(ao, "http://127.0.0.1:")) {
					return true
				}
			}
			if !isProdEnv && (strings.HasPrefix(origin, "http://localhost:") || strings.HasPrefix(origin, "http://127.0.0.1:")) {
				return true
			}
			return false
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "X-API-Key", "Idempotency-Key", "X-Request-ID", "X-Correlation-ID"},
		ExposedHeaders:   []string{"Link", "X-Request-ID", "X-Correlation-ID", "X-Cache"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CorrelationID)
	r.Use(httprate.LimitByIP(100, 1*time.Minute))
	r.Use(middleware.MaintenanceMode)
	r.Use(middleware.Idempotency)
	r.Use(chiMiddleware.Compress(5))
}

func registerInfraRoutes(r chi.Router, pingDB func(r *http.Request) bool) {
	r.Get("/metrics", metrics.Handler().ServeHTTP)

	healthHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if pingDB != nil && !pingDB(r) {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(`{"status":"degraded","db":"unreachable","time":"` + time.Now().UTC().Format(time.RFC3339) + `"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","time":"` + time.Now().UTC().Format(time.RFC3339) + `"}`))
	}

	readyHandler := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		dbHealthy := pingDB == nil || pingDB(r)
		cacheHealthy := cache.Default() != nil
		if !dbHealthy || !cacheHealthy {
			w.WriteHeader(http.StatusServiceUnavailable)
			w.Write([]byte(fmt.Sprintf(`{"status":"degraded","db":%t,"cache":%t,"time":"%s"}`, dbHealthy, cacheHealthy, time.Now().UTC().Format(time.RFC3339))))
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ready","db":true,"cache":true,"time":"` + time.Now().UTC().Format(time.RFC3339) + `"}`))
	}

	r.Get("/healthz", healthHandler)
	r.Get("/health", healthHandler)
	r.Get("/ready", readyHandler)
	r.Get("/live", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","time":"` + time.Now().UTC().Format(time.RFC3339) + `"}`))
	})

	r.Get("/manifest.json", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/manifest+json")
		w.Write([]byte(`{
			"name": "ProMentor Platform",
			"short_name": "ProMentor",
			"start_url": "/",
			"display": "standalone",
			"background_color": "#ffffff",
			"theme_color": "#4f46e5",
			"icons": [
				{"src": "/icon-192.png", "sizes": "192x192", "type": "image/png"},
				{"src": "/icon-512.png", "sizes": "512x512", "type": "image/png"}
			]
		}`))
	})

	if config.Get("APP_ENV", "development") != "production" || config.Get("ENABLE_SWAGGER", "false") == "true" {
		r.Get("/swagger/*", httpSwagger.Handler(
			httpSwagger.URL("/swagger/doc.json"),
		))
		r.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/swagger/index.html", http.StatusMovedPermanently)
		})
		r.Get("/api/docs", func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, "/swagger/index.html", http.StatusMovedPermanently)
		})
	}
}

// Setup builds and returns a fully configured http.Handler router.
func Setup(deps *Dependencies) http.Handler {
	r := chi.NewRouter()
	Register(r, deps, nil)
	return r
}
