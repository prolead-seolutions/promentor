// Package routes registers every HTTP route for the ProMentor application.
// All route definitions live here; individual handlers stay in their domain packages.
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
	devHTTP "promentor/internal/developer/delivery/http"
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
	ws "promentor/internal/communication/delivery/ws"

	adminDomain "promentor/internal/admin/domain"
	analyticsDomain "promentor/internal/analytics/domain"
	commDomain "promentor/internal/communication/domain"
	contentDomain "promentor/internal/content/domain"
	devDomain "promentor/internal/developer/domain"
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
	"promentor/pkg/proleadlogger"
	"promentor/pkg/metrics"
	"promentor/pkg/middleware"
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
	DeveloperUsecase     devDomain.DeveloperUsecase
	AssessmentUsecase    contentDomain.AssessmentUsecase
	GoalTaskUsecase      sessionDomain.GoalTaskUsecase
	AsyncTeardownUsecase sessionDomain.AsyncTeardownUsecase
	RetainerUsecase      paymentDomain.RetainerUsecase
}

// Register mounts all middleware and routes onto an existing chi.Router.
func Register(r chi.Router, deps *Dependencies, pingDB func(r *http.Request) bool) {
	// ── Global Middleware ────────────────────────────────────────────────────
	r.Use(chiMiddleware.RequestID)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(telemetry.OtelMiddleware("promentor"))
	r.Use(proleadlogger.Middleware("promentor"))

	// Global Rate Limiting: 100 requests / minute per IP
	r.Use(httprate.LimitByIP(100, 1*time.Minute))

	// CORS configuration
	rawOrigins := config.Get("ALLOWED_ORIGINS", "*")
	appEnv := strings.ToLower(strings.TrimSpace(config.Get("APP_ENV", "development")))
	isProdEnv := appEnv == "production" || appEnv == "prod" || appEnv == "staging"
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

	// Modern HTTP Security & Correlation Headers
	r.Use(middleware.SecurityHeaders)
	r.Use(middleware.CorrelationID)

	// Enforce platform maintenance mode on non-admin traffic
	r.Use(middleware.MaintenanceMode)

	// Idempotency guarantee for mutating requests carrying Idempotency-Key
	r.Use(middleware.Idempotency)

	// Gzip compression for all JSON responses (reduces bandwidth 60-80%)
	r.Use(chiMiddleware.Compress(5))

	// ── Metrics ──────────────────────────────────────────────────────────────
	r.Get("/metrics", metrics.Handler().ServeHTTP)

	// ── Health, Liveness & Readiness Checks ─────────────────────────────────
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

	// ── PWA Manifest ─────────────────────────────────────────────────────────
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

	// ── API Documentation (Swagger UI) ───────────────────────────────────────
	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"), // Points to the generated doc.json
	))
	r.Get("/swagger", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/index.html", http.StatusMovedPermanently)
	})
	r.Get("/api/docs", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/swagger/index.html", http.StatusMovedPermanently)
	})

	// ── Handlers ─────────────────────────────────────────────────────────────
	userH := userHTTP.NewUserHandler(deps.UserUsecase)
	matchH := matchHTTP.NewMatchHandler(deps.MatchUsecase)
	sessionH := sessionHTTP.NewSessionHandler(deps.SessionUsecase)
	commH := commHTTP.NewCommunicationHandler(deps.CommUsecase)
	paymentH := paymentHTTP.NewPaymentHandler(deps.PaymentUsecase)
	reviewH := reviewHTTP.NewReviewHandler(deps.ReviewUsecase)
	adminH := adminHTTP.NewAdminHandler(deps.AdminUsecase)
	contentH := contentHTTP.NewContentHandler(deps.ContentUsecase)
	notifH := notifHTTP.NewNotificationHandler(deps.NotificationUsecase)
	insightsH := insightsHTTP.NewInsightsHandler(deps.InsightsUsecase)
	marketplaceH := marketplaceHTTP.NewMarketplaceHandler(deps.MarketplaceUsecase)
	trustH := trustHTTP.NewTrustHandler(deps.TrustUsecase)
	enterpriseH := enterpriseHTTP.NewEnterpriseHandler(deps.EnterpriseUsecase)
	ssoH := enterpriseHTTP.NewSSOHandler()
	scimH := enterpriseHTTP.NewSCIMHandler(deps.EnterpriseUsecase)
	analyticsH := analyticsHTTP.NewAnalyticsHandler(deps.AnalyticsUsecase)
	devH := devHTTP.NewDeveloperHandler(deps.DeveloperUsecase)
	assessmentH := contentHTTP.NewAssessmentHandler(deps.AssessmentUsecase)
	goalTaskH := sessionHTTP.NewGoalTaskHandler(deps.GoalTaskUsecase)
	asyncTeardownH := sessionHTTP.NewAsyncTeardownHandler(deps.AsyncTeardownUsecase)
	retainerH := paymentHTTP.NewRetainerHandler(deps.RetainerUsecase)

	// ── SCIM 2.0 Enterprise Directory Sync (RFC 7644) ────────────────────────
	r.Route("/scim/v2", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Use(middleware.RequireAnyRole("admin", "super_admin", "enterprise_admin"))
		r.Get("/Users", scimH.ListUsers)
		r.Post("/Users", scimH.CreateUser)
		r.Get("/Users/{id}", scimH.GetUser)
		r.Delete("/Users/{id}", scimH.DeleteUser)
	})

	// Auth rate limiter for brute-force protection
	authLimiter := middleware.NewAuthRateLimiter(60, 1*time.Minute)

	// Public static uploads handler
	r.Get("/uploads/{filename}", commH.ServeFile)

	// ── API v1 ───────────────────────────────────────────────────────────────
	r.Route("/api/v1", func(r chi.Router) {
		// Optional API Key Auth support across API v1
		if deps.DeveloperUsecase != nil {
			r.Use(middleware.APIKeyAuthMiddleware(deps.DeveloperUsecase))
		}

		// ── Public Platform Config & Feature Flags ───────────────────────────
		r.With(middleware.CacheControl(30)).Get("/config/flags", adminH.GetPublicFeatureFlags)
		r.With(middleware.CacheControl(30)).Get("/public/pages/{pageKey}/sections", adminH.ListPublicPageSections)

		// ── SCIM 2.0 Enterprise Directory Sync ───────────────────────────────
		r.Route("/scim/v2", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Use(middleware.RequireAnyRole("admin", "super_admin", "enterprise_admin"))
			r.Get("/Users", scimH.ListUsers)
			r.Post("/Users", scimH.CreateUser)
			r.Get("/Users/{id}", scimH.GetUser)
			r.Patch("/Users/{id}", scimH.PatchUser)
			r.Delete("/Users/{id}", scimH.DeleteUser)
			r.Get("/ServiceProviderConfig", scimH.GetServiceProviderConfig)
			r.Get("/Schemas", scimH.GetSchemas)
		})

		// ── Auth ─────────────────────────────────────────────────────────────
		r.Route("/auth", func(r chi.Router) {
			r.Group(func(r chi.Router) {
				r.Use(authLimiter.Limit)
				r.Post("/register", userH.Register)
				r.Post("/login", userH.Login)
				r.Post("/refresh", userH.RefreshToken)
				r.Post("/forgot-password", userH.ForgotPassword)
				r.Post("/reset-password", userH.ResetPassword)
				r.Post("/verify-email", userH.VerifyEmail)
				r.Post("/resend-verification", userH.ResendVerification)
				r.Post("/sso", ssoH.HandleSSO)
				r.Get("/oauth/{provider}", userH.InitiateOAuth)
				r.Get("/oauth/{provider}/callback", userH.OAuthCallback)
				r.Get("/oauth/{provider}/config", userH.GetOAuthConfig)
				r.Post("/oauth/{provider}", userH.OAuthLogin)
				r.Post("/oauth/exchange", userH.ExchangeOAuthCode)
				r.Post("/passkey/login-challenge", userH.GeneratePasskeyLoginOptions)
				r.Post("/passkey/login", userH.VerifyPasskeyLogin)
			})

			// Authenticated auth routes
			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				r.Post("/logout", userH.Logout)
				r.Post("/switch-role", userH.SwitchRole)
				r.Post("/change-password", userH.ChangePassword)
				r.Post("/mfa/setup", userH.SetupMFA)
				r.With(authLimiter.Limit).Post("/mfa/verify", userH.VerifyMFA)
				r.Post("/passkey/register-challenge", userH.GeneratePasskeyRegisterOptions)
				r.Post("/passkey/register", userH.VerifyPasskeyRegistration)
				r.Post("/send-verification", userH.SendEmailVerification)
				r.Delete("/me", userH.DeleteAccount)
			})

		})

		// ── Users & Profiles ─────────────────────────────────────────────────
		r.Route("/users", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Get("/me", userH.GetMe)
			r.Get("/me/permissions", userH.GetMyPermissions)
			r.Get("/me/profile", userH.GetProfile)
			r.Put("/me/profile", userH.UpdateProfile)
			r.Patch("/me/avatar", userH.UploadAvatar)
			r.Post("/me/avatar", userH.UploadAvatar)
			r.Patch("/me/settings", userH.UpdateSettings)
			r.Patch("/me/preferences", userH.UpdateUIPreferences)
			r.Get("/me/onboarding", userH.GetOnboardingChecklist)
			r.Patch("/me/onboarding/{step}", userH.CompleteOnboardingStep)
			r.Get("/me/activity", userH.GetUserActivity)

			// Mentor Application
			r.Post("/me/apply-mentor", userH.ApplyMentor)
			r.Get("/me/application", userH.GetMyApplication)

			// Skill Endorsements (mentee-only: only mentees can endorse a mentor's skills)
			r.With(middleware.RequirePermission(middleware.Perm_Match_Endorse)).Post("/mentors/{mentorID}/endorse", userH.EndorseSkill)

			// ── Gamification: Streaks & Achievements ─────────────────────────
			r.Get("/me/streak", userH.GetStreak)
			r.Post("/me/streak/check-in", userH.RecordDailyCheckIn)
			r.Get("/me/achievements", userH.GetAchievements)

			// ── GDPR Archive Vault ────────────────────────────────────────────
			r.Get("/me/export-archive", userH.ExportUserArchive)
		})

		// ── Matching & Search ────────────────────────────────────────────────
		r.Route("/match", func(r chi.Router) {
			r.Use(middleware.OptionalAuth)
			// Fix #10: 60s public cache for read-heavy mentor search and badge list.
			r.With(middleware.CacheControl(60)).Get("/mentors", matchH.SearchMentors)
			r.Get("/mentors/{id}/calendar", matchH.GetMentorCalendar)
			r.With(middleware.CacheControl(120)).Get("/mentors/{id}/badges", matchH.GetMentorBadges)
			r.Get("/mentors/{id}/relationship", matchH.GetRelationship)
			r.With(middleware.CacheControl(300)).Get("/badges", matchH.ListBadges)
			r.Post("/guided-search", matchH.GuidedGoalSearch)

			// Skill trees & study circles aliases under /match
			r.Get("/skill-trees", matchH.ListSkillTrees)
			r.Get("/skill-trees/{id}", matchH.GetSkillTree)
			r.Get("/study-circles", matchH.ListStudyCircles)

			// Authenticated match interactions
			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				r.Patch("/skill-trees/{id}/nodes/{nodeID}", matchH.UpdateNodeProgress)
				r.Post("/skill-trees/{id}/nodes/{nodeID}", matchH.UpdateNodeProgress)
				r.Post("/study-circles/{id}/join", matchH.JoinStudyCircle)
				r.Post("/study-circles/{id}/leave", matchH.LeaveStudyCircle)
				r.Delete("/study-circles/{id}/leave", matchH.LeaveStudyCircle)

				// Favorites: all authenticated roles
				r.With(middleware.RequirePermission(middleware.Perm_Match_Favorite)).Post("/mentors/{id}/favorite", matchH.AddFavorite)
				r.With(middleware.RequirePermission(middleware.Perm_Match_Favorite)).Delete("/mentors/{id}/favorite", matchH.RemoveFavorite)
				r.With(middleware.RequirePermission(middleware.Perm_Match_Favorite)).Get("/favorites", matchH.GetFavorites)
				// Badge award: admin-only
				r.With(middleware.RequirePermission(middleware.Perm_Match_AwardBadge)).Post("/badges/{mentorID}/award", matchH.AwardBadge)
			})
		})

		// ── Local Vector AI Insights ─────────────────────────────────────────
		r.Route("/insights", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Get("/fit-score/{mentorID}", insightsH.ComputeFitScore)
			r.Get("/profile-gaps", insightsH.GetProfileGaps)
			r.Get("/similar-sessions/{sessionID}", insightsH.GetSimilarSessions)
			r.Get("/feed", insightsH.GetPersonalisedFeed)
			r.Get("/goal-estimate/{mentorID}", insightsH.GetGoalEstimate)
			r.Get("/session/{sessionID}/tags", insightsH.GetAutoTags)
			r.Get("/session/{sessionID}/sentiment", insightsH.GetSentimentDensity)
		})

		// ── Marketplace Growth ───────────────────────────────────────────────
		r.Route("/marketplace", func(r chi.Router) {
			// Fix #10: 120s public cache for spotlight and mentor packages.
			r.With(middleware.CacheControl(120)).Get("/spotlight", marketplaceH.GetSpotlight)
			r.With(middleware.CacheControl(60)).Get("/packages/{mentorID}", marketplaceH.GetMentorPackages)
			r.Get("/waitlist/{mentorID}", marketplaceH.GetWaitlist)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				// Create package: mentor or admin only
				r.With(middleware.RequirePermission(middleware.Perm_Marketplace_CreatePackage)).Post("/packages", marketplaceH.CreatePackage)
				// Buy package: mentee or admin only
				r.With(middleware.RequirePermission(middleware.Perm_Marketplace_BuyPackage)).Post("/packages/{id}/buy", marketplaceH.BuyPackage)
				r.Get("/credits", marketplaceH.GetUserCredits)
				// Waitlist: mentee or admin
				r.With(middleware.RequirePermission(middleware.Perm_Marketplace_Waitlist)).Post("/waitlist/{mentorID}", marketplaceH.JoinWaitlist)
				r.With(middleware.RequirePermission(middleware.Perm_Marketplace_Waitlist)).Delete("/waitlist/{mentorID}", marketplaceH.LeaveWaitlist)
			})
		})

		// ── Trust & Safety ───────────────────────────────────────────────────
		r.Route("/identity", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			// ID verification: all roles can submit and view their own status
			r.With(middleware.RequirePermission(middleware.Perm_Trust_SubmitID)).Post("/verify", trustH.SubmitIDVerification)
			r.With(middleware.RequirePermission(middleware.Perm_Trust_SubmitID)).Get("/status", trustH.GetIDVerificationStatus)
		})

		r.Route("/disputes", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			// Disputes: all roles can open and view their own disputes
			r.With(middleware.RequirePermission(middleware.Perm_Trust_OpenDispute)).Post("/", trustH.OpenDispute)
			r.With(middleware.RequirePermission(middleware.Perm_Trust_OpenDispute)).Get("/", trustH.ListMyDisputes)
			r.With(middleware.RequirePermission(middleware.Perm_Trust_OpenDispute)).Get("/{id}", trustH.GetDispute)
			// Resolving disputes is strictly restricted to authorized admin/support/compliance roles
			r.With(middleware.RequireAnyRole("admin", "super_admin", "support_agent", "compliance_officer")).Patch("/{id}", trustH.ResolveDispute)
		})

		r.Route("/reports", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.With(middleware.RequirePermission(middleware.Perm_Trust_CreateReport)).Post("/", trustH.CreateReport)
		})

		// ── Enterprise / B2B ─────────────────────────────────────────────────
		r.Route("/organisations", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			// Create/manage org: mentor or admin (not mentee)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Post("/", enterpriseH.CreateOrganisation)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}", enterpriseH.GetOrganisation)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Post("/{id}/members", enterpriseH.AddMember)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/members", enterpriseH.GetMembers)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/dashboard", enterpriseH.GetDashboard)

			// ── Enterprise Stipend Wallets & Skill Matrix ─────────────────────
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Post("/{id}/stipends", enterpriseH.AllocateStipend)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/stipends", enterpriseH.GetOrgStipends)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/skill-matrix", enterpriseH.GetOrgSkillMatrix)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/skill-gap-matrix", enterpriseH.GetSkillGapMatrix)
		})

		// ── Structured Cohort Programs ────────────────────────────────────────
		r.Route("/cohorts", func(r chi.Router) {
			r.Get("/", enterpriseH.ListCohortPrograms)
			r.With(middleware.AuthRequired).Post("/", enterpriseH.CreateCohortProgram)
			r.With(middleware.AuthRequired).Post("/{id}/enroll", enterpriseH.EnrollInCohort)
		})

		r.Route("/learning-paths", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			// Create path: mentor or admin only
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Post("/", enterpriseH.CreateLearningPath)
			// View & enrol: all authenticated roles
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_Enrol)).Get("/{id}", enterpriseH.GetLearningPath)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_Enrol)).Post("/{id}/enrol", enterpriseH.EnrolLearningPath)
			r.With(middleware.RequirePermission(middleware.Perm_Enterprise_Enrol)).Get("/{id}/progress", enterpriseH.GetLearningPathProgress)
		})

		// ── Analytics ────────────────────────────────────────────────────────
		r.Route("/analytics", func(r chi.Router) {
			r.Post("/funnel/event", analyticsH.RecordFunnelEvent)
			r.Get("/content/{id}", analyticsH.GetContentAnalytics)
			r.Post("/content/{id}/view", analyticsH.RecordContentView)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				// Analytics dashboards: mentor or admin only (not raw mentee)
				r.With(middleware.RequirePermission(middleware.Perm_Analytics_View)).Get("/growth", analyticsH.GetUserGrowth)
				r.With(middleware.RequirePermission(middleware.Perm_Analytics_View)).Get("/funnel", analyticsH.GetFunnelMetrics)
				r.With(middleware.RequirePermission(middleware.Perm_Analytics_View)).Get("/platform", analyticsH.GetPlatformHealth)
			})
		})

		// ── Developer Platform ───────────────────────────────────────────────
		r.Route("/webhooks", func(r chi.Router) {
			// ProLead Meet automated webhook callback (HMAC-SHA256 signature verified)
			r.Post("/prolead-meet", commH.HandleProLeadWebhook)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				// Webhooks: mentor or admin only (mentees cannot register platform webhooks)
				r.With(middleware.RequirePermission(middleware.Perm_Dev_ManageWebhooks)).Post("/", devH.RegisterWebhook)
				r.With(middleware.RequirePermission(middleware.Perm_Dev_ManageWebhooks)).Get("/", devH.ListWebhooks)
				r.With(middleware.RequirePermission(middleware.Perm_Dev_ManageWebhooks)).Delete("/{id}", devH.DeleteWebhook)
				r.With(middleware.RequirePermission(middleware.Perm_Dev_ManageWebhooks)).Get("/{id}/deliveries", devH.ListDeliveries)
				r.With(middleware.RequirePermission(middleware.Perm_Dev_ManageWebhooks)).Post("/{id}/test", devH.TestWebhook)
			})
		})

		r.Route("/api-keys", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			// API Keys: mentor or admin only
			r.With(middleware.RequirePermission(middleware.Perm_Dev_ManageAPIKeys)).Post("/", devH.CreateAPIKey)
			r.With(middleware.RequirePermission(middleware.Perm_Dev_ManageAPIKeys)).Get("/", devH.ListAPIKeys)
			r.With(middleware.RequirePermission(middleware.Perm_Dev_ManageAPIKeys)).Delete("/{id}", devH.DeleteAPIKey)
		})

		// ── Sessions & Scheduling ────────────────────────────────────────────
		r.Route("/sessions", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			// Book session: mentee or admin only
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_Book)).Post("/", sessionH.BookSession)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_Book)).Post("/recurring", sessionH.BookRecurringSeries)
			// View own sessions: all roles
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/my", sessionH.GetUserSessions)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}", sessionH.GetSessionByID)
			// Manage sessions: all roles (mentor & mentee can cancel/reschedule)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Patch("/{id}/status", sessionH.UpdateSessionStatus)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/reschedule", sessionH.RescheduleSession)
			r.Get("/{id}/video-duration", commH.GetVideoCallDuration)
			r.Get("/calendar/feed.ics", sessionH.GetCalendarFeed)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/calendar.ics", sessionH.GetCalendarICS)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/calendar/invite", sessionH.GetCalendarInviteLinks)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/recording", sessionH.GetSessionRecording)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/calendar/sync", sessionH.GetCalendarSyncSettings)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Put("/calendar/sync", sessionH.UpdateCalendarSyncSettings)

			// Context-Aware AI Copilot Chat (Mentee grounded roadmap & Kanban)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Post("/ai-copilot/chat", sessionH.HandleAICopilotChat)

			// Session Attendance & Automated No-Show Resolution
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Post("/{id}/attendance", sessionH.RecordSessionAttendance)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Post("/{id}/no-show", sessionH.ResolveNoShow)

			// Group Sessions: mentee or admin can join
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_JoinGroup)).Post("/{id}/join", sessionH.JoinGroupSession)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/participants", sessionH.GetSessionParticipants)

			// Prework, Goals, Notes & Vector Insights: all session participants
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/prework", sessionH.SavePrework)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/prework", sessionH.GetPrework)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/goals", sessionH.SetGoals)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/goals", sessionH.GetGoals)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/goals/{goalID}/score", sessionH.ScoreGoal)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/notes", sessionH.SaveNote)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Put("/{id}/notes", sessionH.SaveNote)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/notes", sessionH.GetNotes)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/notes/search", sessionH.SearchSessionNotes)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/notes/search", sessionH.SearchSessionNotes)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/key-moments", sessionH.GetSessionKeyMoments)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/moments", sessionH.GetSessionKeyMoments)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/summary.pdf", sessionH.GetSessionSummaryPDF)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Post("/{id}/ai-summary", sessionH.GenerateAISummary)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/ai-summary/convert-goals", sessionH.ConvertAISummaryToGoals)

			// Quick Feedback: all session participants
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/quick-feedback", sessionH.SubmitQuickFeedback)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/quick-feedback", sessionH.GetQuickFeedback)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/feedback", sessionH.SubmitQuickFeedback)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/feedback", sessionH.GetQuickFeedback)

			// Recording Consent: all session participants
			r.With(middleware.RequirePermission(middleware.Perm_Trust_SetConsent)).Post("/{id}/recording-consent", trustH.SetRecordingConsent)
			r.With(middleware.RequirePermission(middleware.Perm_Trust_SetConsent)).Get("/{id}/recording-consent", trustH.GetRecordingConsent)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/recording", sessionH.AttachRecording)

			// Mentor Availability & Policy
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Post("/availability", sessionH.SetAvailability)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Put("/availability", sessionH.SetAvailability)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Post("/availability/weekly", sessionH.SetWeeklyAvailability)
			r.Get("/availability", sessionH.GetAvailability)
			r.Get("/availability/full", sessionH.GetFullAvailability)
			r.Get("/availability/overrides", sessionH.GetAvailabilityOverrides)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Post("/availability/overrides", sessionH.AddAvailabilityOverride)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetAvail), middleware.RequireMentorApproved).Delete("/availability/overrides/{id}", sessionH.DeleteAvailabilityOverride)
			r.Get("/mentors/{mentorID}/availability", sessionH.GetAvailability)
			r.Get("/mentors/{mentorID}/availability/overrides", sessionH.GetAvailabilityOverrides)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_SetPolicy), middleware.RequireMentorApproved).Post("/cancellation-policy", sessionH.SetCancellationPolicy)
			r.Get("/cancellation-policy/{mentorID}", sessionH.GetCancellationPolicy)
			r.Get("/mentors/{mentorID}/cancellation-policy", sessionH.GetCancellationPolicy)

			// ── In-Session Collaboration: Agendas & Shared Workspace ──────────
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/agenda", sessionH.SaveAgenda)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/agenda", sessionH.GetAgenda)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Patch("/{id}/agenda/{itemID}/complete", sessionH.CompleteAgendaItem)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Patch("/{id}/agenda/items/{itemID}", sessionH.CompleteAgendaItem)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Put("/{id}/workspace", sessionH.SaveWorkspace)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/workspace", sessionH.GetWorkspace)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/workspace/run", sessionH.ExecuteCodeInWorkspace)

			// ── Real-Time Workspace & WebRTC Signaling ────────────────────────
			r.Get("/{id}/ws/workspace", ws.ServeWorkspaceWS)
			r.Get("/{id}/ws/signal", ws.ServeSignalingWS)
			// ── Co-Mentoring Revenue Splits ──────────────────────────────────
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/co-mentor", retainerH.SetCoMentorSplit)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/co-mentor", retainerH.GetCoMentorSplit)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Put("/{id}/co-mentors", retainerH.SetCoMentorSplit)
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ViewOwn)).Get("/{id}/co-mentors", retainerH.GetCoMentorSplit)

			// ── Session Completion & Direct Payment ───────────────────────────
			r.With(middleware.RequirePermission(middleware.Perm_Sessions_ManageOwn)).Post("/{id}/complete", sessionH.CompleteSession)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/{id}/pay", paymentH.ProcessSessionPayment)
		})

		// ── Mentor Scheduling & Profile Settings ──────────────────────────────
		r.Route("/mentor", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Get("/availability", sessionH.GetAvailability)
			r.Get("/availability/full", sessionH.GetFullAvailability)
			r.With(middleware.RequireMentorApproved).Post("/availability", sessionH.SetAvailability)
			r.With(middleware.RequireMentorApproved).Put("/availability", sessionH.SetAvailability)
			r.With(middleware.RequireMentorApproved).Post("/availability/weekly", sessionH.SetWeeklyAvailability)
			r.Get("/availability/overrides", sessionH.GetAvailabilityOverrides)
			r.With(middleware.RequireMentorApproved).Post("/availability/overrides", sessionH.AddAvailabilityOverride)
			r.With(middleware.RequireMentorApproved).Delete("/availability/overrides/{id}", sessionH.DeleteAvailabilityOverride)
			r.Get("/cancellation-policy", sessionH.GetCancellationPolicy)
			r.With(middleware.RequireMentorApproved).Post("/cancellation-policy", sessionH.SetCancellationPolicy)
			r.With(middleware.RequireMentorApproved).Put("/cancellation-policy", sessionH.SetCancellationPolicy)
		})

		// ── Communication & Messaging ────────────────────────────────────────
		r.Route("/messages", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Get("/{peerID}", commH.GetHistory)
			r.Get("/{peerID}/search", commH.SearchHistory)
			r.Get("/history", commH.GetHistory)
			r.Post("/", commH.SendMessage)
			r.Post("/{peerID}/read", commH.MarkAsRead)
			r.Patch("/read", commH.MarkAsRead)
			r.Post("/reactions/{messageID}", commH.AddReaction)
			r.Delete("/reactions/{messageID}/{emoji}", commH.RemoveReaction)
			r.Post("/reactions", commH.AddReaction)
			r.Delete("/reactions", commH.RemoveReaction)
			r.Get("/ws", commH.ServeWS)
			r.Post("/attachment", commH.UploadAttachment)
			r.Post("/attachments", commH.UploadAttachment)
			r.Get("/attachment/{filename}", commH.ServeFile)
		})

		// ── Public File Serving ──────────────────────────────────────────────
		r.Get("/uploads/{filename}", commH.ServeFile)

		// ── Video Rooms ──────────────────────────────────────────────────────
		r.Route("/video", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Get("/room/{sessionID}", commH.GenerateVideoRoom)
			r.Get("/room/{sessionID}/duration", commH.GetVideoCallDuration)
			r.Get("/room/{sessionID}/metrics", commH.GetVideoCallDuration)
		})

		// ── Payments & Monetization ──────────────────────────────────────────
		r.Route("/payments", func(r chi.Router) {
			// Webhook: public (Stripe signs the payload)
			r.Post("/webhook", paymentH.Webhook)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				// Make payment: mentee or admin
				r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/", paymentH.ProcessPayment)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/checkout", paymentH.ProcessPayment)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/checkout-session", paymentH.CreateCheckoutSession)
				// View own payments: all roles
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/my", paymentH.GetUserPayments)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/history", paymentH.GetUserPayments)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/{id}", paymentH.GetPayment)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/{id}/invoice.pdf", paymentH.DownloadInvoicePDF)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/{id}/reimbursement-packet", paymentH.GenerateEmployerReimbursementPacket)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/invoices/{id}", paymentH.GetInvoice)
				// Escrow: all roles (release/refund own session)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/escrow/{sessionID}/release", paymentH.ReleaseEscrow)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/escrow/{sessionID}/refund", paymentH.RefundEscrow)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/convert", paymentH.ConvertCurrency)

				// Mentee expenditure view: mentee or admin
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewSpend)).Get("/mentee/expenditure", paymentH.GetMenteeExpenditure)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewSpend)).Get("/dashboard/mentee", paymentH.GetMenteeDashboard)
				// Mentor earnings view: mentor or admin
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewEarnings)).Get("/mentor/earnings", paymentH.GetMentorEarnings)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewEarnings)).Get("/mentor/analytics", paymentH.GetMentorAnalytics)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewEarnings)).Get("/dashboard/mentor", paymentH.GetMentorDashboard)
				// Payout request & Stripe Connect: mentor or admin
				r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Post("/mentor/payout", paymentH.RequestPayout)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Get("/mentor/payouts", paymentH.GetPayouts)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Post("/mentor/connect/onboard", paymentH.OnboardStripeConnect)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Get("/mentor/connect/status", paymentH.GetConnectStatus)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Get("/mentor/connect/dashboard", paymentH.GetConnectDashboard)

				// Zero-card storage: SetupIntent and PaymentMethods directly via Stripe
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/setup-intent", paymentH.CreateSetupIntent)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/payment-methods", paymentH.ListPaymentMethods)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Delete("/payment-methods/{id}", paymentH.DeletePaymentMethod)

				// Subscriptions: mentee or admin
				r.With(middleware.RequirePermission(middleware.Perm_Payments_Subscribe)).Post("/subscriptions", paymentH.Subscribe)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_Subscribe)).Get("/subscriptions/me", paymentH.GetSubscription)

				// Coupons: create = mentor/admin; validate = all
				r.With(middleware.RequirePermission(middleware.Perm_Payments_CreateCoupon)).Post("/coupons", paymentH.CreateCoupon)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/coupons/validate", paymentH.ValidateCoupon)

				// Gifting: mentee or admin
				r.With(middleware.RequirePermission(middleware.Perm_Payments_GiftSession)).Post("/gift", paymentH.GiftSession)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_GiftSession)).Post("/gift/redeem", paymentH.RedeemGift)

				// Referrals: all roles
				r.With(middleware.RequirePermission(middleware.Perm_Payments_Referral)).Get("/referral/me", paymentH.GetReferralInfo)
				r.With(middleware.RequirePermission(middleware.Perm_Payments_Referral)).Post("/referral/apply", paymentH.ApplyReferral)
			})
		})

		// ── Creator Monetization: Membership Tiers & Surge Pricing ───────────
		r.Route("/mentors", func(r chi.Router) {
			// Public tier listing
			r.Get("/{id}/membership-tiers", paymentH.GetMembershipTiers)
			r.Get("/{id}/surge-pricing", paymentH.GetSurgeRules)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				// Mentor configures their own tiers & surge rules
				r.Post("/{id}/membership-tiers", paymentH.CreateMembershipTier)
				r.Post("/{id}/surge-pricing", paymentH.SaveSurgeRule)
				// Mentee subscribes to a tier
				r.Post("/membership-tiers/{tierID}/subscribe", paymentH.SubscribeToTier)
				r.Get("/memberships/me", paymentH.GetTierSubscriptions)
			})
		})

		// ── Milestone Escrow Contracts ───────────────────────────────────────
		r.Route("/contracts", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/", paymentH.CreateContract)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/", paymentH.ListContracts)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/{id}", paymentH.GetContract)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/milestones/{id}/submit", paymentH.SubmitMilestoneProof)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/milestones/{id}/release", paymentH.ReleaseMilestone)
		})


		// ── Gamified Skill Trees ─────────────────────────────────────────────
		r.Route("/skill-trees", func(r chi.Router) {
			r.Get("/", matchH.ListSkillTrees)
			r.Get("/{id}", matchH.GetSkillTree)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				// Admin/mentor creates trees
				r.With(middleware.RequireAnyRole("admin", "mentor")).Post("/", matchH.CreateSkillTree)
				// Any authenticated user marks node progress
				r.Post("/{id}/nodes/{nodeID}/progress", matchH.UpdateNodeProgress)
			})
		})

		// ── Peer Study Circles ───────────────────────────────────────────────
		r.Route("/study-circles", func(r chi.Router) {
			r.Get("/", matchH.ListStudyCircles)
			r.Get("/{id}/members", matchH.GetCircleMembers)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				r.Post("/", matchH.CreateStudyCircle)
				r.Post("/{id}/join", matchH.JoinStudyCircle)
				r.Post("/{id}/leave", matchH.LeaveStudyCircle)
				r.Delete("/{id}/leave", matchH.LeaveStudyCircle)
			})
		})

		// ── Reviews & Ratings ────────────────────────────────────────────────
		r.Route("/reviews", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			// Submit review: mentee or admin only (mentors cannot review themselves)
			r.With(middleware.RequirePermission(middleware.Perm_Reviews_Submit)).Post("/", reviewH.SubmitReview)
			// View reviews: all authenticated roles
			r.Get("/user/{userID}", reviewH.GetUserReviews)
			r.Get("/session/{sessionID}", reviewH.GetSessionReview)
			// Reply to review: mentor or admin only
			r.With(middleware.RequirePermission(middleware.Perm_Reviews_Reply)).Post("/{id}/reply", reviewH.Reply)
			r.Get("/{id}/suggest-templates", reviewH.SuggestTemplates)
			// Flag review: all roles
			r.With(middleware.RequirePermission(middleware.Perm_Reviews_Flag)).Post("/{id}/flag", reviewH.FlagReview)
		})

		// ── Content, Series, Bookmarks, Likes & Q&A ──────────────────────────
		r.Route("/content", func(r chi.Router) {
			// Public reads – no auth required
			r.Get("/", contentH.BrowseContent)
			r.Get("/trending", contentH.GetTrending)
			r.Get("/series", contentH.ListSeries)
			r.Get("/series/{id}", contentH.GetSeries)
			r.Get("/questions", contentH.ListQuestions)
			r.Get("/questions/{id}", contentH.GetQuestion)
			r.Get("/{id}", contentH.GetContent)
			r.Get("/{id}/comments", contentH.GetComments)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				// Publish/edit/delete content: mentor or admin only
				r.With(middleware.RequirePermission(middleware.Perm_Content_Publish)).Post("/", contentH.PublishContent)
				r.With(middleware.RequirePermission(middleware.Perm_Content_EditOwn)).Put("/{id}", contentH.UpdateContent)
				r.With(middleware.RequirePermission(middleware.Perm_Content_DeleteOwn)).Delete("/{id}", contentH.DeleteContent)
				// Comments & flags: all authenticated roles
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/{id}/comments", contentH.AddComment)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Delete("/{id}/comments/{commentID}", contentH.DeleteComment)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/{id}/flag", contentH.FlagContent)

				// Masterclass / Course Enrollments & Progress
				r.Post("/{id}/enroll", contentH.EnrollContent)
				r.Post("/{id}/lessons/{lessonID}/complete", contentH.CompleteLesson)

				// Series: mentor or admin only
				r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Get("/series/mine", contentH.ListMySeries)
				r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Post("/series", contentH.CreateSeries)
				r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Put("/series/{id}", contentH.UpdateSeries)
				r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Delete("/series/{id}", contentH.DeleteSeries)
				r.With(middleware.RequirePermission(middleware.Perm_Content_CreateSeries)).Post("/series/{id}/items", contentH.AddSeriesItem)

				// Bookmarks & Likes: all authenticated roles
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Get("/bookmarks", contentH.GetBookmarks)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Get("/bookmarks/me", contentH.GetBookmarks)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/{id}/bookmark", contentH.BookmarkContent)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Delete("/{id}/bookmark", contentH.UnbookmarkContent)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/{id}/like", contentH.LikeContent)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Delete("/{id}/like", contentH.UnlikeContent)

				// Q&A: all authenticated roles
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/questions", contentH.AskQuestion)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/questions/{id}/answers", contentH.AnswerQuestion)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Patch("/questions/{id}/answers/{answerID}/accept", contentH.AcceptAnswer)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Interact)).Post("/questions/{id}/answers/{answerID}/accept", contentH.AcceptAnswer)

				// Assessments under content
				r.Route("/assessments", func(r chi.Router) {
					r.Get("/", assessmentH.ListAssessments)
					r.Get("/{id}", assessmentH.GetAssessment)
					r.Post("/{id}/submit", assessmentH.SubmitAttempt)
					r.Get("/history", assessmentH.ListMyAttempts)
					r.Get("/my-attempts", assessmentH.ListMyAttempts)
				})
			})
		})

		// ── Skill Assessments & Benchmark Quizzes ────────────────────────────
		r.Route("/assessments", func(r chi.Router) {
			r.Get("/", assessmentH.ListAssessments)
			r.Get("/{id}", assessmentH.GetAssessment)

			r.Group(func(r chi.Router) {
				r.Use(middleware.AuthRequired)
				r.With(middleware.RequirePermission(middleware.Perm_Content_Publish)).Post("/", assessmentH.CreateAssessment)
				r.Post("/{id}/submit", assessmentH.SubmitAttempt)
				r.Get("/my-attempts", assessmentH.ListMyAttempts)
				r.Get("/history", assessmentH.ListMyAttempts)
			})
		})

		// ── Mentee Goal Kanban & Action Items ────────────────────────────────
		r.Route("/goals/tasks", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Post("/", goalTaskH.CreateTask)
			r.Get("/", goalTaskH.ListTasks)
			r.Patch("/{id}/status", goalTaskH.UpdateTaskStatus)
			r.Post("/{id}/review", goalTaskH.ReviewTask)
			r.Delete("/{id}", goalTaskH.DeleteTask)
		})

		// ── Async Mentorship & Code/Video Teardowns ──────────────────────────
		r.Route("/async-reviews", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Post("/", asyncTeardownH.RequestTeardown)
			r.Get("/", asyncTeardownH.ListTeardowns)
			r.Get("/{id}", asyncTeardownH.GetTeardown)
			r.Post("/{id}/deliver", asyncTeardownH.DeliverTeardown)
			r.Post("/{id}/rate", asyncTeardownH.RateTeardown)
		})

		// ── Monthly Mentorship Retainers ─────────────────────────────────────
		r.Route("/retainers", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Post("/", retainerH.SubscribeRetainer)
			r.Get("/", retainerH.ListMyRetainers)
			r.Post("/{id}/cancel", retainerH.CancelRetainer)
		})

		// ── Notifications ────────────────────────────────────────────────────
		r.Route("/notifications", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Get("/", notifH.GetNotifications)
			r.Get("/unread-count", notifH.GetUnreadCount)
			r.Get("/preferences", notifH.GetNotificationPreferences)
			r.Put("/preferences", notifH.UpdateNotificationPreferences)
			r.Patch("/read-all", notifH.MarkAllAsRead)
			r.Put("/read-all", notifH.MarkAllAsRead)
			r.Patch("/{id}/read", notifH.MarkAsRead)
			r.Put("/{id}/read", notifH.MarkAsRead)
			r.Post("/push/subscribe", notifH.SubscribePush)
			r.Delete("/push/unsubscribe", notifH.UnsubscribePush)
		})

		// ── Verified Digital Certificates & Credentials ──────────────────────
		r.Get("/certificates/verify/{hash}", notifH.VerifyCertificate)
		r.With(middleware.AuthRequired).Get("/certificates/me", notifH.GetUserCertificates)

		// ── Ecosystem Integrations & Automation Connectors ───────────────────
		r.With(middleware.AuthRequired).Get("/developer/connectors", notifH.GetUserConnectors)
		r.With(middleware.AuthRequired).Post("/developer/connectors", notifH.SaveUserConnector)

		// ── Admin Governance, Moderation & Applications ──────────────────────
		r.Route("/admin", func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Use(middleware.RequireAnyRole("admin", "super_admin", "finance_manager", "content_moderator", "support_agent", "compliance_officer"))

			// Shared read-only dashboard & user lookup for all admin staff
			r.Get("/stats", adminH.GetStats)
			r.Get("/users", adminH.ListUsers)
			r.Get("/users/{id}/timeline", adminH.GetUserTimeline)
			r.Get("/users/{id}/strikes", adminH.ListUserStrikes)
			r.Get("/mentors/{id}/quality-metrics", adminH.GetMentorQualityMetrics)
			r.Get("/system/health", adminH.GetSystemHealth)

			// CMS & Dynamic Page Sections
			r.Get("/pages/{pageKey}/sections", adminH.ListAdminPageSections)
			r.Put("/pages/{pageKey}/sections/{sectionKey}", adminH.UpdatePageSection)
			r.Post("/pages/{pageKey}/reset", adminH.ResetPageSections)

			// Content Moderation, Curriculum & Trust Reports
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAnyRole("admin", "super_admin", "content_moderator", "support_agent", "compliance_officer"))
				r.Get("/moderation/content", adminH.ListFlaggedContent)
				r.Patch("/moderation/content/{id}", adminH.ResolveFlaggedContent)
				r.Get("/moderation/reviews", adminH.ListFlaggedReviews)
				r.Patch("/moderation/reviews/{id}", adminH.ResolveFlaggedReview)
				r.Get("/moderation/direct-messages", adminH.ListFlaggedDirectMessages)
				r.Post("/moderation/direct-messages/{id}/action", adminH.ResolveFlaggedDirectMessage)
				r.Get("/moderation/pii-alerts", adminH.ListPIIAlerts)
				r.Post("/moderation/pii-alerts/{id}/redact", adminH.RedactPIIAlert)
				r.Get("/moderation/liveness-audits", adminH.ListLivenessAudits)
				r.Post("/moderation/liveness-audits/{id}/flag-impersonation", adminH.FlagImpersonation)
				r.Get("/reports", trustH.GetAdminReports)
				r.Post("/users/{id}/shadowban", adminH.ShadowbanUser)
				r.Post("/users/{id}/strikes", adminH.IssueUserStrike)
				r.Delete("/strikes/{id}", adminH.RevokeUserStrike)
				r.Get("/curriculum/masterclasses", adminH.ListCurriculumMasterclasses)
				r.Post("/curriculum/masterclasses/{id}/breakouts", adminH.CreateMasterclassBreakouts)
				r.Get("/curriculum/discussions", adminH.ListCurriculumDiscussions)
				r.Get("/curriculum/roadmaps", adminH.ListCurriculumRoadmaps)
				r.Get("/curriculum/roadmaps/{id}/skill-tree", adminH.GetRoadmapSkillTree)
				r.Get("/curriculum/clips", adminH.ListCuratedClips)
				r.Post("/curriculum/clips/extract", adminH.ExtractVideoClip)
				r.Post("/curriculum/clips/{id}/publish", adminH.PublishCuratedClip)
			})

			// Support, Disputes, Identity Verification, Mentor Applications & Live Sessions Ops
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAnyRole("admin", "super_admin", "support_agent", "compliance_officer"))
				r.Patch("/users/{id}/status", adminH.SetUserActive)
				r.Patch("/mentors/{id}/verify", adminH.VerifyMentor)
				r.Post("/mentors/{id}/badges", adminH.AwardBadge)
				r.Post("/users/{id}/revoke-sessions", adminH.RevokeSessions)
				r.Post("/users/{id}/force-password-reset", adminH.ForcePasswordReset)
				r.Get("/disputes", trustH.ListAdminDisputes)
				r.Post("/disputes/{id}/arbitrate", adminH.ArbitrateDispute)
				r.Get("/identity-verifications", trustH.ListIDVerifications)
				r.Patch("/identity-verifications/{id}", trustH.ReviewIDVerification)
				r.Get("/mentor-applications", userH.ListMentorApplications)
				r.Patch("/mentor-applications/{id}", userH.ReviewMentorApplication)
				r.Get("/sessions-ops/rooms", adminH.ListLiveSessionRooms)
				r.Get("/sessions-ops/rooms/{id}/telemetry", adminH.GetLiveSessionTelemetry)
				r.Get("/sessions-ops/rooms/{id}/whiteboard", adminH.GetSessionWhiteboardArtifacts)
				r.Get("/sessions-ops/recordings", adminH.ListSessionRecordings)
				r.Get("/sessions-ops/rooms/{id}/ai-intelligence", adminH.GetMeetingIntelligence)
				r.Post("/sessions-ops/rooms/{id}/ai-intelligence", adminH.GetMeetingIntelligence)
				r.Get("/sessions-ops/liquidity", adminH.ListSupplyDemandLiquidity)
				r.Post("/sessions-ops/rescue", adminH.RescueSession)
				r.Post("/sessions-ops/moderate", adminH.ModerateLiveSession)
				r.Get("/sessions-ops/instant-radar", adminH.GetInstantMatchmakingRadar)
				r.Post("/sessions-ops/instant-dispatch", adminH.DispatchInstantMatch)
				r.Post("/sessions-ops/rooms/{id}/shadow", adminH.ShadowLiveRoom)
				r.Post("/sessions-ops/rooms/{id}/whisper", adminH.WhisperToMentor)
				r.Get("/sessions-ops/supervisor/audit", adminH.GetSupervisorAudits)
				r.Get("/analytics/engagement-velocity", adminH.GetEngagementVelocityAnalytics)
				r.Get("/sessions-ops/rooms/{id}/multi-track-replay", adminH.GetMultiTrackSessionReplay)
				r.Get("/sessions-ops/translation-switchboard", adminH.GetTranslationSwitchboard)
				r.Post("/sessions-ops/translation-dispatch", adminH.DispatchTranslationBridge)
			})

			// Financial, Escrow, Payouts, Coupons & Pricing Operations
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAnyRole("admin", "super_admin", "finance_manager"))
				r.Get("/coupons", adminH.ListCoupons)
				r.Post("/coupons", adminH.CreateCoupon)
				r.Put("/coupons/{id}", adminH.UpdateCoupon)
				r.Delete("/coupons/{id}", adminH.DeleteCoupon)
				r.Patch("/mentors/{id}/commission", adminH.UpdateCommissionRate)
				r.Post("/escrow/{sessionID}/release", adminH.ForceReleaseEscrow)
				r.Post("/escrow/{sessionID}/refund", adminH.ForceRefundEscrow)
				r.Post("/wallet/{id}/adjust", adminH.AdjustWallet)
				r.Get("/finance/overview", adminH.GetFinancialOverview)
				r.Post("/payouts/batch-process", adminH.BatchProcessPayouts)
				r.Get("/pricing-rules", adminH.ListCategoryPricingRules)
				r.Post("/pricing-rules", adminH.SaveCategoryPricingRule)
				r.Delete("/pricing-rules/{id}", adminH.DeleteCategoryPricingRule)
				r.Get("/finance/commission-tiers", adminH.GetCommissionTiers)
				r.Put("/finance/commission-tiers", adminH.UpdateCommissionTiers)
				r.Get("/finance/chargebacks", adminH.ListChargebackDisputes)
				r.Post("/finance/chargebacks/{id}/package-evidence", adminH.PackageDisputeEvidence)
				r.Post("/finance/chargebacks/{id}/submit-stripe", adminH.SubmitStripeDispute)
				r.Get("/finance/cancellation-underwriting", adminH.GetMentorCancellationUnderwriting)
				r.Post("/finance/cancellation-reserve", adminH.AdjustMentorRollingReserve)
				r.Post("/finance/cancellation-apology-voucher", adminH.IssueApologyVoucher)
			})

			// Compliance, Audit Logs, Tax Reports, GDPR & Fraud Alerts
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAnyRole("admin", "super_admin", "compliance_officer", "finance_manager"))
				r.Get("/audit-logs", adminH.GetAuditLogs)
				r.Get("/tax-reports/{year}", adminH.GenerateTaxReport)
				r.Post("/reports/export", adminH.ExportDataset)
			})

			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAnyRole("admin", "super_admin", "compliance_officer"))
				r.Post("/users/{id}/gdpr-erase", adminH.GDPRDataErasure)
				r.Get("/security/policy", adminH.GetSecurityPolicy)
				r.Put("/security/policy", adminH.UpdateSecurityPolicy)
				r.Get("/security/fraud-alerts", adminH.ListFraudAlerts)
				r.Post("/security/fraud-alerts/{id}/dismiss", adminH.DismissFraudAlert)
			})

			// High-Privilege Platform Administration (admin / super_admin only)
			r.Group(func(r chi.Router) {
				r.Use(middleware.RequireAnyRole("admin", "super_admin"))
				r.Post("/users/{id}/impersonate", adminH.ImpersonateUser)
				r.Post("/broadcasts", adminH.BroadcastAnnouncement)
				r.Get("/feature-flags", adminH.ListFeatureFlags)
				r.Put("/feature-flags/{key}", adminH.SetFeatureFlag)
				r.Get("/campaigns", adminH.ListMarketingCampaigns)
				r.Post("/campaigns", adminH.CreateMarketingCampaign)
				r.Get("/marketplace/spotlights", adminH.ListScheduledSpotlights)
				r.Post("/marketplace/spotlights", adminH.ScheduleSpotlightMentor)
				r.Get("/marketplace/ranking-weights", adminH.GetMarketplaceRankingWeights)
				r.Put("/marketplace/ranking-weights", adminH.UpdateMarketplaceRankingWeights)
				r.Post("/marketplace/ranking-sandbox", adminH.SimulateMarketplaceRanking)
				r.Post("/marketplace/mentors/{id}/probation", adminH.SetMentorProbation)
				r.Post("/system/maintenance", adminH.SetMaintenanceMode)
				r.Post("/system/cache-purge", adminH.PurgeCacheKey)
				r.Get("/system/backups", adminH.ListSystemBackups)
				r.Post("/system/backups", adminH.TriggerSystemBackup)
				r.Get("/outbox", adminH.ListOutboxEvents)
				r.Delete("/outbox/dead-letter", adminH.PurgeDeadLetterEvents)
				r.Post("/outbox/{id}/retry", adminH.RetryOutboxEvent)
				r.Get("/roles", adminH.ListRoles)
				r.Post("/roles", adminH.CreateRole)
				r.Get("/roles/{id}", adminH.GetRole)
				r.Put("/roles/{id}", adminH.UpdateRole)
				r.Delete("/roles/{id}", adminH.DeleteRole)
				r.Get("/permissions", adminH.ListAllPermissions)
				r.Post("/users/{id}/roles", adminH.AssignUserRole)
				r.Delete("/users/{id}/roles/{roleID}", adminH.RevokeUserRole)
				r.Get("/users/{id}/roles", adminH.GetUserRoles)
				r.Get("/ai/prompts", adminH.ListAIPrompts)
				r.Put("/ai/prompts/{id}", adminH.UpdateAIPrompt)
				r.Get("/ai/usage", adminH.GetAIUsage)
				r.Post("/ai/similarity-test", adminH.RunSimilarityTest)
				r.Get("/ai/rag/documents", adminH.ListRAGDocuments)
				r.Post("/ai/rag/ingest", adminH.IngestRAGDocument)
				r.Get("/enterprise/organizations", adminH.ListEnterpriseOrganizations)
				r.Get("/enterprise/cohorts", adminH.GetEnterpriseCohorts)
				r.Post("/enterprise/cohorts", adminH.CreateEnterpriseCohort)
				r.Get("/enterprise/invoices", adminH.ListCorporateInvoices)
				r.Get("/enterprise/scim/sync-logs", adminH.GetSCIMSyncLogs)
				r.Post("/enterprise/scim/deprovision", adminH.DeprovisionSCIMUser)
				r.Get("/enterprise/scim/directory-drift", adminH.GetSCIMDirectoryDrift)
				r.Get("/enterprise/sla-metrics", adminH.GetEnterpriseSLAMetrics)
				r.Post("/enterprise/sla-claim", adminH.ClaimEnterpriseSLARefund)
				r.Post("/ai/coach/benchmark", adminH.RunAICoachBenchmark)
				r.Post("/system/chaos-simulate", adminH.SimulateNetworkChaos)
				r.Get("/system/bandwidth-attribution", adminH.GetBandwidthAttribution)
				r.Post("/system/bandwidth-quotas", adminH.SetBandwidthQuotas)
				r.Get("/system/sfu-mesh-topology", adminH.GetSFUMeshTopology)
				r.Post("/system/sfu-mesh-failover", adminH.TriggerSFUMeshFailover)
				r.Get("/system/watermark-policy", adminH.GetWatermarkPolicy)
				r.Put("/system/watermark-policy", adminH.UpdateWatermarkPolicy)
				r.Post("/system/watermark-decode", adminH.DecodeWatermark)
				r.Get("/system/codec-policies", adminH.GetCodecPolicies)
				r.Put("/system/codec-policies", adminH.UpdateCodecPolicy)
				r.Get("/system/telephony-gateway", adminH.GetTelephonyGatewayStatus)
				r.Delete("/system/telephony-legs/{id}", adminH.DropTelephonyBridgeParticipant)
				r.Get("/enterprise/branding", adminH.GetEnterpriseBranding)
				r.Put("/enterprise/branding", adminH.UpdateEnterpriseBranding)
				r.Get("/system/webhooks", adminH.ListSystemWebhooks)
				r.Post("/system/webhooks/replay", adminH.ReplayDeadLetterWebhook)
				r.Get("/system/sfu-gateway", adminH.GetSFUGatewayMetrics)
				r.Get("/users/mentors/reliability", adminH.GetMentorReliabilityMetrics)
				r.Get("/marketplace/waitlists", adminH.GetMarketplaceWaitlistDemand)
				r.Get("/analytics/funnel", adminH.GetConversionFunnelAnalytics)
				r.Get("/webhooks/audit", adminH.GetWebhookAuditLogs)
				r.Get("/analytics/call-quality", adminH.GetCallQualityMetrics)
			})
		})
	})
}



// Setup builds and returns a fully configured http.Handler router.
func Setup(deps *Dependencies) http.Handler {
	r := chi.NewRouter()
	Register(r, deps, nil)
	return r
}

