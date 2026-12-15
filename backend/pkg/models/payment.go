package models

import "time"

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
	ID              string    `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name            string    `gorm:"size:128;not null" json:"name"`
	Slug            string    `gorm:"size:64;uniqueIndex;not null" json:"slug"`
	Description     string    `gorm:"type:text" json:"description"`
	AmountCents     int64     `gorm:"not null" json:"amount_cents"`
	Currency        string    `gorm:"size:8;not null;default:'usd'" json:"currency"`
	Interval        string    `gorm:"size:16;not null;default:'month'" json:"interval"`
	IntervalCount   int       `gorm:"not null;default:1" json:"interval_count"`
	StripeProductID string    `gorm:"size:128;index" json:"stripe_product_id"`
	StripePriceID   string    `gorm:"size:128;index" json:"stripe_price_id"`
	IsActive        bool      `gorm:"default:true;index" json:"is_active"`
	Features        []string  `gorm:"serializer:json" json:"features"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (SubscriptionPlan) TableName() string { return "subscription_plans" }

// ExchangeRate stores daily currency conversion rates relative to USD.
type ExchangeRate struct {
	ID          string  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Currency    string  `gorm:"size:8;not null;uniqueIndex"` // e.g. "EUR", "GBP", "NGN"
	RateToUSD   float64 `gorm:"not null"`                    // 1 USD = N units of this currency
	LastUpdated time.Time
}

func (ExchangeRate) TableName() string { return "exchange_rates" }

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
