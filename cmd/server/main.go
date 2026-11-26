package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	adminRepo "promentor/internal/admin/repository"
	adminUsecase "promentor/internal/admin/usecase"

	analyticsRepo "promentor/internal/analytics/repository"
	analyticsUsecase "promentor/internal/analytics/usecase"

	commRepo "promentor/internal/communication/repository"
	commUsecase "promentor/internal/communication/usecase"

	contentRepo "promentor/internal/content/repository"
	contentUsecase "promentor/internal/content/usecase"

	devRepo "promentor/internal/developer/repository"
	devUsecase "promentor/internal/developer/usecase"

	enterpriseRepo "promentor/internal/enterprise/repository"
	enterpriseUsecase "promentor/internal/enterprise/usecase"

	insightsRepo "promentor/internal/insights/repository"
	insightsUsecase "promentor/internal/insights/usecase"

	marketplaceRepo "promentor/internal/marketplace/repository"
	marketplaceUsecase "promentor/internal/marketplace/usecase"

	matchRepo "promentor/internal/match/repository"
	matchUsecase "promentor/internal/match/usecase"

	notifRepo "promentor/internal/notification/repository"
	notifUsecase "promentor/internal/notification/usecase"

	paymentRepo "promentor/internal/payment/repository"
	paymentUsecase "promentor/internal/payment/usecase"

	reviewRepo "promentor/internal/review/repository"
	reviewUsecase "promentor/internal/review/usecase"

	sessionRepo "promentor/internal/session/repository"
	sessionUsecase "promentor/internal/session/usecase"

	trustRepo "promentor/internal/trust/repository"
	trustUsecase "promentor/internal/trust/usecase"

	userRepo "promentor/internal/user/repository"
	userUsecase "promentor/internal/user/usecase"

	"promentor/internal/routes"
	"promentor/internal/worker"
	"promentor/pkg/cache"
	"promentor/pkg/config"
	"promentor/pkg/db"
	"promentor/pkg/email"
	"promentor/pkg/logger"
	"promentor/pkg/models"
	"promentor/pkg/stripe"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

// @title           ProMentor API
// @version         1.0
// @description     The ProMentor platform API — mentor matching, sessions, payments, content, analytics and more.
// @termsOfService  https://promentor.io/terms

// @contact.name   ProMentor Support
// @contact.url    https://promentor.io/support
// @contact.email  support@promentor.io

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and the JWT token.

// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name X-API-Key
// @description API key for third-party integrations.

func main() {
	config.Load()
	logger.Init()
	defer logger.Sync()

	stripe.Init()

	if err := config.ValidateSecurity(); err != nil {
		logger.Log.Fatal("Security configuration validation failed", zap.Error(err))
	}

	logger.Log.Info("Starting ProMentor")

	// ── Database ─────────────────────────────────────────────────────────────
	if err := db.Connect(); err != nil {
		logger.Log.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	if config.Get("AUTO_MIGRATE", "true") == "true" {
		if err := models.AutoMigrate(db.DB); err != nil {
			logger.Log.Warn("AutoMigrate warning", zap.Error(err))
		} else {
			logger.Log.Info("Database AutoMigrate schema synchronization complete")
		}
	} else {
		logger.Log.Info("Database AutoMigrate disabled via AUTO_MIGRATE=false (using standalone migration runner)")
	}

	// ── Infrastructure ───────────────────────────────────────────────────────
	mailer := email.NewMailer()
	if config.Get("SMTP_HOST", "") != "" {
		go func() {
			if err := mailer.VerifyConnection(); err != nil {
				logger.Log.Warn("SMTP connection test warning", zap.Error(err))
			} else {
				logger.Log.Info("SMTP server verified and ready for outgoing emails",
					zap.String("host", config.Get("SMTP_HOST", "")),
					zap.String("port", config.Get("SMTP_PORT", "587")),
				)
			}
		}()
	}

	// ── Repositories ─────────────────────────────────────────────────────────
	uRepo := userRepo.NewPostgresUserRepository(db.DB)
	mRepo := matchRepo.NewPostgresMatchRepository(db.DB)
	sRepo := sessionRepo.NewPostgresSessionRepository(db.DB)
	cRepo := commRepo.NewPostgresCommunicationRepository(db.DB)
	pRepo := paymentRepo.NewPostgresPaymentRepository(db.DB)
	rRepo := reviewRepo.NewPostgresReviewRepository(db.DB)
	aRepo := adminRepo.NewPostgresAdminRepository(db.DB)
	cntRepo := contentRepo.NewPostgresContentRepository(db.DB)
	nRepo := notifRepo.NewPostgresNotificationRepository(db.DB)
	insRepo := insightsRepo.NewPostgresInsightsRepository(db.DB)
	mktRepo := marketplaceRepo.NewPostgresMarketplaceRepo(db.DB)
	tRepo := trustRepo.NewPostgresTrustRepo(db.DB)
	entRepo := enterpriseRepo.NewPostgresEnterpriseRepo(db.DB)
	anaRepo := analyticsRepo.NewPostgresAnalyticsRepo(db.DB)
	dRepo := devRepo.NewPostgresDeveloperRepo(db.DB)
	assessRepo := contentRepo.NewPostgresAssessmentRepository(db.DB)
	gtRepo := sessionRepo.NewPostgresGoalTaskRepository(db.DB)
	atRepo := sessionRepo.NewPostgresAsyncTeardownRepository(db.DB)
	retRepo := paymentRepo.NewPostgresRetainerRepository(db.DB)

	// ── Usecases ─────────────────────────────────────────────────────────────
	deps := &routes.Dependencies{
		UserUsecase:          userUsecase.NewUserUsecase(uRepo, mailer, db.DB),
		MatchUsecase:         matchUsecase.NewMatchUsecase(mRepo),
		SessionUsecase:       sessionUsecase.NewSessionUsecase(sRepo, pRepo),
		CommUsecase:          commUsecase.NewCommunicationUsecase(cRepo, sRepo),
		PaymentUsecase:       paymentUsecase.NewPaymentUsecase(pRepo),
		ReviewUsecase:        reviewUsecase.NewReviewUsecase(rRepo, sRepo),
		AdminUsecase:         adminUsecase.NewAdminUsecase(aRepo),
		ContentUsecase:       contentUsecase.NewContentUsecase(cntRepo),
		NotificationUsecase:  notifUsecase.NewNotificationUsecase(nRepo),
		InsightsUsecase:      insightsUsecase.NewInsightsUsecase(insRepo),
		MarketplaceUsecase:   marketplaceUsecase.NewMarketplaceUsecase(mktRepo),
		TrustUsecase:         trustUsecase.NewTrustUsecase(tRepo),
		EnterpriseUsecase:    enterpriseUsecase.NewEnterpriseUsecase(entRepo),
		AnalyticsUsecase:     analyticsUsecase.NewAnalyticsUsecase(anaRepo),
		DeveloperUsecase:     devUsecase.NewDeveloperUsecase(dRepo),
		AssessmentUsecase:    contentUsecase.NewAssessmentUsecase(assessRepo),
		GoalTaskUsecase:      sessionUsecase.NewGoalTaskUsecase(gtRepo),
		AsyncTeardownUsecase: sessionUsecase.NewAsyncTeardownUsecase(atRepo),
		RetainerUsecase:      paymentUsecase.NewRetainerUsecase(retRepo),
	}

	// ── Background Worker ────────────────────────────────────────────────────
	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()
	bgWorker := worker.NewBackgroundWorker(db.DB, mailer)
	go bgWorker.Start(workerCtx)

	// ── Router ───────────────────────────────────────────────────────────────
	r := chi.NewRouter()
	routes.Register(r, deps, func(req *http.Request) bool {
		sqlDB, err := db.DB.DB()
		return err == nil && sqlDB.PingContext(req.Context()) == nil
	})

	// ── HTTP Server ──────────────────────────────────────────────────────────
	port := config.Get("PORT", "8080")
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Log.Info("ProMentor listening", zap.String("port", port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Log.Fatal("ListenAndServe failed", zap.Error(err))
		}
	}()

	// ── Graceful shutdown ─────────────────────────────────────────────────────
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Log.Info("Shutting down gracefully...")
	cancelWorker()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Log.Fatal("Forced shutdown", zap.Error(err))
	}
	_ = cache.Close()
	logger.Log.Info("Server stopped")
}
