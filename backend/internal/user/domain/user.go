package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrUserNotFound          = errors.New("user not found")
	ErrProfileNotFound       = errors.New("profile not found")
	ErrInvalidResetToken     = errors.New("invalid or expired reset token")
	ErrInvalidVerifyToken    = errors.New("invalid or expired email verification token")
	ErrInvalidRefreshToken   = errors.New("invalid or expired refresh token")
	ErrPasswordTooShort      = errors.New("password must be at least 10 characters with upper, digit and special character")
	ErrWrongCurrentPassword  = errors.New("current password is incorrect")
	ErrInvalidMFACode        = errors.New("invalid 6-digit MFA code")
	ErrApplicationNotFound   = errors.New("mentor application not found")
)

type User struct {
	ID                   string     `json:"id"`
	Email                string     `json:"email"`
	PasswordHash         string     `json:"-"`
	Role                 string     `json:"role"`
	IsActive             bool       `json:"is_active"`
	OAuthProvider        string     `json:"oauth_provider,omitempty"`
	OAuthID              string     `json:"oauth_id,omitempty"`
	MFASecret            string     `json:"-"`
	IsMFAEnabled         bool       `json:"is_mfa_enabled"`
	EmailVerifiedAt      *time.Time `json:"email_verified_at,omitempty"`
	TermsVersion         string     `json:"terms_version,omitempty"`
	TermsAcceptedAt      *time.Time `json:"terms_accepted_at,omitempty"`
	CreatedAt            time.Time  `json:"created_at"`
	UpdatedAt            time.Time  `json:"updated_at"`
	FirstName            string     `json:"first_name,omitempty"`
	LastName             string     `json:"last_name,omitempty"`
	AvatarURL            string     `json:"avatar_url,omitempty"`
	Industry             string     `json:"industry,omitempty"`
	ExperienceLevel      string     `json:"experience_level,omitempty"`
	IsMentorApproved     bool       `json:"is_mentor_approved"`
	PurpleBadgeActive    bool       `json:"purple_badge_active"`
	ProfileComplete      bool       `json:"profile_complete"`
	HasMentorApplication bool       `json:"has_mentor_application"`
	ApplicationStatus    string     `json:"application_status,omitempty"`
}

type EmailVerificationToken struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type RefreshToken struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	TokenHash string    `json:"-"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

type Profile struct {
	ID                          string    `json:"id"`
	UserID                      string    `json:"user_id"`
	FirstName                   string    `json:"first_name"`
	LastName                    string    `json:"last_name"`
	Bio                         string    `json:"bio"`
	AvatarURL                   string    `json:"avatar_url,omitempty"`
	Industry                    string    `json:"industry"`
	ExperienceLevel             string    `json:"experience_level"`
	Skills                      string    `json:"skills"`
	HourlyRateCents             int64     `json:"hourly_rate_cents"`
	Timezone                    string    `json:"timezone"`
	Languages                   string    `json:"languages"`
	LinkedInURL                 string    `json:"linkedin_url"`
	GitHubURL                   string    `json:"github_url"`
	AverageRating               float64   `json:"average_rating"`
	ReviewCount                 int       `json:"review_count"`
	NotificationEmail           bool      `json:"notification_email"`
	NotificationInApp           bool      `json:"notification_in_app"`
	NotificationReminders       bool      `json:"notification_reminders"`
	NotificationMessages        bool      `json:"notification_messages"`
	NotificationAnnouncements   bool      `json:"notification_announcements"`
	IsMentorApproved            bool      `json:"is_mentor_approved"`
	IsAcceptingMentees          bool      `json:"is_accepting_mentees"`
	PurpleBadgeStatus           string     `json:"purple_badge_status"`
	PurpleBadgeActive           bool       `json:"purple_badge_active"`
	PurpleBadgeCertURL          string     `json:"purple_badge_cert_url,omitempty"`
	PurpleBadgeNotes            string     `json:"purple_badge_notes,omitempty"`
	PurpleBadgePaidAt           *time.Time `json:"purple_badge_paid_at,omitempty"`
	PurpleBadgeExpiresAt        *time.Time `json:"purple_badge_expires_at,omitempty"`
	ProfileCompleteness         int       `json:"profile_completeness"`
	UITheme                     string    `json:"ui_theme,omitempty"`
	Locale                      string    `json:"locale,omitempty"`
	IsRTL                       bool      `json:"is_rtl"`
	CategoryRatingCommunication float64   `json:"category_rating_communication,omitempty"`
	CategoryRatingExpertise     float64   `json:"category_rating_expertise,omitempty"`
	CategoryRatingPreparedness  float64   `json:"category_rating_preparedness,omitempty"`
	CategoryRatingValue         float64   `json:"category_rating_value,omitempty"`
	Endorsements                []SkillEndorsement `json:"endorsements,omitempty"`
	CreatedAt                   time.Time `json:"created_at"`
	UpdatedAt                   time.Time `json:"updated_at"`
}

type SkillEndorsement struct {
	ID        string    `json:"id"`
	MentorID  string    `json:"mentor_id"`
	MenteeID  string    `json:"mentee_id"`
	Skill     string    `json:"skill"`
	CreatedAt time.Time `json:"created_at"`
}

type MentorApplication struct {
	ID                string     `json:"id"`
	UserID            string     `json:"user_id"`
	ApplicantName     string     `json:"applicant_name,omitempty"`
	ApplicantEmail    string     `json:"applicant_email,omitempty"`
	Status            string     `json:"status"` // 'pending', 'approved', 'rejected'
	Motivation        string     `json:"motivation"`
	ExperienceSummary string     `json:"experience_summary"`
	LinkedInURL       string     `json:"linkedin_url"`
	ResumeURL         string     `json:"resume_url"`
	CurrentRole       string     `json:"current_role,omitempty"`
	Company           string     `json:"company,omitempty"`
	ReferenceContact  string     `json:"reference_contact,omitempty"`
	HourlyRateCents   int64      `json:"hourly_rate_cents,omitempty"`
	MinNotice         string     `json:"min_notice,omitempty"`
	WeeklyCommitment  string     `json:"weekly_commitment,omitempty"`
	PayoutAccount     string     `json:"payout_account,omitempty"`
	MentoringAreas    string     `json:"mentoring_areas,omitempty"`
	MentoringStyle    string     `json:"mentoring_style,omitempty"`
	KYCDocumentID     string     `json:"kyc_document_id,omitempty"`
	ReviewNote        string     `json:"review_note,omitempty"`
	ReviewedBy        string     `json:"reviewed_by,omitempty"`
	ReviewedAt        *time.Time `json:"reviewed_at,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

type ApplyMentorRequest struct {
	Motivation        string `json:"motivation"`
	ExperienceSummary string `json:"experience_summary"`
	LinkedInURL       string `json:"linkedin_url"`
	ResumeURL         string `json:"resume_url"`
	CurrentRole       string `json:"current_role"`
	Company           string `json:"company"`
	ReferenceContact  string `json:"reference_contact"`
	HourlyRateCents   int64  `json:"hourly_rate_cents"`
	MinNotice         string `json:"min_notice"`
	WeeklyCommitment  string `json:"weekly_commitment"`
	PayoutAccount     string `json:"payout_account"`
	MentoringAreas    string `json:"mentoring_areas"`
	MentoringStyle    string `json:"mentoring_style"`
	KYCDocumentID     string `json:"kyc_document_id"`
}

type ReviewApplicationRequest struct {
	Status     string `json:"status"` // 'approved', 'rejected'
	ReviewNote string `json:"review_note"`
}

type UserActivity struct {
	ID         string    `json:"id"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   string    `json:"target_id"`
	Details    string    `json:"details"`
	IPAddress  string    `json:"ip_address"`
	CreatedAt  time.Time `json:"created_at"`
}

type PasswordResetToken struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	TokenHash string     `json:"-"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
}

type RegisterRequest struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	Role            string `json:"role"` // default mentee
	FirstName       string `json:"first_name"`
	LastName        string `json:"last_name"`
	TermsVersion    string `json:"terms_version,omitempty"`
	TermsAcceptedAt string `json:"terms_accepted_at,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	MFACode  string `json:"mfa_code,omitempty"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email"`
}

type ResetPasswordRequest struct {
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type MFASetupResponse struct {
	Secret    string `json:"secret"`
	QRCodeURL string `json:"qr_code_url"`
}

type MFAVerifyRequest struct {
	Code string `json:"code"`
}

type VerifyEmailRequest struct {
	Token string `json:"token"`
}

type OAuthLoginRequest struct {
	Provider  string `json:"provider"` // google, github, linkedin
	OAuthID   string `json:"oauth_id"`
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
	Code      string `json:"code,omitempty"`
	IDToken   string `json:"id_token,omitempty"`
}

type UpdateProfileRequest struct {
	FirstName          string `json:"first_name"`
	LastName           string `json:"last_name"`
	Bio                string `json:"bio"`
	Industry           string `json:"industry"`
	ExperienceLevel    string `json:"experience_level"`
	Skills             string `json:"skills"`
	HourlyRateCents    int64  `json:"hourly_rate_cents"`
	Timezone           string `json:"timezone"`
	Languages          string `json:"languages"`
	LinkedInURL        string `json:"linkedin_url"`
	GitHubURL          string `json:"github_url"`
	IsAcceptingMentees *bool  `json:"is_accepting_mentees,omitempty"`
}

type UpdateSettingsRequest struct {
	NotificationEmail         *bool   `json:"notification_email,omitempty"`
	NotificationInApp         *bool   `json:"notification_in_app,omitempty"`
	NotificationReminders     *bool   `json:"notification_reminders,omitempty"`
	NotificationMessages      *bool   `json:"notification_messages,omitempty"`
	NotificationAnnouncements *bool   `json:"notification_announcements,omitempty"`
	Timezone                  *string `json:"timezone,omitempty"`
	Languages                 *string `json:"languages,omitempty"`
	IsAcceptingMentees        *bool   `json:"is_accepting_mentees,omitempty"`
}

type AuthResponse struct {
	Token        string   `json:"token,omitempty"`
	RefreshToken string   `json:"refresh_token,omitempty"`
	User         *User    `json:"user,omitempty"`
	Profile      *Profile `json:"profile,omitempty"`
	RequiresMFA  bool     `json:"requires_mfa,omitempty"`
}

type UIPreferencesRequest struct {
	UITheme *string `json:"ui_theme,omitempty"`
	Locale  *string `json:"locale,omitempty"`
	IsRTL   *bool   `json:"is_rtl,omitempty"`
}

type OnboardingStepDTO struct {
	StepKey     string     `json:"step_key"`
	Title       string     `json:"title"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

type OnboardingChecklist struct {
	UserID        string              `json:"user_id"`
	TotalSteps    int                 `json:"total_steps"`
	CompletedSteps int                `json:"completed_steps"`
	Steps         []OnboardingStepDTO `json:"steps"`
}

type UserRepository interface {
	CreateUser(ctx context.Context, u *User) error
	GetUserByID(ctx context.Context, id string) (*User, error)
	GetUserByEmail(ctx context.Context, email string) (*User, error)
	GetUserByOAuth(ctx context.Context, provider, oauthID string) (*User, error)
	CreateOAuthUser(ctx context.Context, u *User, p *Profile) error
	CreateProfile(ctx context.Context, p *Profile) error
	GetProfileByUserID(ctx context.Context, userID string) (*Profile, error)
	UpdateProfile(ctx context.Context, userID string, req *UpdateProfileRequest) error
	UpdateAvatar(ctx context.Context, userID, avatarURL string) error
	UpdateSettings(ctx context.Context, userID string, req *UpdateSettingsRequest) error
	UpdateUIPreferences(ctx context.Context, userID string, req *UIPreferencesRequest) error
	CreatePasswordResetToken(ctx context.Context, token *PasswordResetToken) error
	GetPasswordResetToken(ctx context.Context, tokenHash string) (*PasswordResetToken, error)
	MarkPasswordResetTokenUsed(ctx context.Context, id string) error
	UpdatePassword(ctx context.Context, userID, newPasswordHash string) error
	CreateEmailVerificationToken(ctx context.Context, token *EmailVerificationToken) error
	VerifyEmailByToken(ctx context.Context, tokenHash string) error
	SetMFA(ctx context.Context, userID, secret string, enabled bool) error
	DeleteUser(ctx context.Context, userID string) error
	CreateRefreshToken(ctx context.Context, token *RefreshToken) error
	GetRefreshToken(ctx context.Context, tokenHash string) (*RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
	RevokeAllRefreshTokens(ctx context.Context, userID string) error

	// Endorsements & Applications & Activity
	EndorseSkill(ctx context.Context, mentorID, menteeID, skill string) error
	GetEndorsements(ctx context.Context, mentorID string) ([]SkillEndorsement, error)
	CreateApplication(ctx context.Context, app *MentorApplication) error
	GetApplicationByUserID(ctx context.Context, userID string) (*MentorApplication, error)
	GetApplicationByID(ctx context.Context, id string) (*MentorApplication, error)
	UpdateApplication(ctx context.Context, id, status, reviewNote, reviewedBy string) error
	ListApplications(ctx context.Context, status string) ([]MentorApplication, error)
	GetUserActivity(ctx context.Context, userID string, limit int) ([]UserActivity, error)

	// Onboarding steps
	GetCompletedOnboardingSteps(ctx context.Context, userID string) ([]string, error)
	CompleteOnboardingStep(ctx context.Context, userID, stepKey string) error

	// Streaks & Achievements
	GetOrCreateStreak(ctx context.Context, userID string) (*StreakDTO, error)
	RecordDailyCheckIn(ctx context.Context, userID string) (*StreakDTO, error)
	GetAchievements(ctx context.Context, userID string) ([]AchievementDTO, error)
	UnlockAchievement(ctx context.Context, userID, slug, title, desc, emoji string) error
	ExportUserArchive(ctx context.Context, userID string) (*UserArchiveExport, error)

	// Purple Verification Badge
	GetPurpleBadgeFeeCents(ctx context.Context) (int64, error)
	SetPurpleBadgeFeeCents(ctx context.Context, feeCents int64) error
	SubmitPurpleBadge(ctx context.Context, userID, certURL, notes string) error
	WithdrawPurpleBadge(ctx context.Context, userID string) error
	PayPurpleBadge(ctx context.Context, userID string, feeCents int64) error
	ListPurpleBadgeRequests(ctx context.Context, status string) ([]PurpleBadgeRequestItem, error)
	ReviewPurpleBadge(ctx context.Context, adminID, mentorID, status, notes string) error
}

type PurpleBadgeStatusDTO struct {
	Status     string     `json:"status"`
	Active     bool       `json:"active"`
	CertURL    string     `json:"cert_url,omitempty"`
	Notes      string     `json:"notes,omitempty"`
	FeeCents   int64      `json:"fee_cents"`
	PaidCents  int64      `json:"paid_cents"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
}

type SubmitPurpleBadgeRequest struct {
	CertURL string `json:"cert_url"`
	Notes   string `json:"notes,omitempty"`
}

type ReviewPurpleBadgeRequest struct {
	Action string `json:"action"` // "approve" or "reject"
	Notes  string `json:"notes,omitempty"`
}

type SetPurpleBadgeFeeRequest struct {
	FeeCents int64 `json:"fee_cents"`
}

type PurpleBadgeRequestItem struct {
	UserID     string     `json:"user_id"`
	Email      string     `json:"email"`
	FirstName  string     `json:"first_name"`
	LastName   string     `json:"last_name"`
	Status     string     `json:"status"`
	CertURL    string     `json:"cert_url"`
	Notes      string     `json:"notes"`
	FeeCents   int64      `json:"fee_cents"`
	PaidCents  int64      `json:"paid_cents"`
	PaidAt     *time.Time `json:"paid_at,omitempty"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	ReviewedAt *time.Time `json:"reviewed_at,omitempty"`
}

type StreakDTO struct {
	UserID            string     `json:"user_id"`
	CurrentStreakDays int        `json:"current_streak_days"`
	LongestStreakDays int        `json:"longest_streak_days"`
	LastActiveDate    *time.Time `json:"last_active_date"`
	TotalSessions     int        `json:"total_sessions"`
}

type AchievementDTO struct {
	ID          string    `json:"id"`
	Slug        string    `json:"slug"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	IconEmoji   string    `json:"icon_emoji"`
	UnlockedAt  time.Time `json:"unlocked_at"`
}

type UserArchiveExport struct {
	ExportedAt   time.Time        `json:"exported_at"`
	User         User             `json:"user"`
	Profile      *Profile         `json:"profile,omitempty"`
	Streak       *StreakDTO       `json:"streak,omitempty"`
	Achievements []AchievementDTO `json:"achievements"`
	Activities   []UserActivity   `json:"recent_activity"`
}

type UserUsecase interface {
	Register(ctx context.Context, req *RegisterRequest) (*User, error)
	Login(ctx context.Context, req *LoginRequest) (*AuthResponse, error)
	RefreshToken(ctx context.Context, req *RefreshTokenRequest) (*AuthResponse, error)
	Logout(ctx context.Context, req *LogoutRequest) error
	OAuthLogin(ctx context.Context, req *OAuthLoginRequest) (*AuthResponse, error)
	PasskeyLogin(ctx context.Context, email string) (*AuthResponse, error)
	GetMe(ctx context.Context, userID string) (*User, error)
	GetProfile(ctx context.Context, userID string) (*Profile, error)
	UpdateProfile(ctx context.Context, userID string, req *UpdateProfileRequest) error
	UpdateAvatar(ctx context.Context, userID, avatarURL string) error
	UpdateSettings(ctx context.Context, userID string, req *UpdateSettingsRequest) error
	UpdateUIPreferences(ctx context.Context, userID string, req *UIPreferencesRequest) error
	ForgotPassword(ctx context.Context, req *ForgotPasswordRequest) (string, error)
	ResetPassword(ctx context.Context, req *ResetPasswordRequest) error
	ChangePassword(ctx context.Context, userID string, req *ChangePasswordRequest) error
	SetupMFA(ctx context.Context, userID string) (*MFASetupResponse, error)
	VerifyMFA(ctx context.Context, userID string, req *MFAVerifyRequest) error
	SendEmailVerification(ctx context.Context, userID string) error
	ResendVerificationByEmail(ctx context.Context, email string) error
	VerifyEmail(ctx context.Context, req *VerifyEmailRequest) error
	DeleteAccount(ctx context.Context, userID string) error
	SwitchRole(ctx context.Context, userID, targetRole string) (*AuthResponse, error)

	// Endorsements, Applications & Activity
	EndorseSkill(ctx context.Context, mentorID, menteeID, skill string) error
	SubmitMentorApplication(ctx context.Context, userID string, req *ApplyMentorRequest) (*MentorApplication, error)
	GetMyApplication(ctx context.Context, userID string) (*MentorApplication, error)
	ReviewMentorApplication(ctx context.Context, adminID, appID string, req *ReviewApplicationRequest) error
	ListMentorApplications(ctx context.Context, status string) ([]MentorApplication, error)
	GetUserActivity(ctx context.Context, userID string) ([]UserActivity, error)

	// Onboarding
	GetOnboardingChecklist(ctx context.Context, userID string) (*OnboardingChecklist, error)
	CompleteOnboardingStep(ctx context.Context, userID, stepKey string) error

	// Streaks, Achievements & GDPR Archive
	GetStreak(ctx context.Context, userID string) (*StreakDTO, error)
	RecordDailyCheckIn(ctx context.Context, userID string) (*StreakDTO, error)
	GetAchievements(ctx context.Context, userID string) ([]AchievementDTO, error)
	ExportUserArchive(ctx context.Context, userID string) (*UserArchiveExport, error)

	// Purple Verification Badge
	GetMyPurpleBadge(ctx context.Context, userID string) (*PurpleBadgeStatusDTO, error)
	SubmitPurpleBadge(ctx context.Context, userID string, req *SubmitPurpleBadgeRequest) (*PurpleBadgeStatusDTO, error)
	WithdrawPurpleBadge(ctx context.Context, userID string) (*PurpleBadgeStatusDTO, error)
	PayPurpleBadge(ctx context.Context, userID string) (*PurpleBadgeStatusDTO, error)
	ListPurpleBadgeRequests(ctx context.Context, status string) ([]PurpleBadgeRequestItem, error)
	ReviewPurpleBadge(ctx context.Context, adminID, mentorID string, req *ReviewPurpleBadgeRequest) error
	GetPurpleBadgeFee(ctx context.Context) (int64, error)
	SetPurpleBadgeFee(ctx context.Context, feeCents int64) error
}
