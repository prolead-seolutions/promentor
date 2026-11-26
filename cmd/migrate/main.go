package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"promentor/pkg/config"
	"promentor/pkg/db"
)

type MigrationRecord struct {
	Version   string    `gorm:"primaryKey;size:64"`
	AppliedAt time.Time `gorm:"not null"`
}

func (MigrationRecord) TableName() string {
	return "schema_migrations"
}

func main() {
	config.Load()

	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := strings.ToLower(os.Args[1])

	migrationsDir := config.Get("MIGRATIONS_DIR", "db/migrations")
	if !dirExists(migrationsDir) {
		// Fallback check if run from a subdirectory
		if dirExists("../../db/migrations") {
			migrationsDir = "../../db/migrations"
		}
	}

	if err := db.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Ensure schema_migrations table exists
	if err := db.DB.AutoMigrate(&MigrationRecord{}); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating migrations table: %v\n", err)
		os.Exit(1)
	}

	switch command {
	case "up":
		if err := runUp(migrationsDir); err != nil {
			fmt.Fprintf(os.Stderr, "Migration up failed: %v\n", err)
			os.Exit(1)
		}
	case "down":
		if err := runDown(migrationsDir); err != nil {
			fmt.Fprintf(os.Stderr, "Migration down failed: %v\n", err)
			os.Exit(1)
		}
	case "status":
		if err := showStatus(migrationsDir); err != nil {
			fmt.Fprintf(os.Stderr, "Status check failed: %v\n", err)
			os.Exit(1)
		}
	default:
		printUsage()
		os.Exit(1)
	}
}

func runUp(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading migrations dir: %w", err)
	}

	var upFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".up.sql") {
			upFiles = append(upFiles, e.Name())
		}
	}
	sort.Strings(upFiles)

	var applied []MigrationRecord
	if err := db.DB.Find(&applied).Error; err != nil {
		return fmt.Errorf("querying applied migrations: %w", err)
	}
	appliedMap := make(map[string]bool)
	for _, a := range applied {
		appliedMap[a.Version] = true
	}

	appliedCount := 0
	for _, file := range upFiles {
		version := strings.TrimSuffix(file, ".up.sql")
		if appliedMap[version] {
			continue
		}

		filePath := filepath.Join(dir, file)
		content, err := os.ReadFile(filePath)
		if err != nil {
			return fmt.Errorf("reading %s: %w", file, err)
		}

		fmt.Printf("Applying %s...", file)
		tx := db.DB.Begin()
		if err := tx.Exec(string(content)).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("executing %s: %w", file, err)
		}

		rec := MigrationRecord{
			Version:   version,
			AppliedAt: time.Now(),
		}
		if err := tx.Create(&rec).Error; err != nil {
			tx.Rollback()
			return fmt.Errorf("recording migration %s: %w", version, err)
		}

		if err := tx.Commit().Error; err != nil {
			return fmt.Errorf("committing migration %s: %w", version, err)
		}
		fmt.Println(" Done")
		appliedCount++
	}

	if appliedCount == 0 {
		fmt.Println("Database schema is already up to date.")
	} else {
		fmt.Printf("Successfully applied %d migration(s).\n", appliedCount)
	}

	return nil
}

func runDown(dir string) error {
	var applied []MigrationRecord
	if err := db.DB.Order("applied_at desc, version desc").Find(&applied).Error; err != nil {
		return fmt.Errorf("querying applied migrations: %w", err)
	}

	if len(applied) == 0 {
		fmt.Println("No applied migrations found to roll back.")
		return nil
	}

	last := applied[0]
	downFile := last.Version + ".down.sql"
	filePath := filepath.Join(dir, downFile)

	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("reading rollback file %s: %w", downFile, err)
	}

	fmt.Printf("Rolling back %s...", downFile)
	tx := db.DB.Begin()
	if err := tx.Exec(string(content)).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("executing %s: %w", downFile, err)
	}

	if err := tx.Where("version = ?", last.Version).Delete(&MigrationRecord{}).Error; err != nil {
		tx.Rollback()
		return fmt.Errorf("deleting migration record %s: %w", last.Version, err)
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("committing rollback: %w", err)
	}

	fmt.Printf(" Done. Rolled back version %s\n", last.Version)
	return nil
}

func showStatus(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading migrations dir: %w", err)
	}

	var upFiles []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".up.sql") {
			upFiles = append(upFiles, e.Name())
		}
	}
	sort.Strings(upFiles)

	var applied []MigrationRecord
	if err := db.DB.Find(&applied).Error; err != nil {
		return fmt.Errorf("querying applied migrations: %w", err)
	}
	appliedMap := make(map[string]time.Time)
	for _, a := range applied {
		appliedMap[a.Version] = a.AppliedAt
	}

	fmt.Println("Migration Status:")
	fmt.Printf("%-36s | %-10s | %s\n", "Version", "Status", "Applied At")
	fmt.Println(strings.Repeat("-", 72))

	for _, file := range upFiles {
		version := strings.TrimSuffix(file, ".up.sql")
		appliedAt, isApplied := appliedMap[version]
		if isApplied {
			fmt.Printf("%-36s | %-10s | %s\n", version, "Applied", appliedAt.Format(time.RFC3339))
		} else {
			fmt.Printf("%-36s | %-10s | %s\n", version, "Pending", "-")
		}
	}

	return nil
}

func dirExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func printUsage() {
	fmt.Println("ProMentor Database Migration Tool")
	fmt.Println("Usage: go run ./cmd/migrate [command]")
	fmt.Println("Commands:")
	fmt.Println("  up      Apply all pending migrations")
	fmt.Println("  down    Roll back the most recently applied migration")
	fmt.Println("  status  Show migration status and history")
}
