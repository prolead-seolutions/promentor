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

	// Ensure every approved mentor has weekly availability slots & settings so /mentee/discovery is bookable
	var approvedMentors []models.Profile
	db.DB.Where("is_mentor_approved = ?", true).Find(&approvedMentors)
	for _, mentor := range approvedMentors {
		var slotCount int64
		db.DB.Model(&models.Availability{}).Where("mentor_id = ?", mentor.UserID).Count(&slotCount)
		if slotCount == 0 {
			for day := 1; day <= 5; day++ {
				db.DB.Create(&models.Availability{
					MentorID:  mentor.UserID,
					DayOfWeek: day,
					StartTime: "09:00:00",
					EndTime:   "17:00:00",
				})
			}
		}
		var settingCount int64
		db.DB.Model(&models.AvailabilitySetting{}).Where("mentor_id = ?", mentor.UserID).Count(&settingCount)
		if settingCount == 0 {
			tz := mentor.Timezone
			if tz == "" {
				tz = "UTC"
			}
			db.DB.Create(&models.AvailabilitySetting{
				MentorID:           mentor.UserID,
				Timezone:           tz,
				MinNoticeHours:     24,
				BookingWindowWeeks: 4,
				MaxPerDay:          4,
				BufferMinutes:      15,
				IsAcceptingMentees: true,
			})
		}
	}

	// Ensure at least one published masterclass (ContentSeries) exists for /masterclasses
	var seriesCount int64
	db.DB.Model(&models.ContentSeries{}).Count(&seriesCount)
	if seriesCount == 0 && len(approvedMentors) > 0 {
		authorID := approvedMentors[0].UserID
		db.DB.Create(&models.ContentSeries{
			AuthorID: authorID,
			Title:    "Designing Zero-Data-Loss Distributed Systems",
			Slug:     "designing-zero-data-loss-distributed-systems",
			Description: `{"category":"Distributed Systems","level":"Advanced","price":149,"description":"End-to-end architecture patterns for idempotent pipelines, backpressure, and high-availability consensus.","modules":[{"title":"Module 1: Replication & Consensus","lessons":[{"title":"Quorum reads and leader election","durationMinutes":25},{"title":"Idempotency keys and outbox pattern","durationMinutes":30}]},{"title":"Module 2: Observability & Recovery","lessons":[{"title":"Backpressure and dead-letter queues","durationMinutes":25}]}]}`,
		})
		db.DB.Create(&models.ContentSeries{
			AuthorID: authorID,
			Title:    "Staff+ Engineering Leadership & RFC Strategy",
			Slug:     "staff-engineering-leadership-rfc-strategy",
			Description: `{"category":"Engineering Leadership","level":"Intermediate","price":129,"description":"Writing high-leverage technical RFCs, aligning cross-org stakeholders, and driving architectural decisions.","modules":[{"title":"Module 1: High-Leverage RFCs","lessons":[{"title":"Framing trade-offs for executive review","durationMinutes":20},{"title":"Running architecture review boards","durationMinutes":25}]}]}`,
		})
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
