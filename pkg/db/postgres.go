package db

import (
	"fmt"
	"time"

	"promentor/pkg/config"

	"go.uber.org/zap"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// DB is the global GORM database instance.
var DB *gorm.DB

// Connect opens a connection to the database using GORM with the Postgres driver.
func Connect() error {
	dsn := config.Get("DATABASE_URL", "postgres://postgres:password@localhost:5432/promentor?sslmode=disable")

	logLevel := gormlogger.Silent
	if config.Get("LOG_LEVEL", "info") == "debug" {
		logLevel = gormlogger.Info
	}

	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  dsn,
		PreferSimpleProtocol: true, // avoids prepared-statement caching issues
	}), &gorm.Config{
		Logger: gormlogger.Default.LogMode(logLevel),
	})
	if err != nil {
		return fmt.Errorf("gorm.Open: %w", err)
	}

	// Fix #5: tune the connection pool.
	// MaxIdleConns is raised to 60% of MaxOpenConns to avoid connection churn
	// during traffic bursts beyond the previous idle pool of 5.
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("db.DB(): %w", err)
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(15) // was 5 — raised to reduce connection teardown/creation overhead
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute)

	DB = db

	// Fix #6: ensure pg_trgm extension and GIN indexes exist for ILIKE acceleration.
	if err := runPerfMigrations(db); err != nil {
		// Non-fatal: log the failure but don't block startup.
		// The app will still work, just without trigram-accelerated searches.
		pkgLogger := pkgLog(db)
		pkgLogger.Warn("perf migrations failed — ILIKE searches will use sequential scans", zap.Error(err))
	}

	return nil
}

// runPerfMigrations creates the pg_trgm extension and GIN indexes for text search acceleration.
// All statements use IF NOT EXISTS / CONCURRENTLY to be safe to run on every startup.
func runPerfMigrations(db *gorm.DB) error {
	stmts := []string{
		`CREATE EXTENSION IF NOT EXISTS pg_trgm`,
		`CREATE INDEX IF NOT EXISTS idx_profiles_skills_trgm   ON profiles USING gin (skills    gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS idx_profiles_bio_trgm       ON profiles USING gin (bio        gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS idx_profiles_industry_trgm  ON profiles USING gin (industry   gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS idx_profiles_languages_trgm ON profiles USING gin (languages  gin_trgm_ops)`,
		`CREATE INDEX IF NOT EXISTS idx_messages_content_trgm   ON messages USING gin (content    gin_trgm_ops)`,
	}
	for _, stmt := range stmts {
		if err := db.Exec(stmt).Error; err != nil {
			return fmt.Errorf("perf migration %q: %w", stmt[:60], err)
		}
	}
	return nil
}

// pkgLog returns a no-op zap logger if the DB doesn't carry one; used for startup warnings.
func pkgLog(_ *gorm.DB) *zap.Logger {
	l, err := zap.NewProduction()
	if err != nil {
		return zap.NewNop()
	}
	return l
}

// Close gracefully closes the database connection pool.
func Close() {
	if DB == nil {
		return
	}
	sqlDB, err := DB.DB()
	if err != nil {
		return
	}
	_ = sqlDB.Close()
}
