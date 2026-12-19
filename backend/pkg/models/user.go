package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents a registered platform user.
type User struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email           string `gorm:"uniqueIndex;not null"`
	PasswordHash    string `gorm:"column:password_hash" json:"-"`
	Role            string `gorm:"not null;default:mentee"` // 'mentee', 'mentor', 'admin'
	IsActive        bool   `gorm:"not null;default:true"`
	OAuthProvider   string `gorm:"column:oauth_provider;size:32"` // 'google', 'github', 'linkedin'
	OAuthID         string `gorm:"column:oauth_id;size:128;index"`
	MFASecret       string `gorm:"size:128" json:"-"`
	IsMFAEnabled    bool   `gorm:"default:false"`
	EmailVerifiedAt *time.Time
	TermsVersion    string     `gorm:"size:32;default:''"`
	TermsAcceptedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       gorm.DeletedAt `gorm:"index"`
}

func (User) TableName() string { return "users" }

// EmailVerificationToken stores tokens for confirming email addresses.
type EmailVerificationToken struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	TokenHash string    `gorm:"size:255;not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time
}

func (EmailVerificationToken) TableName() string { return "email_verification_tokens" }

// Profile holds extended user profile information.
type Profile struct {
	ID                          string   `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID                      string   `gorm:"type:uuid;not null;uniqueIndex"`
	FirstName                   string   `gorm:"size:100"`
	LastName                    string   `gorm:"size:100"`
	Bio                         string   `gorm:"type:text"`
	AvatarURL                   string   `gorm:"size:512"`
	Industry                    string   `gorm:"size:100"`
	ExperienceLevel             string   `gorm:"size:50"`
	Skills                      string   `gorm:"type:text"`
	HourlyRateCents             int64    `gorm:"default:0"`
	Timezone                    string   `gorm:"size:64;default:UTC"`
	Languages                   string   `gorm:"size:255;default:English"`
	LinkedInURL                 string   `gorm:"size:255"`
	GitHubURL                   string   `gorm:"size:255"`
	AverageRating               float64  `gorm:"default:0.0"`
	ReviewCount                 int      `gorm:"default:0"`
	NotificationEmail           bool     `gorm:"default:true"`
	NotificationInApp           bool     `gorm:"default:true"`
	NotificationReminders       bool     `gorm:"default:true"`
	NotificationMessages        bool     `gorm:"default:true"`
	NotificationAnnouncements   bool     `gorm:"default:true"`
	IsMentorApproved            bool       `gorm:"default:false"`
	IsAcceptingMentees          bool       `gorm:"default:true"`
	PurpleBadgeStatus           string     `gorm:"size:32;not null;default:'none'"`
	PurpleBadgeCertURL          string     `gorm:"type:text;not null;default:''"`
	PurpleBadgeNotes            string     `gorm:"type:text;not null;default:''"`
	PurpleBadgeReviewedBy       *string    `gorm:"type:uuid"`
	PurpleBadgeReviewedAt       *time.Time
	PurpleBadgePaidAt           *time.Time
	PurpleBadgeExpiresAt        *time.Time
	PurpleBadgeRemindedAt       *time.Time
	PurpleBadgeFeePaidCents     int64      `gorm:"not null;default:0"`
	ProfileCompleteness         int      `gorm:"default:0"`
	SkillVector                 string   `gorm:"type:text"` // Serialized dense vector/pgvector representation
	GoalVector                  string   `gorm:"type:text"` // Serialized dense goal vector
	CategoryRatingCommunication float64  `gorm:"default:0.0"`
	CategoryRatingExpertise     float64  `gorm:"default:0.0"`
	CategoryRatingPreparedness  float64  `gorm:"default:0.0"`
	CategoryRatingValue         float64  `gorm:"default:0.0"`
	InstantBook                 bool     `gorm:"default:false"`
	IntroRateCents              int64    `gorm:"default:0"`
	UITheme                     string   `gorm:"size:32;default:system"`
	Locale                      string   `gorm:"size:16;default:en"`
	IsRTL                       bool     `gorm:"default:false"`
	CommissionRateOverride      *float64 `gorm:"type:decimal(5,2)"`
	IsShadowbanned              bool     `gorm:"not null;default:false;index"`
	StripeCustomerID            string   `gorm:"size:128;index"`
	StripeConnectAccountID      string   `gorm:"size:128;index"`
	StripeConnectChargesEnabled bool     `gorm:"default:false"`
	StripeConnectPayoutsEnabled bool     `gorm:"default:false"`
	StripeConnectOnboarded      bool     `gorm:"default:false"`
	CreatedAt                   time.Time
	UpdatedAt                   time.Time
}

func (Profile) TableName() string { return "profiles" }

// PasswordResetToken records tokens issued for password recovery.
type PasswordResetToken struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	TokenHash string    `gorm:"size:255;not null;uniqueIndex"`
	ExpiresAt time.Time `gorm:"not null;index"`
	UsedAt    *time.Time
	CreatedAt time.Time
}

func (PasswordResetToken) TableName() string { return "password_reset_tokens" }

// RefreshToken stores long-lived tokens used to issue new JWTs with token rotation & revocation.
type RefreshToken struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	TokenHash string    `gorm:"size:255;not null;uniqueIndex"`
	FamilyID  string    `gorm:"size:128;index"`
	IsRevoked bool      `gorm:"not null;default:false;index"`
	ExpiresAt time.Time `gorm:"not null;index"`
	CreatedAt time.Time
}

func (RefreshToken) TableName() string { return "refresh_tokens" }

// APIKey stores a scoped long-lived API key for programmatic access.
type APIKey struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID     string `gorm:"type:uuid;not null;index"`
	Name       string `gorm:"size:100;not null"`
	KeyHash    string `gorm:"size:255;not null;uniqueIndex"` // bcrypt hash of the full key
	KeyPrefix  string `gorm:"size:16;not null"`              // First 8 chars shown in UI
	Scopes     string `gorm:"type:text;not null"`            // JSON array of scopes
	LastUsedAt *time.Time
	ExpiresAt  *time.Time `gorm:"index"`
	IsActive   bool       `gorm:"default:true"`
	CreatedAt  time.Time
}

func (APIKey) TableName() string { return "api_keys" }

// OnboardingStep tracks first-run checklist completion per user.
type OnboardingStep struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string `gorm:"type:uuid;not null;index:idx_onboarding,unique"`
	StepKey     string `gorm:"size:64;not null;index:idx_onboarding,unique"` // e.g. "complete_profile", "book_first_session"
	CompletedAt *time.Time
	CreatedAt   time.Time
}

func (OnboardingStep) TableName() string { return "onboarding_steps" }

// SkillEndorsement captures peer/mentee endorsements for a mentor's skills.
type SkillEndorsement struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID  string    `gorm:"type:uuid;not null;index:idx_mentor_endorser_skill,unique"`
	MenteeID  string    `gorm:"type:uuid;not null;index:idx_mentor_endorser_skill,unique"`
	Skill     string    `gorm:"size:100;not null;index:idx_mentor_endorser_skill,unique"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SkillEndorsement) TableName() string { return "skill_endorsements" }

// MentorApplication captures applications to become an approved mentor.
type MentorApplication struct {
	ID                string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID            string     `gorm:"type:uuid;not null;index"`
	Status            string     `gorm:"size:32;not null;default:pending"` // 'pending', 'approved', 'rejected'
	Motivation        string     `gorm:"type:text;not null"`
	ExperienceSummary string     `gorm:"type:text"`
	LinkedInURL       string     `gorm:"size:255"`
	ResumeURL         string     `gorm:"size:512"`
	CurrentRole       string     `gorm:"column:applicant_role;size:255;default:''"`
	Company           string     `gorm:"size:255;default:''"`
	ReferenceContact  string     `gorm:"size:255;default:''"`
	HourlyRateCents   int64      `gorm:"default:0"`
	MinNotice         string     `gorm:"size:64;default:''"`
	WeeklyCommitment  string     `gorm:"size:128;default:''"`
	PayoutAccount     string     `gorm:"size:255;default:''"`
	MentoringAreas    string     `gorm:"type:text;default:''"`
	MentoringStyle    string     `gorm:"type:text;default:''"`
	KYCDocumentID     string     `gorm:"size:128;default:''"`
	ReviewNote        string     `gorm:"type:text"`
	ReviewedBy        *string    `gorm:"type:uuid"`
	ReviewedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (a *MentorApplication) BeforeCreate(tx *gorm.DB) error {
	if a.ReviewedBy != nil && *a.ReviewedBy == "" {
		a.ReviewedBy = nil
	}
	return nil
}

func (a *MentorApplication) BeforeSave(tx *gorm.DB) error {
	if a.ReviewedBy != nil && *a.ReviewedBy == "" {
		a.ReviewedBy = nil
	}
	return nil
}

func (MentorApplication) TableName() string { return "mentor_applications" }

// Role defines an administrative, system, or custom access role.
type Role struct {
	ID          string       `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string       `gorm:"size:128;not null"`
	Slug        string       `gorm:"size:64;uniqueIndex;not null"`
	Description string       `gorm:"type:text"`
	IsSystem    bool         `gorm:"default:false;not null"`
	CreatedAt   time.Time    `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time    `gorm:"default:CURRENT_TIMESTAMP"`
	Permissions []Permission `gorm:"many2many:role_permissions;"`
}

func (Role) TableName() string { return "roles" }

// Permission represents a named system capability or authorization action.
type Permission struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Code        string    `gorm:"size:128;uniqueIndex;not null"`
	Domain      string    `gorm:"size:64;index;not null"`
	Description string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (Permission) TableName() string { return "permissions" }

// RolePermission links roles to their allowed permissions.
type RolePermission struct {
	RoleID       string `gorm:"type:uuid;primaryKey"`
	PermissionID string `gorm:"type:uuid;primaryKey"`
}

func (RolePermission) TableName() string { return "role_permissions" }

// UserRole assigns a dynamic role to a user with optional time-bounded expiration.
type UserRole struct {
	ID         string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID     string     `gorm:"type:uuid;not null;index"`
	RoleID     string     `gorm:"type:uuid;not null;index"`
	AssignedBy string     `gorm:"type:uuid;not null"`
	ExpiresAt  *time.Time `gorm:"index"`
	CreatedAt  time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
}

func (UserRole) TableName() string { return "user_roles" }

// UserStreak records daily and consecutive learning activity.
type UserStreak struct {
	ID                string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID            string     `gorm:"type:uuid;not null;uniqueIndex"`
	CurrentStreakDays int        `gorm:"default:0;not null"`
	LongestStreakDays int        `gorm:"default:0;not null"`
	LastActiveDate    *time.Time `gorm:"index"`
	TotalSessions     int        `gorm:"default:0;not null"`
	UpdatedAt         time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
}

func (UserStreak) TableName() string { return "user_streaks" }

// UserAchievement records milestone rewards earned by users.
type UserAchievement struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string    `gorm:"type:uuid;not null;index"`
	Slug        string    `gorm:"size:64;not null"`
	Title       string    `gorm:"size:128;not null"`
	Description string    `gorm:"type:text"`
	IconEmoji   string    `gorm:"size:32;default:'🏆'"`
	UnlockedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (UserAchievement) TableName() string { return "user_achievements" }

// UserStrike tracks disciplinary warnings and sanctions issued to users.
type UserStrike struct {
	ID          string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string     `gorm:"type:uuid;not null;index"`
	IssuedBy    string     `gorm:"type:uuid;not null"`
	StrikeLevel int        `gorm:"not null"` // 1: Warning, 2: Shadowban, 3: Suspension, 4: Permanent Ban
	Reason      string     `gorm:"type:text;not null"`
	ActionTaken string     `gorm:"size:64;not null"`
	ExpiresAt   *time.Time `gorm:"index"`
	IsActive    bool       `gorm:"default:true;index"`
	CreatedAt   time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt   time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
}

func (UserStrike) TableName() string { return "user_strikes" }
