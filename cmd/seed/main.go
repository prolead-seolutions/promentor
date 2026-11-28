package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"promentor/pkg/config"
	"promentor/pkg/db"
	"promentor/pkg/models"
)

func main() {
	config.Load()

	includeOperationalFlag := flag.Bool("operational", true, "Include admin operational data (disputes, verification requests, moderation flags)")
	flag.Parse()

	fmt.Println("=================================================================")
	fmt.Println("             ProMentor Database Seeder CLI                       ")
	fmt.Println("=================================================================")

	dbURL := config.Get("DATABASE_URL", "")
	if dbURL == "" {
		fmt.Fprintln(os.Stderr, "Error: DATABASE_URL environment variable is not configured.")
		os.Exit(1)
	}

	if err := db.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to database: %v\n", err)
		os.Exit(1)
	}

	// Ensure tables and composite indexes are synchronized
	fmt.Println("Synchronizing database schema and performance indexes...")
	if err := models.AutoMigrate(db.DB); err != nil {
		fmt.Fprintf(os.Stderr, "AutoMigrate notice: %v\n", err)
	}

	// Locate SQL seed files
	baseDir := "."
	for _, candidate := range []string{".", "..", filepath.Join(os.Getenv("HOME"), "Projects", "promentor")} {
		if _, err := os.Stat(filepath.Join(candidate, "db", "seed_production_data.sql")); err == nil {
			baseDir = candidate
			break
		}
	}

	seedFile := filepath.Join(baseDir, "db", "seed_production_data.sql")
	content, err := os.ReadFile(seedFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading seed file %s: %v\n", seedFile, err)
		os.Exit(1)
	}

	fmt.Printf("Applying production seed dataset (%s)...\n", seedFile)
	sqlScript := string(content)
	if err := db.DB.Exec(sqlScript).Error; err != nil {
		fmt.Fprintf(os.Stderr, "Error applying seed data: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("✓ Production dataset applied successfully.")

	if *includeOperationalFlag {
		opsFile := filepath.Join(baseDir, "db", "seed_admin_operational_data.sql")
		if opsContent, err := os.ReadFile(opsFile); err == nil {
			fmt.Printf("Applying admin operational dataset (%s)...\n", opsFile)
			if err := db.DB.Exec(string(opsContent)).Error; err != nil {
				fmt.Printf("Note on admin operational seed: %v\n", err)
			} else {
				fmt.Println("✓ Admin operational dataset applied successfully.")
			}
		}
	}

	// Verify counts
	var mentorCount, userCount, sessionCount, badgeCount int64
	db.DB.Model(&models.User{}).Where("role = ?", "mentor").Count(&mentorCount)
	db.DB.Model(&models.User{}).Count(&userCount)
	db.DB.Model(&models.Session{}).Count(&sessionCount)
	db.DB.Model(&models.Badge{}).Count(&badgeCount)

	fmt.Println("-----------------------------------------------------------------")
	fmt.Println("Seeding Summary:")
	fmt.Printf("  • Total Users:       %d\n", userCount)
	fmt.Printf("  • Verified Mentors:  %d\n", mentorCount)
	fmt.Printf("  • Active Sessions:   %d\n", sessionCount)
	fmt.Printf("  • Badges Configured: %d\n", badgeCount)
	fmt.Println("-----------------------------------------------------------------")
	fmt.Println("Demo Credentials:")
	fmt.Println("  • Super Admin: admin@promentor.io / ProMentorPassword123!")
	fmt.Println("  • Mentor:      maya.chen@example.com / ProMentorPassword123!")
	fmt.Println("=================================================================")
}
