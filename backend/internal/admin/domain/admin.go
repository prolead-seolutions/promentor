package domain

import (
	"context"
	"errors"
	"time"

	"promentor/pkg/models"
)

// ErrUserNotFound is returned when an admin looks up a user that does not exist.
var ErrUserNotFound = errors.New("user not found")

// AdminUserStats summarises a user's platform activity for the admin detail page.
type AdminUserStats struct {
	SessionsAsMentee    int64 `json:"sessions_as_mentee"`
	SessionsAsMentor    int64 `json:"sessions_as_mentor"`
	CompletedSessions   int64 `json:"completed_sessions"`
	ActiveRefreshTokens int64 `json:"active_login_sessions"`
}

// AdminUserDetail is the full record shown on the admin user detail page.
type AdminUserDetail struct {
	ID              string                 `json:"id"`
	Email           string                 `json:"email"`
	Role            string                 `json:"role"`
	IsActive        bool                   `json:"is_active"`
	EmailVerifiedAt *time.Time             `json:"email_verified_at"`
	IsMFAEnabled    bool                   `json:"is_mfa_enabled"`
	OAuthProvider   string                 `json:"oauth_provider,omitempty"`
	TermsVersion    string                 `json:"terms_version,omitempty"`
	TermsAcceptedAt *time.Time             `json:"terms_accepted_at,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	Profile         map[string]interface{} `json:"profile"`
	Application     map[string]interface{} `json:"mentor_application,omitempty"`
	Stats           AdminUserStats         `json:"stats"`
}

type PlatformStats struct {
	TotalUsers           int   `json:"total_users"`
	TotalMentors         int   `json:"total_mentors"`
	TotalMentees         int   `json:"total_mentees"`
	TotalSessions        int   `json:"total_sessions"`
	ActiveDisputes       int   `json:"active_disputes"`
	TotalEscrowHeldCents int64 `json:"total_escrow_held_cents"`
}

type AdminUserItem struct {
	ID                     string    `json:"id"`
	Email                  string    `json:"email"`
	Role                   string    `json:"role"`
	IsActive               bool      `json:"is_active"`
	FirstName              string    `json:"first_name"`
	LastName               string    `json:"last_name"`
	Industry               string    `json:"industry"`
	IsMentorApproved       bool      `json:"is_mentor_approved"`
	IsShadowbanned         bool      `json:"is_shadowbanned"`
	CommissionRateOverride *float64  `json:"commission_rate_override,omitempty"`
	EmailVerifiedAt        *time.Time `json:"email_verified_at"`
	CreatedAt              time.Time `json:"created_at"`
}

type AuditLogItem struct {
	ID         string    `json:"id"`
	ActorID    string    `json:"actor_id"`
	Action     string    `json:"action"`
	TargetType string    `json:"target_type"`
	TargetID   string    `json:"target_id"`
	Details    string    `json:"details"`
	IPAddress  string    `json:"ip_address"`
	CreatedAt  time.Time `json:"created_at"`
}

type CreateSubscriptionPlanRequest struct {
	Name          string   `json:"name"`
	Slug          string   `json:"slug"`
	Description   string   `json:"description"`
	AmountCents   int64    `json:"amount_cents"`
	Currency      string   `json:"currency"`
	Interval      string   `json:"interval"` // 'month' or 'year'
	IntervalCount int      `json:"interval_count"`
	Features      []string `json:"features"`
}

type SubscriptionPlanDTO struct {
	ID              string    `json:"id"`
	Name            string    `json:"name"`
	Slug            string    `json:"slug"`
	Description     string    `json:"description"`
	AmountCents     int64     `json:"amount_cents"`
	Currency        string    `json:"currency"`
	Interval        string    `json:"interval"`
	IntervalCount   int       `json:"interval_count"`
	StripeProductID string    `json:"stripe_product_id"`
	StripePriceID   string    `json:"stripe_price_id"`
	IsActive        bool      `json:"is_active"`
	Features        []string  `json:"features"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type UpdateUserStatusRequest struct {
	IsActive bool `json:"is_active"`
}

type VerifyMentorRequest struct {
	IsApproved bool `json:"is_approved"`
}

type ShadowbanRequest struct {
	IsShadowbanned bool `json:"is_shadowbanned"`
}

type CommissionOverrideRequest struct {
	Rate float64 `json:"rate"` // e.g. 0.10 for 10%
}

type WalletAdjustmentRequest struct {
	AmountCents int64  `json:"amount_cents"`
	Reason      string `json:"reason"`
}

type MaintenanceModeRequest struct {
	Enabled       bool   `json:"enabled"`
	BannerMessage string `json:"banner_message"`
}

type MentorQualityMetrics struct {
	MentorID          string  `json:"mentor_id"`
	AverageRating     float64 `json:"average_rating"`
	TotalReviews      int     `json:"total_reviews"`
	CompletedSessions int     `json:"completed_sessions"`
	CancelledSessions int     `json:"cancelled_sessions"`
	CancellationRate  float64 `json:"cancellation_rate"`
	ResponseTimeMins  int     `json:"response_time_mins"`
	QualityScore      int     `json:"quality_score"` // 0-100 score
}

type FinancialOverview struct {
	TotalGMVCents             int64 `json:"total_gmv_cents"`
	TotalPlatformFeesCents    int64 `json:"total_platform_fees_cents"`
	TotalEscrowHeldCents      int64 `json:"total_escrow_held_cents"`
	TotalPayoutsReleasedCents int64 `json:"total_payouts_released_cents"`
	ActiveSubscriptions       int   `json:"active_subscriptions"`
}

type SystemHealthReport struct {
	Status           string    `json:"status"`
	DatabasePingMs   int64     `json:"database_ping_ms"`
	OpenConnections  int       `json:"open_connections"`
	InUseConnections int       `json:"in_use_connections"`
	IdleConnections  int       `json:"idle_connections"`
	PendingOutbox    int64     `json:"pending_outbox_events"`
	DeadLetterOutbox int64     `json:"dead_letter_outbox_events"`
	MaintenanceMode  bool      `json:"maintenance_mode"`
	MaintenanceMsg   string    `json:"maintenance_message,omitempty"`
	CheckedAt        time.Time `json:"checked_at"`
}

// FlaggedContentItem is a content item that has been flagged for admin review.
type FlaggedContentItem struct {
	ID         string    `json:"id"`
	AuthorID   string    `json:"author_id"`
	Title      string    `json:"title"`
	Type       string    `json:"type"`
	FlagReason string    `json:"flag_reason"`
	CreatedAt  time.Time `json:"created_at"`
}

// FlaggedReviewItem is a review that has been flagged for admin review.
type FlaggedReviewItem struct {
	ID         string    `json:"id"`
	SessionID  string    `json:"session_id"`
	ReviewerID string    `json:"reviewer_id"`
	RevieweeID string    `json:"reviewee_id"`
	Rating     int       `json:"rating"`
	Comment    string    `json:"comment"`
	FlagReason string    `json:"flag_reason"`
	CreatedAt  time.Time `json:"created_at"`
}

type ResolveFlagRequest struct {
	Action string `json:"action"` // "clear" | "delete"
}

type AwardBadgeRequest struct {
	BadgeID string `json:"badge_id"`
}

type BroadcastAnnouncementRequest struct {
	TargetRole string `json:"target_role"` // "all", "mentor", "mentee"
	Title      string `json:"title"`
	Message    string `json:"message"`
	SendEmail  bool   `json:"send_email"`
}

type ArbitrateDisputeRequest struct {
	Resolution    string `json:"resolution"` // "refund_mentee", "payout_mentor", "split"
	AdminNotes    string `json:"admin_notes"`
	RefundPercent int    `json:"refund_percent"` // 0-100 for split
}

type BatchProcessPayoutsRequest struct {
	PayoutIDs []string `json:"payout_ids"`
}

type FeatureFlagItem struct {
	Key         string    `json:"key"`
	Value       string    `json:"value"`
	Enabled     bool      `json:"enabled"`
	Description string    `json:"description"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UpdateFeatureFlagRequest struct {
	Value       string `json:"value"`
	Enabled     bool   `json:"enabled"`
	Description string `json:"description"`
}

type SecurityPolicyConfig struct {
	EnforceMFAForMentors bool     `json:"enforce_mfa_for_mentors"`
	AllowedAdminCIDRs    []string `json:"allowed_admin_cidrs"`
	MaxLoginAttempts     int      `json:"max_login_attempts"`
	SessionTimeoutMins   int      `json:"session_timeout_mins"`
}

type ExportReportRequest struct {
	DatasetType string     `json:"dataset_type"` // "users", "sessions", "payments", "audit_logs"
	Format      string     `json:"format"`       // "csv", "json"
	StartDate   *time.Time `json:"start_date,omitempty"`
	EndDate     *time.Time `json:"end_date,omitempty"`
}

type ExportReportResponse struct {
	Filename    string `json:"filename"`
	ContentType string `json:"content_type"`
	Data        string `json:"data"`
}

// ── Next-Gen Domain Types ─────────────────────────────────────────────────────

type CategoryPricingRuleItem struct {
	ID                 string    `json:"id"`
	Category           string    `json:"category"`
	PlatformFeePercent float64   `json:"platform_fee_percent"`
	MinHourlyRateCents int64     `json:"min_hourly_rate_cents"`
	MaxHourlyRateCents int64     `json:"max_hourly_rate_cents"`
	IsActive           bool      `json:"is_active"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type SaveCategoryPricingRuleRequest struct {
	Category           string  `json:"category"`
	PlatformFeePercent float64 `json:"platform_fee_percent"`
	MinHourlyRateCents int64   `json:"min_hourly_rate_cents"`
	MaxHourlyRateCents int64   `json:"max_hourly_rate_cents"`
	IsActive           bool    `json:"is_active"`
}

type MarketingCampaignItem struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	TargetAudience string     `json:"target_audience"`
	Subject        string     `json:"subject"`
	Body           string     `json:"body"`
	Channel        string     `json:"channel"`
	Status         string     `json:"status"`
	ScheduledAt    *time.Time `json:"scheduled_at,omitempty"`
	SentAt         *time.Time `json:"sent_at,omitempty"`
	SentCount      int        `json:"sent_count"`
	CreatedBy      string     `json:"created_by"`
	CreatedAt      time.Time  `json:"created_at"`
}

type CreateMarketingCampaignRequest struct {
	Name           string     `json:"name"`
	TargetAudience string     `json:"target_audience"`
	Subject        string     `json:"subject"`
	Body           string     `json:"body"`
	Channel        string     `json:"channel"`
	ScheduledAt    *time.Time `json:"scheduled_at,omitempty"`
}

type FraudAlertItem struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	RiskScore int       `json:"risk_score"`
	Reason    string    `json:"reason"`
	Status    string    `json:"status"`
	Metadata  string    `json:"metadata"`
	CreatedAt time.Time `json:"created_at"`
}

type ScheduledSpotlightItem struct {
	ID        string     `json:"id"`
	MentorID  string     `json:"mentor_id"`
	Category  string     `json:"category"`
	Rank      int        `json:"rank"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedBy string     `json:"created_by"`
	CreatedAt time.Time  `json:"created_at"`
}

type ScheduleSpotlightRequest struct {
	MentorID  string     `json:"mentor_id"`
	Category  string     `json:"category"`
	Rank      int        `json:"rank"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type PurgeCacheRequest struct {
	CacheKey string `json:"cache_key"` // "all", "mentor_search", "badges", "spotlight", "pricing"
}

type SystemBackupItem struct {
	ID           string    `json:"id"`
	SnapshotType string    `json:"snapshot_type"`
	SizeMB       float64   `json:"size_mb"`
	Status       string    `json:"status"`
	Location     string    `json:"location"`
	CreatedBy    string    `json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}

// RBAC & Dynamic Permission DTOs
type RoleItem struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description"`
	IsSystem    bool      `json:"is_system"`
	Permissions []string  `json:"permissions"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CreateRoleRequest struct {
	Name        string   `json:"name"`
	Slug        string   `json:"slug"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type UpdateRoleRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Permissions []string `json:"permissions"`
}

type PermissionItem struct {
	ID          string    `json:"id"`
	Code        string    `json:"code"`
	Domain      string    `json:"domain"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

type AssignUserRoleRequest struct {
	RoleID    string     `json:"role_id"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
}

type UserRoleItem struct {
	ID         string     `json:"id"`
	UserID     string     `json:"user_id"`
	RoleID     string     `json:"role_id"`
	RoleName   string     `json:"role_name"`
	RoleSlug   string     `json:"role_slug"`
	AssignedBy string     `json:"assigned_by"`
	ExpiresAt  *time.Time `json:"expires_at,omitempty"`
	CreatedAt  time.Time  `json:"created_at"`
}

// ── User 360° Timeline DTOs ───────────────────────────────────────────────────

type TimelineEventItem struct {
	Type      string    `json:"type"` // "account_created", "session", "payment", "review", "dispute", "strike", "audit"
	Title     string    `json:"title"`
	Details   string    `json:"details"`
	Timestamp time.Time `json:"timestamp"`
	Metadata  string    `json:"metadata,omitempty"`
}

type UserTimelineDTO struct {
	User          AdminUserItem       `json:"user"`
	Strikes       []UserStrikeItem    `json:"strikes"`
	Events        []TimelineEventItem `json:"events"`
	TotalSessions int                 `json:"total_sessions"`
	TotalPayments int64               `json:"total_payments_cents"`
}

// ── Disciplinary Strikes & Warnings DTOs ──────────────────────────────────────

type UserStrikeItem struct {
	ID          string     `json:"id"`
	UserID      string     `json:"user_id"`
	IssuedBy    string     `json:"issued_by"`
	StrikeLevel int        `json:"strike_level"`
	Reason      string     `json:"reason"`
	ActionTaken string     `json:"action_taken"`
	ExpiresAt   *time.Time `json:"expires_at,omitempty"`
	IsActive    bool       `json:"is_active"`
	CreatedAt   time.Time  `json:"created_at"`
}

type IssueStrikeRequest struct {
	StrikeLevel int    `json:"strike_level"` // 1: Warning, 2: Shadowban, 3: Suspend (14d), 4: Ban
	Reason      string `json:"reason"`
	ExpiresDays int    `json:"expires_days,omitempty"`
}

// ── Promotional Coupons DTOs ─────────────────────────────────────────────────

type AdminCouponItem struct {
	ID            string     `json:"id"`
	Code          string     `json:"code"`
	DiscountType  string     `json:"discount_type"` // "percentage", "fixed"
	DiscountValue int64      `json:"discount_value"`
	MaxUses       int        `json:"max_uses"`
	UsesCount     int        `json:"uses_count"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	IsActive      bool       `json:"is_active"`
	CreatedAt     time.Time  `json:"created_at"`
}

type CreateAdminCouponRequest struct {
	Code          string     `json:"code"`
	DiscountType  string     `json:"discount_type"` // "percentage", "fixed"
	DiscountValue int64      `json:"discount_value"`
	MaxUses       int        `json:"max_uses"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
}

type UpdateAdminCouponRequest struct {
	DiscountType  string     `json:"discount_type"`
	DiscountValue int64      `json:"discount_value"`
	MaxUses       int        `json:"max_uses"`
	IsActive      bool       `json:"is_active"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
}

// ── Outbox DLQ DTOs ──────────────────────────────────────────────────────────

type OutboxEventItem struct {
	ID          string     `json:"id"`
	EventType   string     `json:"event_type"`
	Payload     string     `json:"payload"`
	Status      string     `json:"status"`
	RetryCount  int        `json:"retry_count"`
	LastError   string     `json:"last_error,omitempty"`
	NextRetryAt *time.Time `json:"next_retry_at,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
}

// ── Tax Summary Reports DTOs ─────────────────────────────────────────────────

type MentorTaxSummaryItem struct {
	MentorID         string `json:"mentor_id"`
	MentorEmail      string `json:"mentor_email"`
	MentorName       string `json:"mentor_name"`
	Country          string `json:"country"`
	GrossVolumeCents int64  `json:"gross_volume_cents"`
	PlatformFeeCents int64  `json:"platform_fee_cents"`
	NetPayoutCents   int64  `json:"net_payout_cents"`
	Form1099Required bool   `json:"form_1099_required"` // >= $600
	VATApplicable    bool   `json:"vat_applicable"`
}

type TaxReportSummary struct {
	TaxYear           int                    `json:"tax_year"`
	TotalGrossCents   int64                  `json:"total_gross_cents"`
	TotalNetPayouts   int64                  `json:"total_net_payouts_cents"`
	TotalPlatformFees int64                  `json:"total_platform_fees_cents"`
	MentorsCount      int                    `json:"mentors_count"`
	Mentors           []MentorTaxSummaryItem `json:"mentors"`
	GeneratedAt       time.Time              `json:"generated_at"`
}

type AdminRepository interface {
	GetPlatformStats(ctx context.Context) (*PlatformStats, error)
	ListUsers(ctx context.Context, query, role string, limit, offset int) ([]AdminUserItem, int64, error)
	SetUserActive(ctx context.Context, userID string, isActive bool) error
	GetUserDetail(ctx context.Context, userID string) (*AdminUserDetail, error)
	SetUserEmailVerified(ctx context.Context, userID string) (*time.Time, error)
	VerifyMentor(ctx context.Context, mentorID string, isApproved bool) error
	GetAuditLogs(ctx context.Context, limit, offset int) ([]AuditLogItem, int64, error)
	LogAction(ctx context.Context, log *AuditLogItem) error

	// Governance & Security
	RevokeAllUserSessions(ctx context.Context, userID string) error
	ForcePasswordReset(ctx context.Context, userID string) error
	GDPRDataErasure(ctx context.Context, userID string) error
	ShadowbanUser(ctx context.Context, userID string, shadowban bool) error

	// Mentor QA & Commission
	UpdateMentorCommissionRate(ctx context.Context, mentorID string, rate float64) error
	GetMentorQualityMetrics(ctx context.Context, mentorID string) (*MentorQualityMetrics, error)
	AwardMentorBadge(ctx context.Context, mentorID, badgeID string) error

	// Financial & Escrow Operations
	ForceReleaseEscrow(ctx context.Context, sessionID string) error
	ForceRefundEscrow(ctx context.Context, sessionID string) error
	AdjustUserWallet(ctx context.Context, userID string, amountCents int64, reason string) error
	GetFinancialOverview(ctx context.Context) (*FinancialOverview, error)
	BatchProcessPayouts(ctx context.Context, payoutIDs []string) (int, error)

	// Dispute Arbitration
	ArbitrateDispute(ctx context.Context, disputeID, resolution, adminNotes string, refundPercent int) error

	// Broadcast & Communications
	BroadcastAnnouncement(ctx context.Context, targetRole, title, message string, sendEmail bool) (int, error)

	// Feature Flags & Security Policies
	ListFeatureFlags(ctx context.Context) ([]FeatureFlagItem, error)
	SetFeatureFlag(ctx context.Context, key, value string, enabled bool, desc string) error
	GetSecurityPolicy(ctx context.Context) (*SecurityPolicyConfig, error)
	UpdateSecurityPolicy(ctx context.Context, cfg *SecurityPolicyConfig) error

	// Data Export
	ExportDataset(ctx context.Context, datasetType string, start, end *time.Time) ([]byte, string, error)

	// Pricing Rules
	ListCategoryPricingRules(ctx context.Context) ([]CategoryPricingRuleItem, error)
	SaveCategoryPricingRule(ctx context.Context, rule *CategoryPricingRuleItem) error
	DeleteCategoryPricingRule(ctx context.Context, id string) error

	// Marketing Campaigns
	CreateMarketingCampaign(ctx context.Context, camp *MarketingCampaignItem) error
	ListMarketingCampaigns(ctx context.Context, limit, offset int) ([]MarketingCampaignItem, int64, error)

	// Subscription Plans & Stripe Sync
	CreateSubscriptionPlan(ctx context.Context, plan *models.SubscriptionPlan) error
	ListSubscriptionPlans(ctx context.Context, activeOnly bool) ([]models.SubscriptionPlan, error)
	UpdateSubscriptionPlanStatus(ctx context.Context, id string, isActive bool) (*models.SubscriptionPlan, error)

	// Fraud & Risk Alerts
	ListFraudAlerts(ctx context.Context, limit, offset int) ([]FraudAlertItem, int64, error)
	DismissFraudAlert(ctx context.Context, alertID string) error

	// Marketplace Spotlights
	ScheduleSpotlightMentor(ctx context.Context, spot *ScheduledSpotlightItem) error
	ListScheduledSpotlights(ctx context.Context) ([]ScheduledSpotlightItem, error)

	// System Ops & Backups
	PurgeCacheKey(ctx context.Context, cacheKey string) error
	TriggerSystemBackup(ctx context.Context, adminID, snapshotType string) (*SystemBackupItem, error)
	ListSystemBackups(ctx context.Context, limit, offset int) ([]SystemBackupItem, int64, error)
	GetSystemHealth(ctx context.Context) (*SystemHealthReport, error)
	SetMaintenanceMode(ctx context.Context, enabled bool, banner string) error
	RetryDeadLetterEvent(ctx context.Context, eventID string) error

	// Moderation queue
	ListFlaggedContent(ctx context.Context, limit, offset int) ([]FlaggedContentItem, int64, error)
	ResolveFlaggedContent(ctx context.Context, contentID, action string) error
	ListFlaggedReviews(ctx context.Context, limit, offset int) ([]FlaggedReviewItem, int64, error)
	ResolveFlaggedReview(ctx context.Context, reviewID, action string) error

	// Dynamic RBAC & Permissions
	ListRoles(ctx context.Context) ([]RoleItem, error)
	CreateRole(ctx context.Context, role *RoleItem) error
	GetRole(ctx context.Context, roleID string) (*RoleItem, error)
	UpdateRole(ctx context.Context, roleID string, req *UpdateRoleRequest) (*RoleItem, error)
	DeleteRole(ctx context.Context, roleID string) error
	ListAllPermissions(ctx context.Context) ([]PermissionItem, error)
	AssignRoleToUser(ctx context.Context, userRole *UserRoleItem) error
	RevokeRoleFromUser(ctx context.Context, userID, roleID string) error
	GetUserRoles(ctx context.Context, userID string) ([]UserRoleItem, error)

	// User 360° Timeline & Investigation
	GetUserTimeline(ctx context.Context, userID string) (*UserTimelineDTO, error)

	// Disciplinary Strikes
	CreateUserStrike(ctx context.Context, strike *UserStrikeItem) error
	ListUserStrikes(ctx context.Context, userID string) ([]UserStrikeItem, error)
	RevokeUserStrike(ctx context.Context, strikeID string) error

	// Promotional Coupons
	ListCoupons(ctx context.Context, limit, offset int) ([]AdminCouponItem, int64, error)
	CreateCoupon(ctx context.Context, coupon *AdminCouponItem) error
	GetCouponByID(ctx context.Context, id string) (*AdminCouponItem, error)
	UpdateCoupon(ctx context.Context, id string, req *UpdateAdminCouponRequest) (*AdminCouponItem, error)
	DeleteCoupon(ctx context.Context, id string) error

	// Outbox & DLQ Management
	ListOutboxEvents(ctx context.Context, status string, limit, offset int) ([]OutboxEventItem, int64, error)
	PurgeDeadLetterEvents(ctx context.Context) (int64, error)

	// Tax Report Generation
	GenerateTaxReport(ctx context.Context, year int) (*TaxReportSummary, error)

	// CMS & Dynamic Page Sections
	ListPublicPageSections(ctx context.Context, pageKey string) ([]PageSection, error)
	ListAdminPageSections(ctx context.Context, pageKey string) ([]PageSection, error)
	UpdatePageSection(ctx context.Context, pageKey, sectionKey string, req *UpdatePageSectionRequest) (*PageSection, error)
	ResetPageSections(ctx context.Context, pageKey string) error
}

type AdminUsecase interface {
	GetPlatformStats(ctx context.Context) (*PlatformStats, error)
	ListUsers(ctx context.Context, query, role string, limit, offset int) ([]AdminUserItem, int64, error)
	SetUserActive(ctx context.Context, adminID, userID string, isActive bool, ip string) error
	GetUserDetail(ctx context.Context, userID string) (*AdminUserDetail, error)
	VerifyUserEmail(ctx context.Context, adminID, userID, ip string) (*time.Time, error)
	VerifyMentor(ctx context.Context, adminID, mentorID string, isApproved bool, ip string) error
	GetAuditLogs(ctx context.Context, limit, offset int) ([]AuditLogItem, int64, error)

	// Governance & Security
	ImpersonateUser(ctx context.Context, adminID, targetUserID, ip string) (string, error)
	RevokeAllUserSessions(ctx context.Context, adminID, targetUserID, ip string) error
	ForcePasswordReset(ctx context.Context, adminID, targetUserID, ip string) error
	GDPRDataErasure(ctx context.Context, adminID, targetUserID, ip string) error
	ShadowbanUser(ctx context.Context, adminID, targetUserID string, shadowban bool, ip string) error

	// Mentor QA & Commission
	UpdateMentorCommissionRate(ctx context.Context, adminID, mentorID string, rate float64, ip string) error
	GetMentorQualityMetrics(ctx context.Context, mentorID string) (*MentorQualityMetrics, error)
	AwardMentorBadge(ctx context.Context, adminID, mentorID, badgeID, ip string) error

	// Financial & Escrow Operations
	ForceReleaseEscrow(ctx context.Context, adminID, sessionID, reason, ip string) error
	ForceRefundEscrow(ctx context.Context, adminID, sessionID, reason, ip string) error
	AdjustUserWallet(ctx context.Context, adminID, userID string, amountCents int64, reason, ip string) error
	GetFinancialOverview(ctx context.Context) (*FinancialOverview, error)
	BatchProcessPayouts(ctx context.Context, adminID string, payoutIDs []string, ip string) (int, error)

	// Dispute Arbitration
	ArbitrateDispute(ctx context.Context, adminID, disputeID, resolution, adminNotes string, refundPercent int, ip string) error

	// Broadcast & Communications
	BroadcastAnnouncement(ctx context.Context, adminID, targetRole, title, message string, sendEmail bool, ip string) (int, error)

	// Feature Flags & Security Policies
	ListFeatureFlags(ctx context.Context) ([]FeatureFlagItem, error)
	SetFeatureFlag(ctx context.Context, adminID, key, value string, enabled bool, desc, ip string) error
	GetSecurityPolicy(ctx context.Context) (*SecurityPolicyConfig, error)
	UpdateSecurityPolicy(ctx context.Context, adminID string, cfg *SecurityPolicyConfig, ip string) error

	// Data Export
	ExportDataset(ctx context.Context, adminID, datasetType string, start, end *time.Time, ip string) ([]byte, string, error)

	// Pricing Rules
	ListCategoryPricingRules(ctx context.Context) ([]CategoryPricingRuleItem, error)
	SaveCategoryPricingRule(ctx context.Context, adminID string, req *SaveCategoryPricingRuleRequest, ip string) error
	DeleteCategoryPricingRule(ctx context.Context, adminID, id, ip string) error

	// Marketing Campaigns
	CreateMarketingCampaign(ctx context.Context, adminID string, req *CreateMarketingCampaignRequest, ip string) error
	ListMarketingCampaigns(ctx context.Context, limit, offset int) ([]MarketingCampaignItem, int64, error)

	// Subscription Plans & Stripe Sync
	CreateSubscriptionPlan(ctx context.Context, adminID string, req *CreateSubscriptionPlanRequest, ip string) (*SubscriptionPlanDTO, error)
	ListSubscriptionPlans(ctx context.Context, activeOnly bool) ([]SubscriptionPlanDTO, error)
	ToggleSubscriptionPlanStatus(ctx context.Context, adminID, id string, isActive bool, ip string) (*SubscriptionPlanDTO, error)

	// Fraud & Risk Alerts
	ListFraudAlerts(ctx context.Context, limit, offset int) ([]FraudAlertItem, int64, error)
	DismissFraudAlert(ctx context.Context, adminID, alertID, ip string) error

	// Marketplace Spotlights
	ScheduleSpotlightMentor(ctx context.Context, adminID string, req *ScheduleSpotlightRequest, ip string) error
	ListScheduledSpotlights(ctx context.Context) ([]ScheduledSpotlightItem, error)

	// System Ops & Backups
	PurgeCacheKey(ctx context.Context, adminID, cacheKey, ip string) error
	TriggerSystemBackup(ctx context.Context, adminID, snapshotType, ip string) (*SystemBackupItem, error)
	ListSystemBackups(ctx context.Context, limit, offset int) ([]SystemBackupItem, int64, error)
	GetSystemHealth(ctx context.Context) (*SystemHealthReport, error)
	SetMaintenanceMode(ctx context.Context, adminID string, enabled bool, banner, ip string) error
	RetryDeadLetterEvent(ctx context.Context, adminID, eventID, ip string) error

	// Moderation queue
	ListFlaggedContent(ctx context.Context, limit, offset int) ([]FlaggedContentItem, int64, error)
	ResolveFlaggedContent(ctx context.Context, adminID, contentID, action, ip string) error
	ListFlaggedReviews(ctx context.Context, limit, offset int) ([]FlaggedReviewItem, int64, error)
	ResolveFlaggedReview(ctx context.Context, adminID, reviewID, action, ip string) error

	// Dynamic RBAC & Permissions
	ListRoles(ctx context.Context) ([]RoleItem, error)
	CreateRole(ctx context.Context, adminID string, req *CreateRoleRequest, ip string) (*RoleItem, error)
	GetRole(ctx context.Context, roleID string) (*RoleItem, error)
	UpdateRole(ctx context.Context, adminID, roleID string, req *UpdateRoleRequest, ip string) (*RoleItem, error)
	DeleteRole(ctx context.Context, adminID, roleID, ip string) error
	ListAllPermissions(ctx context.Context) ([]PermissionItem, error)
	AssignRoleToUser(ctx context.Context, adminID, targetUserID string, req *AssignUserRoleRequest, ip string) (*UserRoleItem, error)
	RevokeRoleFromUser(ctx context.Context, adminID, targetUserID, roleID, ip string) error
	GetUserRoles(ctx context.Context, userID string) ([]UserRoleItem, error)

	// User 360° Timeline & Investigation
	GetUserTimeline(ctx context.Context, userID string) (*UserTimelineDTO, error)

	// Disciplinary Strikes
	IssueUserStrike(ctx context.Context, adminID, targetUserID string, req *IssueStrikeRequest, ip string) (*UserStrikeItem, error)
	ListUserStrikes(ctx context.Context, targetUserID string) ([]UserStrikeItem, error)
	RevokeUserStrike(ctx context.Context, adminID, strikeID, ip string) error

	// Promotional Coupons
	ListCoupons(ctx context.Context, limit, offset int) ([]AdminCouponItem, int64, error)
	CreateCoupon(ctx context.Context, adminID string, req *CreateAdminCouponRequest, ip string) (*AdminCouponItem, error)
	UpdateCoupon(ctx context.Context, adminID, id string, req *UpdateAdminCouponRequest, ip string) (*AdminCouponItem, error)
	DeleteCoupon(ctx context.Context, adminID, id, ip string) error

	// Outbox & DLQ Management
	ListOutboxEvents(ctx context.Context, status string, limit, offset int) ([]OutboxEventItem, int64, error)
	PurgeDeadLetterEvents(ctx context.Context, adminID, ip string) (int64, error)

	// Tax Report Generation
	GenerateTaxReport(ctx context.Context, adminID string, year int, ip string) (*TaxReportSummary, error)

	// CMS & Dynamic Page Sections
	ListPublicPageSections(ctx context.Context, pageKey string) ([]PageSection, error)
	ListAdminPageSections(ctx context.Context, pageKey string) ([]PageSection, error)
	UpdatePageSection(ctx context.Context, adminID, pageKey, sectionKey string, req *UpdatePageSectionRequest, ip string) (*PageSection, error)
	ResetPageSections(ctx context.Context, adminID, pageKey string, ip string) error
}

type PageSection struct {
	ID          string    `json:"id"`
	PageKey     string    `json:"page_key"`
	SectionKey  string    `json:"section_key"`
	Title       string    `json:"title"`
	Subtitle    string    `json:"subtitle"`
	Kicker      string    `json:"kicker"`
	Badge       string    `json:"badge"`
	ContentJSON string    `json:"content_json"`
	OrderIndex  int       `json:"order_index"`
	IsActive    bool      `json:"is_active"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type UpdatePageSectionRequest struct {
	Title       *string `json:"title,omitempty"`
	Subtitle    *string `json:"subtitle,omitempty"`
	Kicker      *string `json:"kicker,omitempty"`
	Badge       *string `json:"badge,omitempty"`
	ContentJSON *string `json:"content_json,omitempty"`
	OrderIndex  *int    `json:"order_index,omitempty"`
	IsActive    *bool   `json:"is_active,omitempty"`
}
