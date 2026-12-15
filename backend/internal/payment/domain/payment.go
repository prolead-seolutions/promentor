package domain

import (
	"context"
	"errors"
	"promentor/pkg/models"
	"time"
)

var (
	ErrPaymentNotFound      = errors.New("payment not found")
	ErrPaymentForbidden     = errors.New("you are not authorized to manage escrow for this payment")
	ErrSubscriptionNotFound = errors.New("subscription not found")
	ErrInsufficientBalance  = errors.New("insufficient released balance for payout")
	ErrInvalidCoupon        = errors.New("invalid or expired coupon code")
	ErrGiftNotFound         = errors.New("gift redemption token not found or already redeemed")
)

type Payment struct {
	ID                 string     `json:"id"`
	SessionID          string     `json:"session_id"`
	MenteeID           string     `json:"mentee_id"`
	MentorID           string     `json:"mentor_id"`
	AmountCents        int64      `json:"amount_cents"`
	PlatformFeeCents   int64      `json:"platform_fee_cents"`
	MentorPayoutCents  int64      `json:"mentor_payout_cents"`
	DiscountCents      int64      `json:"discount_cents,omitempty"`
	TaxCents           int64      `json:"tax_cents,omitempty"`
	TaxRate            float64    `json:"tax_rate,omitempty"`
	CouponID           string     `json:"coupon_id,omitempty"`
	IsGift             bool       `json:"is_gift,omitempty"`
	GiftRecipientEmail string     `json:"gift_recipient_email,omitempty"`
	GiftToken          string     `json:"gift_token,omitempty"`
	Currency           string     `json:"currency"`
	Status             string     `json:"status"` // 'pending', 'held_in_escrow', 'released', 'refunded', 'failed'
	PaymentIntentID    string     `json:"payment_intent_id,omitempty"`
	StripeCustomerID   string     `json:"stripe_customer_id,omitempty"`
	ClientSecret       string     `json:"client_secret,omitempty"` // Returned to frontend for confirmation
	EscrowUntil        *time.Time `json:"escrow_until,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

type Payout struct {
	ID                string     `json:"id"`
	MentorID          string     `json:"mentor_id"`
	AmountCents       int64      `json:"amount_cents"`
	Currency          string     `json:"currency"`
	Status            string     `json:"status"` // 'pending', 'processing', 'completed', 'failed'
	PayoutMethod      string     `json:"payout_method"`
	PayoutDestination string     `json:"payout_destination"`
	StripeTransferID  string     `json:"stripe_transfer_id,omitempty"`
	CreatedAt         time.Time  `json:"created_at"`
	ProcessedAt       *time.Time `json:"processed_at,omitempty"`
}

type Coupon struct {
	ID            string     `json:"id"`
	Code          string     `json:"code"`
	DiscountType  string     `json:"discount_type"` // 'percentage', 'fixed'
	DiscountValue int64      `json:"discount_value"`
	MaxUses       int        `json:"max_uses"`
	UsesCount     int        `json:"uses_count"`
	ExpiresAt     *time.Time `json:"expires_at,omitempty"`
	IsActive      bool       `json:"is_active"`
}

type SessionGift struct {
	ID               string     `json:"id"`
	PayerID          string     `json:"payer_id"`
	RecipientEmail   string     `json:"recipient_email"`
	RedemptionToken  string     `json:"redemption_token"`
	PaymentID        string     `json:"payment_id"`
	Status           string     `json:"status"`
	RedeemedByUserID string     `json:"redeemed_by_user_id,omitempty"`
	RedeemedAt       *time.Time `json:"redeemed_at,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

type ReferralInfo struct {
	Code             string `json:"code"`
	TotalReferred    int    `json:"total_referred"`
	TotalEarnedCents int64  `json:"total_earned_cents"`
}

type CreatePaymentRequest struct {
	SessionID          string  `json:"session_id"`
	MentorID           string  `json:"mentor_id"`
	AmountCents        int64   `json:"amount_cents"`
	Currency           string  `json:"currency"`
	CouponCode         string  `json:"coupon_code,omitempty"`
	IsPeakHour         bool    `json:"is_peak_hour,omitempty"`
	TaxRate            float64 `json:"tax_rate,omitempty"`
	IsGift             bool    `json:"is_gift,omitempty"`
	GiftRecipientEmail string  `json:"gift_recipient_email,omitempty"`
}

type GiftSessionRequest struct {
	MentorID       string `json:"mentor_id"`
	RecipientEmail string `json:"recipient_email"`
	AmountCents    int64  `json:"amount_cents"`
	Currency       string `json:"currency"`
}

type RedeemGiftRequest struct {
	RedemptionToken string `json:"redemption_token"`
}

type CreateCouponRequest struct {
	Code          string `json:"code"`
	DiscountType  string `json:"discount_type"`
	DiscountValue int64  `json:"discount_value"`
	MaxUses       int    `json:"max_uses"`
}

type RequestPayoutRequest struct {
	AmountCents       int64  `json:"amount_cents"`
	PayoutMethod      string `json:"payout_method"`      // stripe_connect, paypal, bank_transfer
	PayoutDestination string `json:"payout_destination"` // account id or email
}

type WebhookEventRequest struct {
	EventID         string `json:"event_id,omitempty"`
	Type            string `json:"type"` // payment_intent.succeeded, charge.refunded
	PaymentIntentID string `json:"payment_intent_id"`
	SessionID       string `json:"session_id"`
	UserID          string `json:"user_id,omitempty"`
	CustomerID      string `json:"customer_id,omitempty"`
}

type CurrencyConversionRequest struct {
	AmountCents  int64  `json:"amount_cents"`
	FromCurrency string `json:"from_currency"`
	ToCurrency   string `json:"to_currency"`
}

type CurrencyConversionResponse struct {
	OriginalAmountCents  int64   `json:"original_amount_cents"`
	ConvertedAmountCents int64   `json:"converted_amount_cents"`
	FromCurrency         string  `json:"from_currency"`
	ToCurrency           string  `json:"to_currency"`
	ExchangeRate         float64 `json:"exchange_rate"`
}

type MentorEarningsSummary struct {
	TotalEarningsCents    int64  `json:"total_earnings_cents"`
	HeldInEscrowCents     int64  `json:"held_in_escrow_cents"`
	ReleasedEarningsCents int64  `json:"released_earnings_cents"`
	AvailablePayoutCents  int64  `json:"available_payout_cents"`
	CompletedSessions     int    `json:"completed_sessions"`
	Currency              string `json:"currency"`
}

type MenteeExpenditureSummary struct {
	TotalSpentCents   int64  `json:"total_spent_cents"`
	HeldInEscrowCents int64  `json:"held_in_escrow_cents"`
	TotalSessions     int    `json:"total_sessions"`
	Currency          string `json:"currency"`
}

type RevenueTimeSeriesPoint struct {
	Date        string `json:"date"`
	AmountCents int64  `json:"amount_cents"`
	Count       int    `json:"count"`
}

type MentorRevenueAnalytics struct {
	TotalRevenueCents int64                    `json:"total_revenue_cents"`
	ThisMonthCents    int64                    `json:"this_month_cents"`
	WeeklyTimeSeries  []RevenueTimeSeriesPoint `json:"weekly_time_series"`
}

type InvoiceDetails struct {
	InvoiceNumber string    `json:"invoice_number"`
	PaymentID     string    `json:"payment_id"`
	Date          time.Time `json:"date"`
	MenteeID      string    `json:"mentee_id"`
	MentorID      string    `json:"mentor_id"`
	SubtotalCents int64     `json:"subtotal_cents"`
	DiscountCents int64     `json:"discount_cents"`
	TaxCents      int64     `json:"tax_cents"`
	TotalCents    int64     `json:"total_cents"`
	Currency      string    `json:"currency"`
	Status        string    `json:"status"`
}

type Subscription struct {
	ID                   string    `json:"id"`
	UserID               string    `json:"user_id"`
	Tier                 string    `json:"tier"` // 'free', 'premium_monthly', 'premium_annual'
	Status               string    `json:"status"`
	CurrentPeriodEnd     time.Time `json:"current_period_end"`
	StripeCustomerID     string    `json:"stripe_customer_id,omitempty"`
	StripeSubscriptionID string    `json:"stripe_subscription_id,omitempty"`
	ClientSecret         string    `json:"client_secret,omitempty"` // Returned to frontend for Payment Element
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

type SubscribeRequest struct {
	Tier            string `json:"tier"`
	PaymentIntentID string `json:"payment_intent_id,omitempty"`
	CustomerEmail   string `json:"customer_email,omitempty"`
	CustomerName    string `json:"customer_name,omitempty"`
}

// CreateCheckoutSessionRequest creates a Stripe Checkout Session for one-time session payments.
type CreateCheckoutSessionRequest struct {
	SessionID   string `json:"session_id"`
	MentorID    string `json:"mentor_id"`
	AmountCents int64  `json:"amount_cents"`
	Currency    string `json:"currency"`
	SuccessURL  string `json:"success_url"`
	CancelURL   string `json:"cancel_url"`
	CouponCode  string `json:"coupon_code,omitempty"`
}

// CheckoutSessionResponse holds the Stripe Checkout URL/client_secret returned to the frontend.
type CheckoutSessionResponse struct {
	CheckoutSessionID string `json:"checkout_session_id"`
	CheckoutURL       string `json:"checkout_url"`
	PaymentIntentID   string `json:"payment_intent_id"`
	ClientSecret      string `json:"client_secret,omitempty"`
}

// ConnectAccountStatus represents mentor's Stripe Connect onboarding & payout readiness.
type ConnectAccountStatus struct {
	Connected        bool   `json:"connected"`
	AccountID        string `json:"account_id,omitempty"`
	ChargesEnabled   bool   `json:"charges_enabled"`
	PayoutsEnabled   bool   `json:"payouts_enabled"`
	DetailsSubmitted bool   `json:"details_submitted"`
	OnboardURL       string `json:"onboard_url,omitempty"`
	DashboardURL     string `json:"dashboard_url,omitempty"`
}

// SetupIntentResponse holds client_secret for Stripe Elements to save card directly to Stripe.
type SetupIntentResponse struct {
	ClientSecret   string `json:"client_secret"`
	PublishableKey string `json:"publishable_key,omitempty"`
}

// PaymentMethodDTO holds non-sensitive sanitized card representation from Stripe.
type PaymentMethodDTO struct {
	ID        string `json:"id"`
	Brand     string `json:"brand"`
	Last4     string `json:"last4"`
	ExpMonth  int64  `json:"exp_month"`
	ExpYear   int64  `json:"exp_year"`
	IsDefault bool   `json:"is_default"`
}

type PaymentRepository interface {
	CreatePayment(ctx context.Context, p *Payment) error
	GetPaymentByID(ctx context.Context, id string) (*Payment, error)
	GetPaymentBySessionID(ctx context.Context, sessionID string) (*Payment, error)
	GetPaymentByIntentID(ctx context.Context, intentID string) (*Payment, error)
	GetPaymentsByUser(ctx context.Context, userID, role string) ([]Payment, error)
	UpdatePaymentStatus(ctx context.Context, id, status string) error
	GetMentorEarnings(ctx context.Context, mentorID string) (*MentorEarningsSummary, error)
	GetMenteeExpenditure(ctx context.Context, menteeID string) (*MenteeExpenditureSummary, error)
	GetMentorAnalytics(ctx context.Context, mentorID string) (*MentorRevenueAnalytics, error)
	SaveSubscription(ctx context.Context, sub *Subscription) error
	GetSubscription(ctx context.Context, userID string) (*Subscription, error)
	CancelSubscription(ctx context.Context, userID string) error
	SaveNewsletterSubscriber(ctx context.Context, email, source string) error
	CreatePayout(ctx context.Context, p *Payout) error
	CreatePayoutAtomic(ctx context.Context, p *Payout) error
	UpdatePayoutStatus(ctx context.Context, payoutID, status string) error
	UpdatePayoutStatusWithTransfer(ctx context.Context, payoutID, status, transferID string) error
	GetPayoutsByMentor(ctx context.Context, mentorID string) ([]Payout, error)

	// Coupons
	CreateCoupon(ctx context.Context, c *Coupon) error
	GetCouponByCode(ctx context.Context, code string) (*Coupon, error)
	RecordCouponRedemption(ctx context.Context, couponID, userID, paymentID string, discountCents int64) error

	// Gifting
	CreateGift(ctx context.Context, g *SessionGift) error
	GetGiftByToken(ctx context.Context, token string) (*SessionGift, error)
	RedeemGift(ctx context.Context, token, userID string) error

	// Referrals
	GetOrCreateReferralCode(ctx context.Context, userID string) (*ReferralInfo, error)
	ApplyReferral(ctx context.Context, referrerCode, newUserID string) error

	// Multi-Currency
	GetExchangeRate(ctx context.Context, currency string) (float64, error)
	SetExchangeRate(ctx context.Context, currency string, rate float64) error

	// Webhook Idempotency
	// Webhook Idempotency
	IsWebhookProcessed(ctx context.Context, eventID string) (bool, error)
	RecordProcessedWebhook(ctx context.Context, eventID, source string) (bool, error)

	// Creator Memberships & Surge Rules
	CreateMembershipTier(ctx context.Context, tier *models.MentorMembershipTier) error
	GetMembershipTiers(ctx context.Context, mentorID string) ([]models.MentorMembershipTier, error)
	GetMembershipTierByID(ctx context.Context, id string) (*models.MentorMembershipTier, error)
	DeactivateMembershipTier(ctx context.Context, tierID, mentorID string) error
	SaveTierSubscription(ctx context.Context, sub *models.TierSubscription) error
	GetTierSubscriptions(ctx context.Context, userID, role string) ([]models.TierSubscription, error)
	SaveSurgeRule(ctx context.Context, rule *models.SurgePricingRule) error
	GetSurgeRules(ctx context.Context, mentorID string) ([]models.SurgePricingRule, error)

	// Milestone Escrow Contracts
	CreateMilestoneContract(ctx context.Context, contract *models.MilestoneContract, milestones []models.ContractMilestone) error
	GetMilestoneContract(ctx context.Context, contractID string) (*models.MilestoneContract, []models.ContractMilestone, error)
	ListUserContracts(ctx context.Context, userID, role string) ([]models.MilestoneContract, error)
	SubmitMilestoneProof(ctx context.Context, milestoneID, proofURL string) error
	ReleaseMilestonePayment(ctx context.Context, milestoneID string) error

	// Profiles & Stripe Accounts & Plans
	GetUserEmail(ctx context.Context, userID string) (string, error)
	GetProfileByUserID(ctx context.Context, userID string) (*models.Profile, error)
	UpdateProfileStripeInfo(ctx context.Context, userID, stripeCustomerID, stripeConnectAccountID string, chargesEnabled, payoutsEnabled, onboarded bool) error
	GetSubscriptionPlanBySlug(ctx context.Context, slug string) (*models.SubscriptionPlan, error)
}


type PaymentUsecase interface {
	ProcessPayment(ctx context.Context, menteeID string, req *CreatePaymentRequest) (*Payment, error)
	HandleWebhook(ctx context.Context, req *WebhookEventRequest, signature string) error
	GetPayment(ctx context.Context, id string) (*Payment, error)
	GetUserPayments(ctx context.Context, userID, role string) ([]Payment, error)
	ReleaseEscrow(ctx context.Context, sessionID, requesterID, role string) error
	RefundEscrow(ctx context.Context, sessionID, requesterID, role string) error
	GetMentorEarnings(ctx context.Context, mentorID string) (*MentorEarningsSummary, error)
	GetMenteeExpenditure(ctx context.Context, menteeID string) (*MenteeExpenditureSummary, error)
	GetMentorAnalytics(ctx context.Context, mentorID string) (*MentorRevenueAnalytics, error)
	GetInvoiceDetails(ctx context.Context, paymentID string) (*InvoiceDetails, error)
	RequestPayout(ctx context.Context, mentorID string, req *RequestPayoutRequest) (*Payout, error)
	GetPayouts(ctx context.Context, mentorID string) ([]Payout, error)
	Subscribe(ctx context.Context, userID string, req *SubscribeRequest) (*Subscription, error)
	GetSubscription(ctx context.Context, userID string) (*Subscription, error)
	CancelSubscription(ctx context.Context, userID string) error
	SubscribeNewsletter(ctx context.Context, email, source string) error

	// Stripe Checkout
	CreateCheckoutSession(ctx context.Context, menteeID string, req *CreateCheckoutSessionRequest) (*CheckoutSessionResponse, error)

	// Stripe Connect for Mentors
	CreateConnectAccount(ctx context.Context, mentorID, returnURL, refreshURL string) (*ConnectAccountStatus, error)
	GetConnectStatus(ctx context.Context, mentorID string) (*ConnectAccountStatus, error)
	GetConnectDashboardURL(ctx context.Context, mentorID string) (string, error)

	// Stripe SetupIntent & Zero-Card Payment Methods
	CreateSetupIntent(ctx context.Context, userID, email, name string) (*SetupIntentResponse, error)
	ListPaymentMethods(ctx context.Context, userID string) ([]PaymentMethodDTO, error)
	DeletePaymentMethod(ctx context.Context, userID, pmID string) error

	// Coupons & Gifting & Referrals
	CreateCoupon(ctx context.Context, req *CreateCouponRequest) (*Coupon, error)
	ValidateCoupon(ctx context.Context, code string, amountCents int64) (int64, *Coupon, error)
	GiftSession(ctx context.Context, payerID string, req *GiftSessionRequest) (*SessionGift, error)
	RedeemGift(ctx context.Context, userID string, req *RedeemGiftRequest) (*SessionGift, error)
	GetReferralInfo(ctx context.Context, userID string) (*ReferralInfo, error)
	ProcessReferralSignup(ctx context.Context, code, newUserID string) error

	// Multi-Currency
	ConvertCurrency(ctx context.Context, amountCents int64, fromCurrency, toCurrency string) (int64, float64, error)

	// Creator Membership Clubs & Surge Pricing
	CreateMembershipTier(ctx context.Context, mentorID string, req *CreateMembershipTierRequest) (*MembershipTierDTO, error)
	GetMembershipTiers(ctx context.Context, mentorID string) ([]MembershipTierDTO, error)
	DeactivateMembershipTier(ctx context.Context, tierID, mentorID string) error
	SubscribeToTier(ctx context.Context, menteeID, tierID string) (*TierSubscriptionDTO, error)
	GetTierSubscriptions(ctx context.Context, userID, role string) ([]TierSubscriptionDTO, error)
	SaveSurgeRule(ctx context.Context, mentorID string, req *SaveSurgeRuleRequest) (*SurgeRuleDTO, error)
	GetSurgeRules(ctx context.Context, mentorID string) ([]SurgeRuleDTO, error)

	// Milestone Escrow Contracts
	CreateContract(ctx context.Context, mentorID string, req *CreateMilestoneContractRequest) (*MilestoneContractDTO, error)
	GetContract(ctx context.Context, contractID string) (*MilestoneContractDTO, error)
	ListContracts(ctx context.Context, userID, role string) ([]MilestoneContractDTO, error)
	SubmitMilestone(ctx context.Context, milestoneID string, req *SubmitMilestoneProofRequest) error
	ReleaseMilestone(ctx context.Context, menteeID, milestoneID string) error
}

type CreateMembershipTierRequest struct {
	Name       string `json:"name"`
	PriceCents int64  `json:"price_cents"`
	Interval   string `json:"interval"` // "monthly", "yearly"
	Perks      string `json:"perks"`
}

type MembershipTierDTO struct {
	ID         string `json:"id"`
	MentorID   string `json:"mentor_id"`
	Name       string `json:"name"`
	PriceCents int64  `json:"price_cents"`
	Interval   string `json:"interval"`
	Perks      string `json:"perks"`
	IsActive   bool   `json:"is_active"`
}

type TierSubscriptionDTO struct {
	ID           string    `json:"id"`
	TierID       string    `json:"tier_id"`
	MentorID     string    `json:"mentor_id"`
	SubscriberID string    `json:"subscriber_id"`
	Status       string    `json:"status"`
	CurrentEnd   time.Time `json:"current_end"`
}

type SaveSurgeRuleRequest struct {
	DayOfWeek         int `json:"day_of_week"`
	StartHour         int `json:"start_hour"`
	EndHour           int `json:"end_hour"`
	MultiplierPercent int `json:"multiplier_percent"`
}

type SurgeRuleDTO struct {
	ID                string `json:"id"`
	MentorID          string `json:"mentor_id"`
	DayOfWeek         int    `json:"day_of_week"`
	StartHour         int    `json:"start_hour"`
	EndHour           int    `json:"end_hour"`
	MultiplierPercent int    `json:"multiplier_percent"`
	IsActive          bool   `json:"is_active"`
}

// Milestone Escrow Contracts

type CreateContractMilestoneRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	AmountCents int64  `json:"amount_cents"`
	OrderIndex  int    `json:"order_index"`
}

type CreateMilestoneContractRequest struct {
	MenteeID         string                           `json:"mentee_id"`
	Title            string                           `json:"title"`
	Description      string                           `json:"description"`
	TotalAmountCents int64                            `json:"total_amount_cents"`
	Currency         string                           `json:"currency"`
	Milestones       []CreateContractMilestoneRequest `json:"milestones"`
}

type SubmitMilestoneProofRequest struct {
	ProofOfWorkURL string `json:"proof_of_work_url"`
}

type ContractMilestoneDTO struct {
	ID             string     `json:"id"`
	ContractID     string     `json:"contract_id"`
	Title          string     `json:"title"`
	Description    string     `json:"description"`
	AmountCents    int64      `json:"amount_cents"`
	OrderIndex     int        `json:"order_index"`
	Status         string     `json:"status"`
	ProofOfWorkURL string     `json:"proof_of_work_url,omitempty"`
	SubmittedAt    *time.Time `json:"submitted_at,omitempty"`
	ApprovedAt     *time.Time `json:"approved_at,omitempty"`
	ReleasedAt     *time.Time `json:"released_at,omitempty"`
}

type MilestoneContractDTO struct {
	ID               string                 `json:"id"`
	MentorID         string                 `json:"mentor_id"`
	MenteeID         string                 `json:"mentee_id"`
	Title            string                 `json:"title"`
	Description      string                 `json:"description"`
	TotalAmountCents int64                  `json:"total_amount_cents"`
	Currency         string                 `json:"currency"`
	Status           string                 `json:"status"`
	CreatedAt        time.Time              `json:"created_at"`
	Milestones       []ContractMilestoneDTO `json:"milestones"`
}

