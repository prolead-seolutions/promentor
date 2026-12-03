// Package models contains the shared GORM model definitions for ProMentor.
// These map directly to the database tables and are used by all domain repositories.
package models

import (
	"time"

	"gorm.io/gorm"
)

// User represents a registered platform user.
type User struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email           string `gorm:"uniqueIndex;not null"`
	PasswordHash    string `gorm:"column:password_hash"`
	Role            string `gorm:"not null;default:mentee"` // 'mentee', 'mentor', 'admin'
	IsActive        bool   `gorm:"not null;default:true"`
	OAuthProvider   string `gorm:"column:oauth_provider;size:32"` // 'google', 'github', 'linkedin'
	OAuthID         string `gorm:"column:oauth_id;size:128;index"`
	MFASecret       string `gorm:"size:128"`
	IsMFAEnabled    bool   `gorm:"default:false"`
	EmailVerifiedAt *time.Time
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
	IsMentorApproved            bool     `gorm:"default:false"`
	IsAcceptingMentees          bool     `gorm:"default:true"`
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

// FavoriteMentor records bookmarking of mentors by mentees.
type FavoriteMentor struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID  string `gorm:"type:uuid;not null;index:idx_mentee_mentor,unique"`
	MentorID  string `gorm:"type:uuid;not null;index:idx_mentee_mentor,unique"`
	CreatedAt time.Time
}

func (FavoriteMentor) TableName() string { return "favorite_mentors" }

// Availability represents a mentor's recurring weekly availability slot.
type Availability struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID  string `gorm:"type:uuid;not null;index"`
	DayOfWeek int    `gorm:"not null"` // 0=Sunday … 6=Saturday
	StartTime string `gorm:"type:time;not null"`
	EndTime   string `gorm:"type:time;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Availability) TableName() string { return "availability" }

// AvailabilitySetting stores governor and calendar preferences for a mentor.
type AvailabilitySetting struct {
	ID                 string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID           string `gorm:"type:uuid;not null;uniqueIndex"`
	Timezone           string `gorm:"size:64;default:UTC"`
	MinNoticeHours     int    `gorm:"default:24"`
	BookingWindowWeeks int    `gorm:"default:4"`
	MaxPerDay          int    `gorm:"default:3"`
	BufferMinutes      int    `gorm:"default:15"`
	IsAcceptingMentees bool   `gorm:"default:true"`
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (AvailabilitySetting) TableName() string { return "availability_settings" }

// AvailabilityOverride stores date-specific blackout dates or custom hours (e.g. vacation, holidays).
type AvailabilityOverride struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID      string `gorm:"type:uuid;not null;index:idx_avail_override"`
	Date          string `gorm:"type:date;not null;index:idx_avail_override"` // YYYY-MM-DD
	IsUnavailable bool   `gorm:"default:true"`
	StartTime     string `gorm:"size:16"`
	EndTime       string `gorm:"size:16"`
	Reason        string `gorm:"size:255"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (AvailabilityOverride) TableName() string { return "availability_overrides" }

// Session represents a scheduled mentorship session.
type Session struct {
	ID                 string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID           string `gorm:"type:uuid;not null;index"`
	MentorID           string `gorm:"type:uuid;not null;index"`
	SessionDate        string `gorm:"type:date;not null;index:idx_mentor_date_time"`
	StartTime          string `gorm:"type:time;not null;index:idx_mentor_date_time"`
	EndTime            string `gorm:"type:time;not null;index:idx_mentor_date_time"`
	Timezone           string `gorm:"size:64;default:UTC"`
	Status             string `gorm:"not null;default:pending;index"`   // 'pending', 'scheduled', 'completed', 'cancelled', 'rescheduled'
	BookingStatus      string `gorm:"size:32;default:pending_approval"` // 'confirmed', 'pending_approval', 'rejected'
	IsInstantBook      bool   `gorm:"default:false"`
	IsIntro            bool   `gorm:"default:false"`
	IntroRateCents     int64  `gorm:"default:0"`
	Topic              string `gorm:"size:255"`
	Notes              string `gorm:"type:text"`
	MeetingLink        string `gorm:"size:255"`
	RecordingURL       string `gorm:"size:512"`
	CancellationReason string `gorm:"type:text"`
	CancelledAt        *time.Time
	RefundAmountCents  int64   `gorm:"default:0"`
	RescheduledFromID  *string `gorm:"type:uuid"`
	RescheduleReason   string  `gorm:"type:text"`
	Capacity           int     `gorm:"default:1"`
	BufferMinutes      int     `gorm:"default:0"`
	IsRecurring        bool    `gorm:"default:false"`
	RecurringGroupID   *string `gorm:"type:uuid;index"`
	GoalStatus         string  `gorm:"size:64;default:pending"`
	IsReminded         bool    `gorm:"default:false;index"`
	ReminderSentAt     *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (Session) TableName() string { return "sessions" }

func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.RescheduledFromID != nil && *s.RescheduledFromID == "" {
		s.RescheduledFromID = nil
	}
	if s.RecurringGroupID != nil && *s.RecurringGroupID == "" {
		s.RecurringGroupID = nil
	}
	return nil
}

func (s *Session) BeforeSave(tx *gorm.DB) error {
	if s.RescheduledFromID != nil && *s.RescheduledFromID == "" {
		s.RescheduledFromID = nil
	}
	if s.RecurringGroupID != nil && *s.RecurringGroupID == "" {
		s.RecurringGroupID = nil
	}
	return nil
}

// SessionParticipant supports group / cohort sessions.
type SessionParticipant struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string    `gorm:"type:uuid;not null;index"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	Status    string    `gorm:"size:32;not null;default:registered"` // 'registered', 'attended', 'cancelled'
	JoinedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SessionParticipant) TableName() string { return "session_participants" }

// RecurringSession tracks recurring scheduled session series.
type RecurringSession struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID    string `gorm:"type:uuid;not null;index"`
	MenteeID    string `gorm:"type:uuid;not null;index"`
	DayOfWeek   int    `gorm:"not null"`
	StartTime   string `gorm:"type:time;not null"`
	EndTime     string `gorm:"type:time;not null"`
	TotalWeeks  int    `gorm:"not null"`
	CurrentWeek int    `gorm:"default:1"`
	Status      string `gorm:"size:32;not null;default:active"` // 'active', 'completed', 'cancelled'
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (RecurringSession) TableName() string { return "recurring_sessions" }

// SessionGoal tracks objectives agreed for a mentorship session.
type SessionGoal struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID   string `gorm:"type:uuid;not null;index"`
	GoalText    string `gorm:"type:text;not null"`
	MenteeScore int    `gorm:"default:0"` // 1-5 score post-session
	MentorScore int    `gorm:"default:0"` // 1-5 score post-session
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (SessionGoal) TableName() string { return "session_goals" }

// SessionPrework stores pre-session agendas, documents, and questions.
type SessionPrework struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID  string `gorm:"type:uuid;not null;uniqueIndex"`
	AgendaJSON string `gorm:"type:text"`
	Notes      string `gorm:"type:text"`
	Status     string `gorm:"size:32;default:draft"` // 'draft', 'submitted', 'reviewed'
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (SessionPrework) TableName() string { return "session_preworks" }

// SessionNote stores shared collaborative notes during/after sessions.
type SessionNote struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string `gorm:"type:uuid;not null;index"`
	AuthorID  string `gorm:"type:uuid;not null;index"`
	Content   string `gorm:"type:text;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (SessionNote) TableName() string { return "session_notes" }

// SessionVector stores dense vector representations of notes and key topics for pgvector search.
type SessionVector struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID       string `gorm:"type:uuid;not null;index"`
	ChunkText       string `gorm:"type:text;not null"`
	EmbeddingVector string `gorm:"type:text;not null"` // Serialized vector or pgvector vector column
	CreatedAt       time.Time
}

func (SessionVector) TableName() string { return "session_vectors" }

// CancellationPolicy defines mentor-specific cancellation rules.
type CancellationPolicy struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID         string `gorm:"type:uuid;not null;uniqueIndex"`
	NoticeHours      int    `gorm:"not null;default:24"`
	RefundPercentage int    `gorm:"not null;default:100"`
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (CancellationPolicy) TableName() string { return "cancellation_policies" }

// Badge defines platform achievements, credentials, and honors.
type Badge struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string `gorm:"size:100;not null;uniqueIndex"`
	Description string `gorm:"type:text"`
	Icon        string `gorm:"size:255"`
	CreatedAt   time.Time
}

func (Badge) TableName() string { return "badges" }

// MentorBadge maps badges awarded to mentors.
type MentorBadge struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID  string    `gorm:"type:uuid;not null;index:idx_mentor_badge,unique"`
	BadgeID   string    `gorm:"type:uuid;not null;index:idx_mentor_badge,unique"`
	AwardedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	AwardedBy string    `gorm:"type:uuid"`
}

func (MentorBadge) TableName() string { return "mentor_badges" }

// MentorRelationship records multi-session relationships and stats.
type MentorRelationship struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID        string `gorm:"type:uuid;not null;index:idx_rel_pair,unique"`
	MenteeID        string `gorm:"type:uuid;not null;index:idx_rel_pair,unique"`
	TotalSessions   int    `gorm:"default:0"`
	TotalSpendCents int64  `gorm:"default:0"`
	FirstSessionAt  *time.Time
	LastSessionAt   *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (MentorRelationship) TableName() string { return "mentor_relationships" }

// Message represents a chat message between two users.
type Message struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SenderID       string `gorm:"type:uuid;not null;index"`
	ReceiverID     string `gorm:"type:uuid;not null;index"`
	Content        string `gorm:"type:text;not null"`
	AttachmentURL  string `gorm:"size:512"`
	AttachmentType string `gorm:"size:64"`
	Read           bool   `gorm:"not null;default:false"`
	ReadAt         *time.Time
	CreatedAt      time.Time
}

func (Message) TableName() string { return "messages" }

// MessageReaction stores emoji reactions on messages.
type MessageReaction struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MessageID string    `gorm:"type:uuid;not null;index:idx_msg_user_emoji,unique"`
	UserID    string    `gorm:"type:uuid;not null;index:idx_msg_user_emoji,unique"`
	Emoji     string    `gorm:"size:32;not null;index:idx_msg_user_emoji,unique"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (MessageReaction) TableName() string { return "message_reactions" }

// Payment represents a financial transaction or escrow for a session.
type Payment struct {
	ID                 string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID          string  `gorm:"type:uuid;not null;index"`
	MenteeID           string  `gorm:"type:uuid;not null;index"`
	MentorID           string  `gorm:"type:uuid;not null;index"`
	AmountCents        int64   `gorm:"not null"`
	PlatformFeeCents   int64   `gorm:"default:0"`
	MentorPayoutCents  int64   `gorm:"default:0"`
	Currency           string  `gorm:"size:8;not null;default:USD"`
	Status             string  `gorm:"not null;default:pending"` // 'pending', 'held_in_escrow', 'released', 'refunded', 'failed'
	PaymentIntentID    string  `gorm:"size:128;index"`
	StripeCustomerID   string  `gorm:"size:128;index"`
	CouponID           string  `gorm:"type:uuid"`
	DiscountCents      int64   `gorm:"default:0"`
	TaxCents           int64   `gorm:"default:0"`
	TaxRate            float64 `gorm:"default:0.0"`
	IsGift             bool    `gorm:"default:false"`
	GiftRecipientEmail string  `gorm:"size:255"`
	GiftToken          string  `gorm:"size:128;index"`
	EscrowUntil        *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (Payment) TableName() string { return "payments" }

// Coupon represents discount vouchers and promotions.
type Coupon struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Code          string `gorm:"size:64;not null;uniqueIndex"`
	DiscountType  string `gorm:"size:32;not null;default:percentage"` // 'percentage', 'fixed'
	DiscountValue int64  `gorm:"not null"`                            // percentage or cents
	MaxUses       int    `gorm:"default:0"`                           // 0 = unlimited
	UsesCount     int    `gorm:"default:0"`
	ExpiresAt     *time.Time
	IsActive      bool `gorm:"default:true"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (Coupon) TableName() string { return "coupons" }

// CouponRedemption tracks usage of coupons by users.
type CouponRedemption struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CouponID      string    `gorm:"type:uuid;not null;index"`
	UserID        string    `gorm:"type:uuid;not null;index"`
	PaymentID     string    `gorm:"type:uuid;not null"`
	DiscountCents int64     `gorm:"not null"`
	CreatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CouponRedemption) TableName() string { return "coupon_redemptions" }

// SessionGift tracks gifted sessions awaiting redemption.
type SessionGift struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	PayerID          string `gorm:"type:uuid;not null;index"`
	RecipientEmail   string `gorm:"size:255;not null"`
	RedemptionToken  string `gorm:"size:128;not null;uniqueIndex"`
	PaymentID        string `gorm:"type:uuid;not null"`
	Status           string `gorm:"size:32;default:pending"` // 'pending', 'redeemed', 'expired'
	RedeemedByUserID string `gorm:"type:uuid"`
	RedeemedAt       *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (SessionGift) TableName() string { return "session_gifts" }

// ReferralCode represents personal invite links for users.
type ReferralCode struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string `gorm:"type:uuid;not null;uniqueIndex"`
	Code        string `gorm:"size:64;not null;uniqueIndex"`
	CreditCents int64  `gorm:"default:1000"` // $10 standard credit
	CreatedAt   time.Time
}

func (ReferralCode) TableName() string { return "referral_codes" }

// Referral records invited signups and credit distribution.
type Referral struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ReferrerID     string `gorm:"type:uuid;not null;index"`
	ReferredUserID string `gorm:"type:uuid;not null;uniqueIndex"`
	Code           string `gorm:"size:64;not null"`
	Status         string `gorm:"size:32;default:pending"` // 'pending', 'rewarded'
	RewardGranted  bool   `gorm:"default:false"`
	CreatedAt      time.Time
}

func (Referral) TableName() string { return "referrals" }

// Payout records withdrawals to mentor bank/PayPal accounts.
type Payout struct {
	ID                string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID          string `gorm:"type:uuid;not null;index"`
	AmountCents       int64  `gorm:"not null"`
	Currency          string `gorm:"size:8;not null;default:USD"`
	Status            string `gorm:"size:32;not null;default:pending"` // 'pending', 'processing', 'completed', 'failed'
	PayoutMethod      string `gorm:"size:32;not null"`                 // 'stripe_connect', 'paypal', 'bank_transfer'
	PayoutDestination string `gorm:"size:255;not null"`
	StripeTransferID  string `gorm:"size:128;index"`
	CreatedAt         time.Time
	ProcessedAt       *time.Time
}

func (Payout) TableName() string { return "payouts" }

// Subscription represents a recurring subscription for premium tiers.
type Subscription struct {
	ID                   string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID               string    `gorm:"type:uuid;not null;uniqueIndex"`
	Tier                 string    `gorm:"size:32;not null;default:free"` // 'free', 'premium_monthly', 'premium_annual'
	Status               string    `gorm:"size:32;not null;default:active"`
	StripeCustomerID     string    `gorm:"size:128;index"`
	StripeSubscriptionID string    `gorm:"size:128;index"`
	CurrentPeriodEnd     time.Time `gorm:"not null"`
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

func (Subscription) TableName() string { return "subscriptions" }

// NewsletterSubscriber represents an email subscribed to the weekly digest.
type NewsletterSubscriber struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email     string `gorm:"size:255;not null;uniqueIndex"`
	Source    string `gorm:"size:64;default:'footer'"`
	Status    string `gorm:"size:32;default:'active'"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (NewsletterSubscriber) TableName() string { return "newsletter_subscribers" }

// SubscriptionPlan represents a platform recurring subscription tier synced with Stripe.
type SubscriptionPlan struct {
	ID              string         `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name            string         `gorm:"size:128;not null" json:"name"`
	Slug            string         `gorm:"size:64;uniqueIndex;not null" json:"slug"`
	Description     string         `gorm:"type:text" json:"description"`
	AmountCents     int64          `gorm:"not null" json:"amount_cents"`
	Currency        string         `gorm:"size:8;not null;default:'usd'" json:"currency"`
	Interval        string         `gorm:"size:16;not null;default:'month'" json:"interval"`
	IntervalCount   int            `gorm:"not null;default:1" json:"interval_count"`
	StripeProductID string         `gorm:"size:128;index" json:"stripe_product_id"`
	StripePriceID   string         `gorm:"size:128;index" json:"stripe_price_id"`
	IsActive        bool           `gorm:"default:true;index" json:"is_active"`
	Features        []string       `gorm:"serializer:json" json:"features"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`
}

func (SubscriptionPlan) TableName() string { return "subscription_plans" }

// Review represents a post-session rating and comment.
type Review struct {
	ID                  string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID           string `gorm:"type:uuid;not null;index:idx_session_reviewer,unique"`
	ReviewerID          string `gorm:"type:uuid;not null;index:idx_session_reviewer,unique"`
	RevieweeID          string `gorm:"type:uuid;not null;index"`
	Rating              int    `gorm:"not null;check:rating >= 1 AND rating <= 5"`
	RatingCommunication int    `gorm:"default:5"`
	RatingExpertise     int    `gorm:"default:5"`
	RatingPreparedness  int    `gorm:"default:5"`
	RatingValue         int    `gorm:"default:5"`
	Comment             string `gorm:"type:text"`
	MentorReply         string `gorm:"type:text"`
	MentorRepliedAt     *time.Time
	IsVerified          bool   `gorm:"default:true"`
	VideoTestimonialURL string `gorm:"size:512"`
	IsFlagged           bool   `gorm:"default:false"`
	FlagReason          string `gorm:"type:text"`
	CreatedAt           time.Time
	UpdatedAt           time.Time
}

func (Review) TableName() string { return "reviews" }

// ResponseTemplate provides curated canned replies with vector embeddings for vector matching.
type ResponseTemplate struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Category        string `gorm:"size:64;not null;index"`
	Title           string `gorm:"size:255;not null"`
	TemplateText    string `gorm:"type:text;not null"`
	EmbeddingVector string `gorm:"type:text"` // Serialized vector representation for pgvector
	CreatedAt       time.Time
}

func (ResponseTemplate) TableName() string { return "response_templates" }

// Content represents an article, workshop, or discussion post.
type Content struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorID   string `gorm:"type:uuid;not null;index"`
	Title      string `gorm:"size:255;not null"`
	Body       string `gorm:"type:text;not null"`
	Type       string `gorm:"size:50;not null;default:article"` // 'article', 'discussion', 'webinar', 'workshop'
	Category   string `gorm:"size:100;default:general;index"`
	Tags       string `gorm:"size:255"`
	LikesCount int    `gorm:"default:0"`
	IsFlagged  bool   `gorm:"default:false"`
	FlagReason string `gorm:"type:text"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (Content) TableName() string { return "content" }

// ContentSeries groups ordered articles/workshops into courses or roadmaps.
type ContentSeries struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorID    string `gorm:"type:uuid;not null;index"`
	Title       string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`
	Slug        string `gorm:"size:255;not null;uniqueIndex"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (ContentSeries) TableName() string { return "content_series" }

// SeriesItem maps content items into a series in ordered sequence.
type SeriesItem struct {
	ID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SeriesID   string    `gorm:"type:uuid;not null;index:idx_series_content,unique"`
	ContentID  string    `gorm:"type:uuid;not null;index:idx_series_content,unique"`
	OrderIndex int       `gorm:"not null;default:0"`
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SeriesItem) TableName() string { return "series_items" }

// ContentBookmark tracks saved articles and workshops for users.
type ContentBookmark struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index:idx_user_content_bm,unique"`
	ContentID string    `gorm:"type:uuid;not null;index:idx_user_content_bm,unique"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (ContentBookmark) TableName() string { return "content_bookmarks" }

// ContentLike records upvotes on content items.
type ContentLike struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index:idx_user_content_like,unique"`
	ContentID string    `gorm:"type:uuid;not null;index:idx_user_content_like,unique"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (ContentLike) TableName() string { return "content_likes" }

// Comment represents a reply or discussion on a Content item.
type Comment struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ContentID string `gorm:"type:uuid;not null;index"`
	AuthorID  string `gorm:"type:uuid;not null;index"`
	Body      string `gorm:"type:text;not null"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Comment) TableName() string { return "comments" }

// Question represents a community Q&A question post.
type Question struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AuthorID  string `gorm:"type:uuid;not null;index"`
	Title     string `gorm:"size:255;not null"`
	Body      string `gorm:"type:text;not null"`
	Tags      string `gorm:"size:255"`
	Upvotes   int    `gorm:"default:0"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Question) TableName() string { return "questions" }

// Answer represents a community answer to a Question.
type Answer struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	QuestionID string `gorm:"type:uuid;not null;index"`
	AuthorID   string `gorm:"type:uuid;not null;index"`
	Body       string `gorm:"type:text;not null"`
	IsAccepted bool   `gorm:"default:false"`
	Upvotes    int    `gorm:"default:0"`
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

func (Answer) TableName() string { return "answers" }

// Notification represents an in-app alert for a user.
type Notification struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string `gorm:"type:uuid;not null;index"`
	Type      string `gorm:"size:64;not null"`
	Title     string `gorm:"size:255;not null"`
	Message   string `gorm:"type:text;not null"`
	Data      string `gorm:"type:text"`
	IsRead    bool   `gorm:"not null;default:false"`
	CreatedAt time.Time
}

func (Notification) TableName() string { return "notifications" }

// PushSubscription stores Web Push API registration credentials for users.
type PushSubscription struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	Endpoint  string    `gorm:"type:text;not null;uniqueIndex"`
	P256dhKey string    `gorm:"size:255;not null"`
	AuthKey   string    `gorm:"size:255;not null"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (PushSubscription) TableName() string { return "push_subscriptions" }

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
	ID                string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID            string `gorm:"type:uuid;not null;index"`
	Status            string `gorm:"size:32;not null;default:pending"` // 'pending', 'approved', 'rejected'
	Motivation        string `gorm:"type:text;not null"`
	ExperienceSummary string `gorm:"type:text"`
	LinkedInURL       string `gorm:"size:255"`
	ResumeURL         string `gorm:"size:512"`
	ReviewNote        string `gorm:"type:text"`
	ReviewedBy        string `gorm:"type:uuid"`
	ReviewedAt        *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

func (MentorApplication) TableName() string { return "mentor_applications" }

// AuditLog captures high-risk actions and administrative operations with tamper-proof HMAC signatures.
type AuditLog struct {
	ID            string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ActorID       string `gorm:"type:uuid;not null;index"`
	Action        string `gorm:"size:128;not null"`
	TargetType    string `gorm:"size:64;not null"`
	TargetID      string `gorm:"type:uuid;not null"`
	Details       string `gorm:"type:text"`
	IPAddress     string `gorm:"size:64"`
	HMACSignature string `gorm:"size:128"`
	CreatedAt     time.Time
}

func (AuditLog) TableName() string { return "audit_logs" }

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

// ─── Round-2 Models ───────────────────────────────────────────────────────────

// FeaturedMentor pins a mentor as a spotlight/featured listing for a category.
type FeaturedMentor struct {
	ID        string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID  string     `gorm:"type:uuid;not null;index"`
	Category  string     `gorm:"size:100;not null;index"`
	Rank      int        `gorm:"not null;default:0"`
	ExpiresAt *time.Time `gorm:"index"`
	CreatedBy string     `gorm:"type:uuid;not null"`
	CreatedAt time.Time
}

func (FeaturedMentor) TableName() string { return "featured_mentors" }

// SessionPackage defines a bundle of sessions sold by a mentor.
type SessionPackage struct {
	ID           string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID     string `gorm:"type:uuid;not null;index"`
	Title        string `gorm:"size:255;not null"`
	Description  string `gorm:"type:text"`
	SessionCount int    `gorm:"not null;default:5"`
	PriceCents   int64  `gorm:"not null"`
	Currency     string `gorm:"size:8;not null;default:USD"`
	ValidityDays int    `gorm:"not null;default:90"`
	IsActive     bool   `gorm:"default:true"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (SessionPackage) TableName() string { return "session_packages" }

// SessionCredit tracks purchased session credits in a ledger per user.
type SessionCredit struct {
	ID           string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID       string     `gorm:"type:uuid;not null;index"`
	MentorID     string     `gorm:"type:uuid;not null;index"` // Credits scoped to a specific mentor
	PackageID    string     `gorm:"type:uuid;not null"`
	CreditsTotal int        `gorm:"not null;default:0"`
	CreditsUsed  int        `gorm:"not null;default:0"`
	ExpiresAt    *time.Time `gorm:"index"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (SessionCredit) TableName() string { return "session_credits" }

// MentorWaitlist queues mentees for a fully-booked mentor.
type MentorWaitlist struct {
	ID               string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID         string     `gorm:"type:uuid;not null;index:idx_waitlist_pair,unique"`
	MentorID         string     `gorm:"type:uuid;not null;index:idx_waitlist_pair,unique"`
	ReservationUntil *time.Time // Set when notified; slot held for 2h
	Status           string     `gorm:"size:32;default:waiting"` // 'waiting', 'notified', 'booked', 'expired'
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (MentorWaitlist) TableName() string { return "mentor_waitlists" }

// ContentVector stores per-content-item embeddings for personalised feed ranking.
type ContentVector struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ContentID       string `gorm:"type:uuid;not null;uniqueIndex"`
	EmbeddingVector string `gorm:"type:text;not null"` // pgvector-format serialized vector
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (ContentVector) TableName() string { return "content_vectors" }

// QuickFeedback stores the post-session emoji micro-survey response.
type QuickFeedback struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string    `gorm:"type:uuid;not null;uniqueIndex:idx_qf_session_user"`
	UserID    string    `gorm:"type:uuid;not null;uniqueIndex:idx_qf_session_user"`
	Score     int       `gorm:"not null"` // 1=negative, 2=neutral, 3=positive
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (QuickFeedback) TableName() string { return "quick_feedbacks" }

// OnboardingStep tracks first-run checklist completion per user.
type OnboardingStep struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string `gorm:"type:uuid;not null;index:idx_onboarding,unique"`
	StepKey     string `gorm:"size:64;not null;index:idx_onboarding,unique"` // e.g. "complete_profile", "book_first_session"
	CompletedAt *time.Time
	CreatedAt   time.Time
}

func (OnboardingStep) TableName() string { return "onboarding_steps" }

// Dispute records a formal dispute opened by a session participant.
type Dispute struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID   string `gorm:"type:uuid;not null;index"`
	OpenedBy    string `gorm:"type:uuid;not null;index"`
	Reason      string `gorm:"size:128;not null"`
	Evidence    string `gorm:"type:text"`
	Status      string `gorm:"size:32;not null;default:open"` // 'open', 'under_review', 'resolved_mentor', 'resolved_mentee', 'dismissed'
	AdminNote   string `gorm:"type:text"`
	ResolvedBy  string `gorm:"type:uuid"`
	ResolvedAt  *time.Time
	RefundCents int64 `gorm:"default:0"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (Dispute) TableName() string { return "disputes" }

// IdentityVerification stores document upload and review status per user.
type IdentityVerification struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string `gorm:"type:uuid;not null;uniqueIndex"`
	DocumentURL string `gorm:"size:512;not null"`
	DocType     string `gorm:"size:64;not null"`                 // 'passport', 'drivers_license', 'national_id'
	Status      string `gorm:"size:32;not null;default:pending"` // 'pending', 'approved', 'rejected'
	ReviewNote  string `gorm:"type:text"`
	ReviewedBy  string `gorm:"type:uuid"`
	ReviewedAt  *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (IdentityVerification) TableName() string { return "identity_verifications" }

// RecordingConsent tracks explicit recording consent per session participant.
type RecordingConsent struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string    `gorm:"type:uuid;not null;index:idx_rec_consent,unique"`
	UserID    string    `gorm:"type:uuid;not null;index:idx_rec_consent,unique"`
	Consented bool      `gorm:"not null;default:false"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt time.Time
}

func (RecordingConsent) TableName() string { return "recording_consents" }

// Report represents a platform abuse report on any entity type.
type Report struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ReporterID string `gorm:"type:uuid;not null;index"`
	EntityType string `gorm:"size:64;not null"` // 'user', 'message', 'review', 'content'
	EntityID   string `gorm:"type:uuid;not null;index"`
	Reason     string `gorm:"size:128;not null"`
	Details    string `gorm:"type:text"`
	Status     string `gorm:"size:32;not null;default:pending"` // 'pending', 'resolved', 'dismissed'
	ResolvedBy string `gorm:"type:uuid"`
	ResolvedAt *time.Time
	CreatedAt  time.Time
}

func (Report) TableName() string { return "reports" }

// Organisation represents a B2B company account.
type Organisation struct {
	ID           string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OwnerID      string `gorm:"type:uuid;not null;index"`
	Name         string `gorm:"size:255;not null"`
	BillingEmail string `gorm:"size:255;not null"`
	SeatCount    int    `gorm:"not null;default:10"`
	Domain       string `gorm:"size:255;index"` // e.g. "acme.com" for SSO
	IsActive     bool   `gorm:"default:true"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (Organisation) TableName() string { return "organisations" }

// OrgMember maps users to organisations with roles.
type OrgMember struct {
	ID             string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID          string    `gorm:"type:uuid;not null;index:idx_org_member,unique"`
	UserID         string    `gorm:"type:uuid;not null;index:idx_org_member,unique"`
	Role           string    `gorm:"size:32;not null;default:member"` // 'owner', 'admin', 'member'
	CreditAllotted int       `gorm:"default:0"`
	CreditUsed     int       `gorm:"default:0"`
	JoinedAt       time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (OrgMember) TableName() string { return "org_members" }

// LearningPath defines an ordered roadmap of series and session types for orgs.
type LearningPath struct {
	ID          string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrgID       string `gorm:"type:uuid;not null;index"`
	CreatedBy   string `gorm:"type:uuid;not null"`
	Title       string `gorm:"size:255;not null"`
	Description string `gorm:"type:text"`
	IsPublic    bool   `gorm:"default:false"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (LearningPath) TableName() string { return "learning_paths" }

// LearningPathStep is an individual item within a LearningPath.
type LearningPathStep struct {
	ID         string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	PathID     string `gorm:"type:uuid;not null;index"`
	StepType   string `gorm:"size:32;not null"`   // 'series', 'session', 'content'
	RefID      string `gorm:"type:uuid;not null"` // ID of the referenced entity
	Title      string `gorm:"size:255;not null"`
	OrderIndex int    `gorm:"not null;default:0"`
	CreatedAt  time.Time
}

func (LearningPathStep) TableName() string { return "learning_path_steps" }

// LearningPathEnrolment tracks a user's enrolment and progress in a path.
type LearningPathEnrolment struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	PathID         string `gorm:"type:uuid;not null;index:idx_path_enrol,unique"`
	UserID         string `gorm:"type:uuid;not null;index:idx_path_enrol,unique"`
	StepsCompleted int    `gorm:"default:0"`
	TotalSteps     int    `gorm:"default:0"`
	CompletedAt    *time.Time
	EnrolledAt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (LearningPathEnrolment) TableName() string { return "learning_path_enrolments" }

// Webhook stores a registered outbound webhook endpoint.
type Webhook struct {
	ID        string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string `gorm:"type:uuid;not null;index"`
	URL       string `gorm:"size:512;not null"`
	Secret    string `gorm:"size:255;not null"`  // HMAC-SHA256 signing secret (stored encrypted)
	Events    string `gorm:"type:text;not null"` // JSON array: ["session.completed","payment.released"]
	IsActive  bool   `gorm:"default:true"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Webhook) TableName() string { return "webhooks" }

// WebhookDelivery logs each outbound webhook dispatch attempt.
type WebhookDelivery struct {
	ID          string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	WebhookID   string     `gorm:"type:uuid;not null;index"`
	EventType   string     `gorm:"size:64;not null"`
	Payload     string     `gorm:"type:text;not null"`
	StatusCode  int        `gorm:"default:0"`
	Attempts    int        `gorm:"default:0"`
	NextRetryAt *time.Time `gorm:"index"`
	Status      string     `gorm:"size:32;not null;default:pending"` // 'pending', 'success', 'failed'
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (WebhookDelivery) TableName() string { return "webhook_deliveries" }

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

// Experiment defines an A/B test variant split.
type Experiment struct {
	ID              string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name            string `gorm:"size:128;not null;uniqueIndex"`
	VariantAPercent int    `gorm:"not null;default:50"` // 0-100; remainder goes to variant B
	IsActive        bool   `gorm:"default:true"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

func (Experiment) TableName() string { return "experiments" }

// FunnelEvent records a single step in the booking conversion funnel.
type FunnelEvent struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;index"`
	SessionID string    `gorm:"type:uuid;index"`
	EventType string    `gorm:"size:64;not null;index"` // 'search', 'profile_view', 'slot_select', 'payment_start', 'confirm'
	Metadata  string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (FunnelEvent) TableName() string { return "funnel_events" }

// ContentView tracks unique per-user content views for analytics.
type ContentView struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ContentID string    `gorm:"type:uuid;not null;index:idx_cv_user_content"`
	UserID    string    `gorm:"type:uuid;index:idx_cv_user_content"`
	ViewedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (ContentView) TableName() string { return "content_views" }

// SessionFitScore stores the computed compatibility score between a mentor and mentee.
type SessionFitScore struct {
	ID         string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID   string  `gorm:"type:uuid;not null;index:idx_fit_pair,unique"`
	MenteeID   string  `gorm:"type:uuid;not null;index:idx_fit_pair,unique"`
	Score      float64 `gorm:"not null;default:0.0"` // cosine similarity, 0.0-1.0
	ComputedAt time.Time
}

func (SessionFitScore) TableName() string { return "session_fit_scores" }

// ExchangeRate stores daily currency conversion rates relative to USD.
type ExchangeRate struct {
	ID          string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Currency    string  `gorm:"size:8;not null;uniqueIndex"` // e.g. "EUR", "GBP", "NGN"
	RateToUSD   float64 `gorm:"not null"`                    // 1 USD = N units of this currency
	LastUpdated time.Time
}

func (ExchangeRate) TableName() string { return "exchange_rates" }

// SessionTranscript stores a transcription job request and result for a session.
type SessionTranscript struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID      string `gorm:"type:uuid;not null;uniqueIndex"`
	Status         string `gorm:"size:32;not null;default:pending"` // 'pending', 'processing', 'completed', 'failed'
	TranscriptText string `gorm:"type:text"`
	RequestedBy    string `gorm:"type:uuid;not null"`
	CompletedAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (SessionTranscript) TableName() string { return "session_transcripts" }

// ProcessedWebhookEvent ensures idempotency for external webhook callbacks (e.g. Stripe).
type ProcessedWebhookEvent struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID   string    `gorm:"size:128;not null;uniqueIndex"`
	Source    string    `gorm:"size:64;not null;default:stripe"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (ProcessedWebhookEvent) TableName() string { return "processed_webhook_events" }

// LedgerEntry represents a double-entry financial transaction line (debit or credit).
type LedgerEntry struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TransactionID string    `gorm:"type:uuid;not null;index"`
	AccountID     string    `gorm:"type:uuid;not null;index"` // User or Platform System Account
	AccountType   string    `gorm:"size:64;not null"`         // "user_wallet", "platform_commission", "escrow_hold", "payout"
	EntryType     string    `gorm:"size:16;not null"`         // "debit" or "credit"
	Amount        int64     `gorm:"not null"`                 // in cents/smallest currency unit
	Currency      string    `gorm:"size:3;not null;default:'USD'"`
	Description   string    `gorm:"type:text"`
	CreatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP;index"`
}

func (LedgerEntry) TableName() string { return "ledger_entries" }

// OutboxEvent provides reliable event dispatching via the Transactional Outbox pattern.
type OutboxEvent struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventType   string    `gorm:"size:128;not null;index"`
	Payload     string    `gorm:"type:text;not null"`
	Status      string    `gorm:"size:32;not null;default:'pending';index"` // "pending", "processed", "failed", "dead_letter"
	RetryCount  int       `gorm:"not null;default:0"`
	NextRetryAt time.Time `gorm:"index"`
	ProcessedAt *time.Time
	LastError   string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP;index"`
}

func (OutboxEvent) TableName() string { return "outbox_events" }

// DisputeEvidence stores files, messages, and timeline evidence for a dispute.
type DisputeEvidence struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	DisputeID   string    `gorm:"type:uuid;not null;index"`
	SubmittedBy string    `gorm:"type:uuid;not null;index"`
	FileType    string    `gorm:"size:64"`
	FileURL     string    `gorm:"size:512"`
	Notes       string    `gorm:"type:text"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (DisputeEvidence) TableName() string { return "dispute_evidence" }

// EscrowHold tracks funds held in escrow until session completion and dispute window expiration.
type EscrowHold struct {
	ID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID  string    `gorm:"type:uuid;not null;uniqueIndex"`
	MenteeID   string    `gorm:"type:uuid;not null;index"`
	MentorID   string    `gorm:"type:uuid;not null;index"`
	Amount     int64     `gorm:"not null"`
	Currency   string    `gorm:"size:3;not null;default:'USD'"`
	Status     string    `gorm:"size:32;not null;default:'held';index"` // "held", "released", "refunded", "disputed"
	ReleaseAt  time.Time `gorm:"index"`
	ReleasedAt *time.Time
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (EscrowHold) TableName() string { return "escrow_holds" }

// SystemSetting stores global dynamic configuration, feature flags, and maintenance banners.
type SystemSetting struct {
	Key         string    `gorm:"size:128;primaryKey"`
	Value       string    `gorm:"type:text;not null"`
	Description string    `gorm:"size:255"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SystemSetting) TableName() string { return "system_settings" }

// CategoryPricingRule defines dynamic platform fee cuts and pricing bounds per skill category.
type CategoryPricingRule struct {
	ID                 string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Category           string    `gorm:"size:100;not null;uniqueIndex"`
	PlatformFeePercent float64   `gorm:"type:decimal(5,2);not null;default:15.0"`
	MinHourlyRateCents int64     `gorm:"not null;default:1000"`
	MaxHourlyRateCents int64     `gorm:"not null;default:100000"`
	IsActive           bool      `gorm:"not null;default:true"`
	CreatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CategoryPricingRule) TableName() string { return "category_pricing_rules" }

// MarketingCampaign represents a scheduled announcement or re-engagement campaign.
type MarketingCampaign struct {
	ID             string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name           string     `gorm:"size:150;not null"`
	TargetAudience string     `gorm:"size:64;not null;default:'all'"` // "all", "mentors", "mentees", "inactive_14d"
	Subject        string     `gorm:"size:255;not null"`
	Body           string     `gorm:"type:text;not null"`
	Channel        string     `gorm:"size:32;not null;default:'both'"`  // "in_app", "email", "both"
	Status         string     `gorm:"size:32;not null;default:'draft'"` // "draft", "scheduled", "sent", "cancelled"
	ScheduledAt    *time.Time `gorm:"index"`
	SentAt         *time.Time
	SentCount      int       `gorm:"default:0"`
	CreatedBy      string    `gorm:"type:uuid;not null"`
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (MarketingCampaign) TableName() string { return "marketing_campaigns" }

// FraudAlert tracks high-risk transaction anomalies and velocity spikes.
type FraudAlert struct {
	ID        string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    string    `gorm:"type:uuid;not null;index"`
	RiskScore int       `gorm:"not null"` // 0-100 score
	Reason    string    `gorm:"size:255;not null"`
	Status    string    `gorm:"size:32;not null;default:'open'"` // "open", "dismissed", "actioned"
	Metadata  string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"default:CURRENT_TIMESTAMP;index"`
}

func (FraudAlert) TableName() string { return "fraud_alerts" }

// SystemBackupRecord logs database metadata snapshots and archival backups.
type SystemBackupRecord struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SnapshotType string    `gorm:"size:64;not null;default:'metadata'"`
	SizeMB       float64   `gorm:"type:decimal(10,2);not null"`
	Status       string    `gorm:"size:32;not null;default:'completed'"`
	Location     string    `gorm:"size:512"`
	CreatedBy    string    `gorm:"type:uuid;not null"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SystemBackupRecord) TableName() string { return "system_backup_records" }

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

// SessionAgenda represents a structured milestone roadmap for a mentorship session.
type SessionAgenda struct {
	ID        string              `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID string              `gorm:"type:uuid;not null;uniqueIndex"`
	Title     string              `gorm:"size:255;not null"`
	CreatedAt time.Time           `gorm:"default:CURRENT_TIMESTAMP"`
	Items     []SessionAgendaItem `gorm:"foreignKey:AgendaID;constraint:OnDelete:CASCADE"`
}

func (SessionAgenda) TableName() string { return "session_agendas" }

// SessionAgendaItem represents an individual timed topic in a session agenda.
type SessionAgendaItem struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AgendaID     string    `gorm:"type:uuid;not null;index"`
	Title        string    `gorm:"size:255;not null"`
	DurationMins int       `gorm:"not null;default:10"`
	ItemOrder    int       `gorm:"not null;default:0"`
	IsCompleted  bool      `gorm:"not null;default:false"`
	Notes        string    `gorm:"type:text"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SessionAgendaItem) TableName() string { return "session_agenda_items" }

// SessionWorkspace represents an in-session collaborative whiteboard and code sandbox canvas.
type SessionWorkspace struct {
	ID              string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID       string    `gorm:"type:uuid;not null;uniqueIndex"`
	CodeLanguage    string    `gorm:"size:32;default:'golang'"`
	SourceCode      string    `gorm:"type:text"`
	ExecutionOutput string    `gorm:"type:text"`
	WhiteboardState string    `gorm:"type:text"` // JSON canvas objects / strokes
	LastEditedBy    string    `gorm:"type:uuid"`
	UpdatedAt       time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SessionWorkspace) TableName() string { return "session_workspaces" }

// SkillTree represents a categorized visual mastery path.
type SkillTree struct {
	ID          string      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title       string      `gorm:"size:128;not null"`
	Domain      string      `gorm:"size:64;index;not null"`
	Category    string      `gorm:"size:64"`
	Description string      `gorm:"type:text"`
	IconURL     string      `gorm:"size:512"`
	CreatedAt   time.Time   `gorm:"default:CURRENT_TIMESTAMP"`
	Nodes       []SkillNode `gorm:"foreignKey:TreeID;constraint:OnDelete:CASCADE"`
}

func (SkillTree) TableName() string { return "skill_trees" }

// SkillNode represents an individual milestone node in a skill tree.
type SkillNode struct {
	ID             string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TreeID         string    `gorm:"type:uuid;not null;index"`
	Title          string    `gorm:"size:128;not null"`
	Description    string    `gorm:"type:text"`
	ParentNodeID   *string   `gorm:"type:uuid;index"`
	PointsRequired int       `gorm:"default:100"`
	RequiredXP     int       `gorm:"default:100"`
	ResourceURL    string    `gorm:"size:512"`
	BadgeAwarded   string    `gorm:"size:128"`
	OrderIndex     int       `gorm:"default:0"`
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SkillNode) TableName() string { return "skill_nodes" }

// UserSkillProgress tracks a mentee's status on an individual skill node.
type UserSkillProgress struct {
	ID          string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID      string  `gorm:"type:uuid;not null;uniqueIndex:idx_user_skill_node"`
	NodeID      string  `gorm:"type:uuid;not null;uniqueIndex:idx_user_skill_node"`
	Status      string  `gorm:"size:32;not null;default:'in_progress'"` // 'locked', 'in_progress', 'mastered', 'completed'
	Score       int     `gorm:"default:0"`
	EndorsedBy  *string `gorm:"type:uuid"`
	CompletedAt *time.Time
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (UserSkillProgress) TableName() string { return "user_skill_progresses" }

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

// StudyCircle represents a collaborative cohort of mentees.
type StudyCircle struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Name        string    `gorm:"size:128;not null"`
	Topic       string    `gorm:"size:128;not null"`
	Description string    `gorm:"type:text"`
	MaxMembers  int       `gorm:"default:10"`
	CreatorID   string    `gorm:"type:uuid;not null;index"`
	IsPrivate   bool      `gorm:"default:false"`
	CreatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (StudyCircle) TableName() string { return "study_circles" }

// CircleMember maps users to study circles.
type CircleMember struct {
	CircleID string    `gorm:"type:uuid;primaryKey"`
	UserID   string    `gorm:"type:uuid;primaryKey"`
	Role     string    `gorm:"size:32;default:'member'"`
	JoinedAt time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CircleMember) TableName() string { return "circle_members" }

// CorporateStipend manages enterprise learning allowances for employees.
type CorporateStipend struct {
	ID                    string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganisationID        string    `gorm:"type:uuid;not null;index"`
	UserID                string    `gorm:"type:uuid;not null;uniqueIndex:idx_org_user_stipend"`
	MonthlyAllowanceCents int64     `gorm:"not null"`
	BalanceCents          int64     `gorm:"not null"`
	RefreshedAt           time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	CreatedAt             time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt             time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CorporateStipend) TableName() string { return "corporate_stipends" }

// MentorMembershipTier represents a recurring creator subscription tier.
type MentorMembershipTier struct {
	ID         string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID   string    `gorm:"type:uuid;not null;index"`
	Name       string    `gorm:"size:128;not null"`
	PriceCents int64     `gorm:"not null"`
	Interval   string    `gorm:"size:32;default:'monthly'"` // 'monthly', 'quarterly', 'yearly'
	Perks      string    `gorm:"type:text"`
	IsActive   bool      `gorm:"default:true;not null"`
	CreatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (MentorMembershipTier) TableName() string { return "mentor_membership_tiers" }

// TierSubscription represents a mentee's active subscription to a mentor tier.
type TierSubscription struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	TierID       string    `gorm:"type:uuid;not null;index"`
	MentorID     string    `gorm:"type:uuid;not null;index"`
	SubscriberID string    `gorm:"type:uuid;not null;index"`
	Status       string    `gorm:"size:32;default:'active'"`
	CurrentEnd   time.Time `gorm:"not null"`
	CancelledAt  *time.Time
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (TierSubscription) TableName() string { return "tier_subscriptions" }

// SurgePricingRule dynamically scales pricing for high-demand availability windows.
type SurgePricingRule struct {
	ID                string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID          string    `gorm:"type:uuid;not null;index"`
	DayOfWeek         int       `gorm:"not null"`             // 0 = Sunday, 6 = Saturday
	StartHour         int       `gorm:"not null"`             // 0-23
	EndHour           int       `gorm:"not null"`             // 0-23
	MultiplierPercent int       `gorm:"not null;default:125"` // 125 = 1.25x
	IsActive          bool      `gorm:"default:true;not null"`
	CreatedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SurgePricingRule) TableName() string { return "surge_pricing_rules" }

// MilestoneContract represents a structured long-term package contract with staged escrow milestones.
type MilestoneContract struct {
	ID               string              `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MentorID         string              `gorm:"type:uuid;not null;index"`
	MenteeID         string              `gorm:"type:uuid;not null;index"`
	Title            string              `gorm:"size:128;not null"`
	Description      string              `gorm:"type:text"`
	TotalAmountCents int64               `gorm:"not null"`
	Currency         string              `gorm:"size:8;default:'USD'"`
	Status           string              `gorm:"size:32;default:'active'"` // 'active', 'completed', 'disputed', 'cancelled'
	CreatedAt        time.Time           `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt        time.Time           `gorm:"default:CURRENT_TIMESTAMP"`
	Milestones       []ContractMilestone `gorm:"foreignKey:ContractID;constraint:OnDelete:CASCADE"`
}

func (MilestoneContract) TableName() string { return "milestone_contracts" }

// ContractMilestone represents a single deliverable milestone in an escrow contract.
type ContractMilestone struct {
	ID             string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	ContractID     string `gorm:"type:uuid;not null;index"`
	Title          string `gorm:"size:128;not null"`
	Description    string `gorm:"type:text"`
	AmountCents    int64  `gorm:"not null"`
	OrderIndex     int    `gorm:"default:0"`
	Status         string `gorm:"size:32;default:'pending'"` // 'pending', 'submitted', 'approved', 'released'
	ProofOfWorkURL string `gorm:"size:512"`
	SubmittedAt    *time.Time
	ApprovedAt     *time.Time
	ReleasedAt     *time.Time
	CreatedAt      time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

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

// SkillAssessment represents a benchmark skill test or coding quiz.
type SkillAssessment struct {
	ID                  string               `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CreatorID           string               `gorm:"type:uuid;not null;index"`
	Title               string               `gorm:"size:128;not null"`
	Description         string               `gorm:"type:text"`
	SkillCategory       string               `gorm:"size:64;not null;index"`
	Difficulty          string               `gorm:"size:32;not null;default:'intermediate'"` // 'beginner', 'intermediate', 'advanced'
	TimeLimitMinutes    int                  `gorm:"default:30"`
	PassingScorePercent int                  `gorm:"default:70"`
	IsActive            bool                 `gorm:"default:true"`
	CreatedAt           time.Time            `gorm:"default:CURRENT_TIMESTAMP"`
	Questions           []AssessmentQuestion `gorm:"foreignKey:AssessmentID;constraint:OnDelete:CASCADE"`
}

func (SkillAssessment) TableName() string { return "skill_assessments" }

// AssessmentQuestion represents a single question in a skill assessment quiz.
type AssessmentQuestion struct {
	ID            string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AssessmentID  string    `gorm:"type:uuid;not null;index"`
	QuestionText  string    `gorm:"type:text;not null"`
	OptionA       string    `gorm:"type:text;not null"`
	OptionB       string    `gorm:"type:text;not null"`
	OptionC       string    `gorm:"type:text"`
	OptionD       string    `gorm:"type:text"`
	CorrectOption string    `gorm:"size:4;not null"` // "A", "B", "C", "D"
	Explanation   string    `gorm:"type:text"`
	Points        int       `gorm:"default:1"`
	OrderIndex    int       `gorm:"default:0"`
	CreatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (AssessmentQuestion) TableName() string { return "assessment_questions" }

// UserAssessmentAttempt records a user's attempt on a benchmark assessment.
type UserAssessmentAttempt struct {
	ID           string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	AssessmentID string    `gorm:"type:uuid;not null;index"`
	UserID       string    `gorm:"type:uuid;not null;index"`
	ScorePercent int       `gorm:"not null"`
	PointsScored int       `gorm:"not null"`
	TotalPoints  int       `gorm:"not null"`
	IsPassed     bool      `gorm:"not null"`
	AnswersJSON  string    `gorm:"type:text"` // Serialized map[questionID]selectedOption
	CompletedAt  time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (UserAssessmentAttempt) TableName() string { return "user_assessment_attempts" }

// GoalTask represents a deliverable task in a mentee's project goal kanban.
type GoalTask struct {
	ID             string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID      *string    `gorm:"type:uuid;index"`
	MenteeID       string     `gorm:"type:uuid;not null;index"`
	MentorID       string     `gorm:"type:uuid;not null;index"`
	Title          string     `gorm:"size:128;not null"`
	Description    string     `gorm:"type:text"`
	Status         string     `gorm:"size:32;not null;default:'todo';index"` // 'todo', 'in_progress', 'in_review', 'completed'
	Priority       string     `gorm:"size:16;default:'medium'"`
	DueDate        *time.Time `gorm:"index"`
	AttachmentURL  string     `gorm:"size:512"`
	MentorFeedback string     `gorm:"type:text"`
	CreatedAt      time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt      time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
}

func (GoalTask) TableName() string { return "goal_tasks" }

// AsyncTeardown represents an asynchronous video/code review request.
type AsyncTeardown struct {
	ID               string     `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID         string     `gorm:"type:uuid;not null;index"`
	MentorID         string     `gorm:"type:uuid;not null;index"`
	Title            string     `gorm:"size:128;not null"`
	Description      string     `gorm:"type:text;not null"`
	RepoOrAssetURL   string     `gorm:"size:512;not null"`
	VideoResponseURL string     `gorm:"size:512"`
	FeedbackText     string     `gorm:"type:text"`
	Status           string     `gorm:"size:32;not null;default:'requested';index"` // 'requested', 'in_progress', 'completed', 'rejected'
	PriceCents       int64      `gorm:"not null"`
	Rating           int        `gorm:"default:0"`
	CreatedAt        time.Time  `gorm:"default:CURRENT_TIMESTAMP"`
	CompletedAt      *time.Time `gorm:"index"`
}

func (AsyncTeardown) TableName() string { return "async_teardowns" }

// CoMentorSplit models automated multi-mentor revenue splits for masterclasses.
type CoMentorSplit struct {
	ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID        string    `gorm:"type:uuid;not null;uniqueIndex"`
	LeadMentorID     string    `gorm:"type:uuid;not null;index"`
	CoMentorID       string    `gorm:"type:uuid;not null;index"`
	SplitPercentLead int       `gorm:"not null;default:60"`
	SplitPercentCo   int       `gorm:"not null;default:40"`
	CreatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CoMentorSplit) TableName() string { return "co_mentor_splits" }

// MentorshipRetainer tracks ongoing monthly mentorship priority retainers.
type MentorshipRetainer struct {
	ID                     string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	MenteeID               string    `gorm:"type:uuid;not null;index"`
	MentorID               string    `gorm:"type:uuid;not null;index"`
	MonthlyFeeCents        int64     `gorm:"not null"`
	WeeklyMinutesAllocated int       `gorm:"default:60"`
	WeeklyMinutesUsed      int       `gorm:"default:0"`
	SLAResponseHours       int       `gorm:"default:4"`
	Status                 string    `gorm:"size:32;default:'active';index"` // 'active', 'paused', 'cancelled'
	CurrentPeriodStart     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	CurrentPeriodEnd       time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	CreatedAt              time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt              time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (MentorshipRetainer) TableName() string { return "mentorship_retainers" }

// CalendarSyncSettings stores OAuth 2-way sync credentials and calendar IDs.
type CalendarSyncSettings struct {
	ID               string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           string `gorm:"type:uuid;not null;uniqueIndex"`
	Provider         string `gorm:"size:32;not null;default:'google'"` // 'google', 'outlook'
	CalendarID       string `gorm:"size:255"`
	SyncEnabled      bool   `gorm:"default:true"`
	ImportBusyBlocks bool   `gorm:"default:true"`
	AutoCreateEvents bool   `gorm:"default:true"`
	LastSyncedAt     *time.Time
	SyncStatus       string    `gorm:"size:32;default:'active'"` // 'active', 'error', 'disconnected'
	CreatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CalendarSyncSettings) TableName() string { return "calendar_sync_settings" }

// SessionAttendance logs room attendance, join timestamps, and automated no-show resolution.
type SessionAttendance struct {
	ID                 string `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	SessionID          string `gorm:"type:uuid;not null;uniqueIndex"`
	MentorJoinedAt     *time.Time
	MenteeJoinedAt     *time.Time
	GracePeriodMinutes int    `gorm:"default:15"`
	ResolutionStatus   string `gorm:"size:32;default:'pending';index"` // 'pending', 'both_present', 'mentor_no_show', 'mentee_no_show', 'excused'
	ActionApplied      string `gorm:"size:64;default:''"`              // 'refund_issued', 'mentor_compensated', 'credit_voucher_issued', 'rescheduled'
	ResolvedAt         *time.Time
	CreatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (SessionAttendance) TableName() string { return "session_attendances" }

// CohortProgram defines multi-week guided structured career tracks.
type CohortProgram struct {
	ID              string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Title           string    `gorm:"size:255;not null"`
	Slug            string    `gorm:"size:128;uniqueIndex"`
	Description     string    `gorm:"type:text"`
	RoleTrack       string    `gorm:"size:64;index"` // e.g., 'Engineering Manager', 'AI Architect'
	DurationWeeks   int       `gorm:"default:8"`
	PriceCents      int64     `gorm:"default:0"`
	MaxParticipants int       `gorm:"default:25"`
	StartDate       time.Time `gorm:"not null"`
	EndDate         time.Time `gorm:"not null"`
	Status          string    `gorm:"size:32;default:'published';index"` // 'draft', 'published', 'in_progress', 'completed'
	CurriculumJSON  string    `gorm:"type:text"`                         // JSON array of modules & checkpoints
	CreatedAt       time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt       time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (CohortProgram) TableName() string { return "cohort_programs" }

// CohortEnrollment tracks mentee participation and progress in a cohort.
type CohortEnrollment struct {
	ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	CohortID         string    `gorm:"type:uuid;not null;index"`
	UserID           string    `gorm:"type:uuid;not null;index"`
	Status           string    `gorm:"size:32;default:'enrolled';index"` // 'enrolled', 'completed', 'dropped'
	ProgressPercent  int       `gorm:"default:0"`
	CompletedModules int       `gorm:"default:0"`
	TotalModules     int       `gorm:"default:0"`
	EnrolledAt       time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	CompletedAt      *time.Time
}

func (CohortEnrollment) TableName() string { return "cohort_enrollments" }

// NotificationPreference stores granular multi-channel alert delivery preferences.
type NotificationPreference struct {
	ID                 string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID             string    `gorm:"type:uuid;not null;uniqueIndex"`
	EmailSessionAlert  bool      `gorm:"default:true"`
	EmailMarketing     bool      `gorm:"default:false"`
	PushSessionAlert   bool      `gorm:"default:true"`
	PushMessages       bool      `gorm:"default:true"`
	SMSSessionAlert    bool      `gorm:"default:false"`
	SlackWebhookURL    string    `gorm:"size:512;default:''"`
	QuietHoursEnabled  bool      `gorm:"default:false"`
	QuietHoursStartUTC string    `gorm:"size:8;default:'22:00'"`
	QuietHoursEndUTC   string    `gorm:"size:8;default:'08:00'"`
	CreatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt          time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (NotificationPreference) TableName() string { return "notification_preferences" }

// VerifiedCredential stores shareable digital certificates with verification hashes.
type VerifiedCredential struct {
	ID               string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID           string    `gorm:"type:uuid;not null;index"`
	Title            string    `gorm:"size:255;not null"`
	Category         string    `gorm:"size:64;not null"` // 'assessment', 'cohort', 'masterclass', 'skill_endorsement'
	IssuerName       string    `gorm:"size:128;default:'ProMentor Platform'"`
	VerificationHash string    `gorm:"size:128;not null;uniqueIndex"`
	ScorePercent     int       `gorm:"default:100"`
	SkillTags        string    `gorm:"size:255"` // comma separated
	MetadataJSON     string    `gorm:"type:text"`
	IssuedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	ExpiresAt        *time.Time
}

func (VerifiedCredential) TableName() string { return "verified_credentials" }

// EcosystemConnector stores webhook & third-party automation integration configs.
type EcosystemConnector struct {
	ID                string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID            string    `gorm:"type:uuid;not null;index"`
	Target            string    `gorm:"size:32;not null"` // 'slack', 'linear', 'notion', 'zapier'
	WebhookURL        string    `gorm:"size:512"`
	APITokenEncrypted string    `gorm:"type:text"`
	DatabaseOrChannel string    `gorm:"size:128"`
	SyncOnComplete    bool      `gorm:"default:true"`
	SyncOnActionItem  bool      `gorm:"default:true"`
	IsActive          bool      `gorm:"default:true"`
	CreatedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt         time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

func (EcosystemConnector) TableName() string { return "ecosystem_connectors" }

// PageSection stores dynamic content, copy, CTAs, and layout configuration for public pages.
type PageSection struct {
	ID          string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	PageKey     string    `gorm:"size:64;not null;index:idx_page_section" json:"page_key"`
	SectionKey  string    `gorm:"size:64;not null;index:idx_page_section" json:"section_key"`
	Title       string    `gorm:"size:255" json:"title"`
	Subtitle    string    `gorm:"type:text" json:"subtitle"`
	Kicker      string    `gorm:"size:128" json:"kicker"`
	Badge       string    `gorm:"size:128" json:"badge"`
	ContentJSON string    `gorm:"type:text" json:"content_json"`
	OrderIndex  int       `gorm:"default:0" json:"order_index"`
	IsActive    bool      `gorm:"default:true" json:"is_active"`
	UpdatedAt   time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

func (PageSection) TableName() string { return "page_sections" }

// AutoMigrate migrates all models to the database schema.
func AutoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&PageSection{},
		&SkillAssessment{},
		&AssessmentQuestion{},
		&UserAssessmentAttempt{},
		&GoalTask{},
		&AsyncTeardown{},
		&CoMentorSplit{},
		&MentorshipRetainer{},
		&UserStrike{},
		&User{},
		&EmailVerificationToken{},
		&Profile{},
		&PasswordResetToken{},
		&FavoriteMentor{},
		&Availability{},
		&AvailabilitySetting{},
		&AvailabilityOverride{},
		&Session{},
		&SessionParticipant{},
		&RecurringSession{},
		&SessionGoal{},
		&SessionPrework{},
		&SessionNote{},
		&SessionVector{},
		&CancellationPolicy{},
		&Badge{},
		&MentorBadge{},
		&MentorRelationship{},
		&Message{},
		&MessageReaction{},
		&Payment{},
		&Coupon{},
		&CouponRedemption{},
		&SessionGift{},
		&ReferralCode{},
		&Referral{},
		&Payout{},
		&Subscription{},
		&NewsletterSubscriber{},
		&SubscriptionPlan{},
		&Review{},
		&ResponseTemplate{},
		&Content{},
		&ContentSeries{},
		&SeriesItem{},
		&ContentBookmark{},
		&ContentLike{},
		&Comment{},
		&Question{},
		&Answer{},
		&Notification{},
		&PushSubscription{},
		&SkillEndorsement{},
		&MentorApplication{},
		&AuditLog{},
		&RefreshToken{},
		// Round-2 models
		&FeaturedMentor{},
		&SessionPackage{},
		&SessionCredit{},
		&MentorWaitlist{},
		&ContentVector{},
		&QuickFeedback{},
		&OnboardingStep{},
		&Dispute{},
		&IdentityVerification{},
		&RecordingConsent{},
		&Report{},
		&Organisation{},
		&OrgMember{},
		&LearningPath{},
		&LearningPathStep{},
		&LearningPathEnrolment{},
		&Webhook{},
		&WebhookDelivery{},
		&APIKey{},
		&Experiment{},
		&FunnelEvent{},
		&ContentView{},
		&SessionFitScore{},
		&ExchangeRate{},
		&SessionTranscript{},
		&ProcessedWebhookEvent{},
		&LedgerEntry{},
		&OutboxEvent{},
		&DisputeEvidence{},
		&EscrowHold{},
		&SystemSetting{},
		&CategoryPricingRule{},
		&MarketingCampaign{},
		&FraudAlert{},
		&SystemBackupRecord{},
		// RBAC models
		&Role{},
		&Permission{},
		&RolePermission{},
		&UserRole{},
		// Collaboration & Next-Gen Native Features
		&SessionAgenda{},
		&SessionAgendaItem{},
		&SessionWorkspace{},
		&SkillTree{},
		&SkillNode{},
		&UserSkillProgress{},
		&UserStreak{},
		&UserAchievement{},
		&StudyCircle{},
		&CircleMember{},
		&CorporateStipend{},
		&MentorMembershipTier{},
		&TierSubscription{},
		&SurgePricingRule{},
		&MilestoneContract{},
		&ContractMilestone{},
		// 15 Strategy Pillars & Extensions
		&CalendarSyncSettings{},
		&SessionAttendance{},
		&CohortProgram{},
		&CohortEnrollment{},
		&NotificationPreference{},
		&VerifiedCredential{},
		&EcosystemConnector{},
	)
	if err != nil {
		return err
	}
	_ = db.Exec("ALTER TABLE availability ALTER COLUMN start_time TYPE time without time zone USING start_time::time; ALTER TABLE availability ALTER COLUMN end_time TYPE time without time zone USING end_time::time;").Error
	_ = db.Exec("DO $$ BEGIN BEGIN ALTER TABLE sessions ALTER COLUMN start_time TYPE time without time zone USING start_time::time; EXCEPTION WHEN OTHERS THEN NULL; END; BEGIN ALTER TABLE sessions ALTER COLUMN end_time TYPE time without time zone USING end_time::time; EXCEPTION WHEN OTHERS THEN NULL; END; END $$;").Error
	_ = db.Exec("DO $$ BEGIN BEGIN ALTER TABLE sessions ALTER COLUMN status SET DEFAULT 'pending'; EXCEPTION WHEN OTHERS THEN NULL; END; BEGIN ALTER TABLE sessions ALTER COLUMN booking_status SET DEFAULT 'pending_approval'; EXCEPTION WHEN OTHERS THEN NULL; END; END $$;").Error
	_ = db.Exec("DO $$ BEGIN BEGIN ALTER TABLE sessions ADD COLUMN IF NOT EXISTS topic varchar(255) DEFAULT ''; EXCEPTION WHEN OTHERS THEN NULL; END; BEGIN ALTER TABLE sessions ADD COLUMN IF NOT EXISTS notes text DEFAULT ''; EXCEPTION WHEN OTHERS THEN NULL; END; END $$;").Error
	_ = db.Exec("UPDATE sessions SET topic = '1:1 Mentorship Strategy Session' WHERE topic IS NULL OR topic = '';").Error
	_ = db.Exec("UPDATE sessions SET notes = 'Focus on career progression, architectural review, and leadership roadmap.' WHERE notes IS NULL OR notes = '';").Error
	_ = db.Exec("UPDATE sessions SET status = 'pending', booking_status = 'pending_approval' WHERE mentor_id = 'ff494506-f452-4a0a-af58-a4bccc982d3e' AND status = 'scheduled' AND booking_status = 'confirmed' AND session_date >= CURRENT_DATE;").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_sessions_mentor_date_time ON sessions(mentor_id, session_date, start_time);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_sessions_mentee_status ON sessions(mentee_id, status);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_sessions_mentor_status ON sessions(mentor_id, status);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, is_read, created_at);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_reviews_reviewee_rating ON reviews(reviewee_id, rating);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_conversation ON messages(sender_id, receiver_id, created_at);").Error
	return nil
}
