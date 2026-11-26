package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
	"syscall"
	"time"

	"promentor/pkg/config"
	"promentor/pkg/db"
	"promentor/pkg/models"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/term"
)

func main() {
	config.Load()

	emailFlag := flag.String("email", "", "Admin user email address")
	nameFlag := flag.String("name", "", "Admin user full name")
	passwordFlag := flag.String("password", "", "Admin password")
	noInputFlag := flag.Bool("noinput", false, "Do not prompt for input; read flags directly")
	flag.Parse()

	reader := bufio.NewReader(os.Stdin)

	email := strings.TrimSpace(*emailFlag)
	name := strings.TrimSpace(*nameFlag)
	password := *passwordFlag

	if !*noInputFlag {
		fmt.Println("=================================================================")
		fmt.Println("        ProMentor — Create Superuser Account (CLI)               ")
		fmt.Println("=================================================================")

		if email == "" {
			fmt.Print("Email address: ")
			e, _ := reader.ReadString('\n')
			email = strings.TrimSpace(e)
		}

		if name == "" {
			fmt.Print("Full name (e.g. System Administrator): ")
			n, _ := reader.ReadString('\n')
			name = strings.TrimSpace(n)
			if name == "" {
				name = "System Administrator"
			}
		}

		if password == "" {
			for {
				fmt.Print("Password: ")
				bytePassword, err := term.ReadPassword(int(syscall.Stdin))
				fmt.Println()
				if err != nil {
					// Fallback to standard input
					p, _ := reader.ReadString('\n')
					password = strings.TrimSpace(p)
				} else {
					password = strings.TrimSpace(string(bytePassword))
				}

				if len(password) < 8 {
					fmt.Println("Error: Password must be at least 8 characters long.")
					continue
				}

				fmt.Print("Password (again): ")
				byteConfirm, err := term.ReadPassword(int(syscall.Stdin))
				fmt.Println()
				var confirm string
				if err != nil {
					c, _ := reader.ReadString('\n')
					confirm = strings.TrimSpace(c)
				} else {
					confirm = strings.TrimSpace(string(byteConfirm))
				}

				if password != confirm {
					fmt.Println("Error: Passwords do not match. Please try again.")
					continue
				}
				break
			}
		}
	}

	if email == "" {
		fmt.Fprintln(os.Stderr, "Error: Email is required.")
		os.Exit(1)
	}
	if len(password) < 8 {
		fmt.Fprintln(os.Stderr, "Error: Password must be at least 8 characters.")
		os.Exit(1)
	}

	if err := db.Connect(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect to database: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to hash password: %v\n", err)
		os.Exit(1)
	}

	now := time.Now().UTC()

	// Check if user exists
	var existing models.User
	result := db.DB.Where("LOWER(email) = LOWER(?)", email).First(&existing)
	if result.Error == nil {
		// Existing user -> elevate to admin & update password
		existing.PasswordHash = string(hashed)
		existing.Role = "admin"
		existing.IsActive = true
		existing.EmailVerifiedAt = &now

		if err := db.DB.Save(&existing).Error; err != nil {
			fmt.Fprintf(os.Stderr, "Failed to update existing user: %v\n", err)
			os.Exit(1)
		}

		// Ensure profile exists
		var profile models.Profile
		if err := db.DB.Where("user_id = ?", existing.ID).First(&profile).Error; err != nil {
			profile = models.Profile{
				UserID:    existing.ID,
				FirstName: name,
				Bio:       "ProMentor Governance & Administrative Console",
			}
			_ = db.DB.Create(&profile)
		} else if name != "" {
			profile.FirstName = name
			_ = db.DB.Save(&profile)
		}

		fmt.Println("-----------------------------------------------------------------")
		fmt.Printf("✓ Existing user '%s' successfully elevated to Superuser (Role: admin)!\n", email)
		fmt.Println("-----------------------------------------------------------------")
		return
	}

	// Create new superuser
	newUser := models.User{
		Email:           strings.ToLower(email),
		PasswordHash:    string(hashed),
		Role:            "admin",
		IsActive:        true,
		EmailVerifiedAt: &now,
	}

	if err := db.DB.Create(&newUser).Error; err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create superuser in database: %v\n", err)
		os.Exit(1)
	}

	// Create Profile
	profile := models.Profile{
		UserID:    newUser.ID,
		FirstName: name,
		Bio:       "ProMentor Governance & Administrative Console",
	}
	_ = db.DB.Create(&profile)


	fmt.Println("-----------------------------------------------------------------")
	fmt.Printf("✓ Superuser '%s' created successfully!\n", email)
	fmt.Println("  Role:       admin / super_admin")
	fmt.Println("  Status:     active")
	fmt.Println("  Portal:     http://localhost:4201 or /admin")
	fmt.Println("-----------------------------------------------------------------")
}
