package usecase

import (
	"context"
	"errors"
	"testing"

	"promentor/internal/payment/domain"
	"promentor/pkg/models"
)

type mockPaymentRepo struct {
	payments        map[string]*domain.Payment
	sessionPay      map[string]*domain.Payment
	payouts         map[string][]domain.Payout
	subscriptions   map[string]*domain.Subscription
	processedEvents map[string]bool
}

func newMockPaymentRepo() *mockPaymentRepo {
	return &mockPaymentRepo{
		payments:        make(map[string]*domain.Payment),
		sessionPay:      make(map[string]*domain.Payment),
		payouts:         make(map[string][]domain.Payout),
		subscriptions:   make(map[string]*domain.Subscription),
		processedEvents: make(map[string]bool),
	}
}

func (m *mockPaymentRepo) CreatePayment(ctx context.Context, p *domain.Payment) error {
	p.ID = "pay-123"
	m.payments[p.ID] = p
	m.sessionPay[p.SessionID] = p
	return nil
}

func (m *mockPaymentRepo) GetPaymentByID(ctx context.Context, id string) (*domain.Payment, error) {
	if p, ok := m.payments[id]; ok {
		return p, nil
	}
	return nil, domain.ErrPaymentNotFound
}

func (m *mockPaymentRepo) GetPaymentBySessionID(ctx context.Context, sessionID string) (*domain.Payment, error) {
	if p, ok := m.sessionPay[sessionID]; ok {
		return p, nil
	}
	return nil, domain.ErrPaymentNotFound
}

func (m *mockPaymentRepo) GetPaymentByIntentID(ctx context.Context, intentID string) (*domain.Payment, error) {
	for _, p := range m.payments {
		if p.PaymentIntentID == intentID {
			return p, nil
		}
	}
	return nil, domain.ErrPaymentNotFound
}

func (m *mockPaymentRepo) GetPaymentsByUser(ctx context.Context, userID, role string) ([]domain.Payment, error) {
	var list []domain.Payment
	for _, p := range m.payments {
		if p.MenteeID == userID || p.MentorID == userID {
			list = append(list, *p)
		}
	}
	return list, nil
}

func (m *mockPaymentRepo) UpdatePaymentStatus(ctx context.Context, id, status string) error {
	if p, ok := m.payments[id]; ok {
		p.Status = status
		return nil
	}
	return domain.ErrPaymentNotFound
}

func (m *mockPaymentRepo) GetMentorEarnings(ctx context.Context, mentorID string) (*domain.MentorEarningsSummary, error) {
	var released, escrowed, withdrawn int64
	for _, p := range m.payments {
		if p.MentorID == mentorID {
			if p.Status == "released" {
				released += p.MentorPayoutCents
			} else if p.Status == "held_in_escrow" {
				escrowed += p.MentorPayoutCents
			}
		}
	}
	for _, po := range m.payouts[mentorID] {
		if po.Status != "failed" {
			withdrawn += po.AmountCents
		}
	}
	avail := released - withdrawn
	if avail < 0 {
		avail = 0
	}
	return &domain.MentorEarningsSummary{
		TotalEarningsCents:    released,
		ReleasedEarningsCents: released,
		HeldInEscrowCents:     escrowed,
		AvailablePayoutCents:  avail,
		Currency:              "USD",
	}, nil
}

func (m *mockPaymentRepo) GetMenteeExpenditure(ctx context.Context, menteeID string) (*domain.MenteeExpenditureSummary, error) {
	return &domain.MenteeExpenditureSummary{Currency: "USD"}, nil
}

func (m *mockPaymentRepo) CreatePayout(ctx context.Context, p *domain.Payout) error {
	p.ID = "payout-123"
	m.payouts[p.MentorID] = append(m.payouts[p.MentorID], *p)
	return nil
}

func (m *mockPaymentRepo) CreatePayoutAtomic(ctx context.Context, p *domain.Payout) error {
	summary, err := m.GetMentorEarnings(ctx, p.MentorID)
	if err != nil {
		return err
	}
	if p.AmountCents > summary.AvailablePayoutCents {
		return domain.ErrInsufficientBalance
	}
	p.ID = "payout-123"
	m.payouts[p.MentorID] = append(m.payouts[p.MentorID], *p)
	return nil
}

func (m *mockPaymentRepo) UpdatePayoutStatus(ctx context.Context, payoutID, status string) error {
	return nil
}

func (m *mockPaymentRepo) UpdatePayoutStatusWithTransfer(ctx context.Context, payoutID, status, transferID string) error {
	return nil
}

func (m *mockPaymentRepo) GetPayoutsByMentor(ctx context.Context, mentorID string) ([]domain.Payout, error) {
	return m.payouts[mentorID], nil
}

func (m *mockPaymentRepo) SaveSubscription(ctx context.Context, sub *domain.Subscription) error {
	m.subscriptions[sub.UserID] = sub
	return nil
}

func (m *mockPaymentRepo) GetSubscription(ctx context.Context, userID string) (*domain.Subscription, error) {
	if s, ok := m.subscriptions[userID]; ok {
		return s, nil
	}
	return nil, errors.New("not found")
}

func (m *mockPaymentRepo) CancelSubscription(ctx context.Context, userID string) error {
	if s, ok := m.subscriptions[userID]; ok {
		s.Status = "canceled"
		s.Tier = "free"
		return nil
	}
	return errors.New("not found")
}

func (m *mockPaymentRepo) SaveNewsletterSubscriber(ctx context.Context, email, source string) error {
	return nil
}

func (m *mockPaymentRepo) GetMentorAnalytics(ctx context.Context, mentorID string) (*domain.MentorRevenueAnalytics, error) {
	return &domain.MentorRevenueAnalytics{TotalRevenueCents: 10000}, nil
}
func (m *mockPaymentRepo) CreateCoupon(ctx context.Context, c *domain.Coupon) error {
	c.ID = "coup-1"
	return nil
}
func (m *mockPaymentRepo) GetCouponByCode(ctx context.Context, code string) (*domain.Coupon, error) {
	if code == "SAVE20" {
		return &domain.Coupon{ID: "coup-1", Code: "SAVE20", DiscountType: "percentage", DiscountValue: 20, IsActive: true}, nil
	}
	return nil, domain.ErrInvalidCoupon
}
func (m *mockPaymentRepo) RecordCouponRedemption(ctx context.Context, couponID, userID, paymentID string, discountCents int64) error {
	return nil
}
func (m *mockPaymentRepo) CreateGift(ctx context.Context, g *domain.SessionGift) error {
	g.ID = "gift-1"
	return nil
}
func (m *mockPaymentRepo) GetGiftByToken(ctx context.Context, token string) (*domain.SessionGift, error) {
	return &domain.SessionGift{ID: "gift-1", RedemptionToken: token, Status: "pending"}, nil
}
func (m *mockPaymentRepo) RedeemGift(ctx context.Context, token, userID string) error {
	return nil
}
func (m *mockPaymentRepo) GetOrCreateReferralCode(ctx context.Context, userID string) (*domain.ReferralInfo, error) {
	return &domain.ReferralInfo{Code: "REF-TEST", TotalReferred: 2, TotalEarnedCents: 2000}, nil
}
func (m *mockPaymentRepo) ApplyReferral(ctx context.Context, referrerCode, newUserID string) error {
	return nil
}
func (m *mockPaymentRepo) GetExchangeRate(ctx context.Context, currency string) (float64, error) {
	if currency == "EUR" {
		return 0.9, nil
	}
	return 1.0, nil
}
func (m *mockPaymentRepo) SetExchangeRate(ctx context.Context, currency string, rate float64) error {
	return nil
}
func (m *mockPaymentRepo) IsWebhookProcessed(ctx context.Context, eventID string) (bool, error) {
	if eventID == "" {
		return false, nil
	}
	return m.processedEvents[eventID], nil
}

func (m *mockPaymentRepo) RecordProcessedWebhook(ctx context.Context, eventID, source string) (bool, error) {
	if eventID == "" {
		return true, nil
	}
	if m.processedEvents[eventID] {
		return false, nil
	}
	m.processedEvents[eventID] = true
	return true, nil
}
func (m *mockPaymentRepo) CreateMembershipTier(ctx context.Context, tier *models.MentorMembershipTier) error {
	tier.ID = "tier-1"
	return nil
}
func (m *mockPaymentRepo) GetMembershipTiers(ctx context.Context, mentorID string) ([]models.MentorMembershipTier, error) {
	return []models.MentorMembershipTier{{ID: "tier-1", MentorID: mentorID, Name: "VIP"}}, nil
}
func (m *mockPaymentRepo) GetMembershipTierByID(ctx context.Context, id string) (*models.MentorMembershipTier, error) {
	return &models.MentorMembershipTier{ID: id, MentorID: "mentor-1", Name: "VIP", IsActive: true}, nil
}
func (m *mockPaymentRepo) DeactivateMembershipTier(ctx context.Context, tierID, mentorID string) error {
	return nil
}
func (m *mockPaymentRepo) SaveTierSubscription(ctx context.Context, sub *models.TierSubscription) error {
	sub.ID = "sub-1"
	return nil
}
func (m *mockPaymentRepo) GetTierSubscriptions(ctx context.Context, userID, role string) ([]models.TierSubscription, error) {
	return []models.TierSubscription{{ID: "sub-1", TierID: "tier-1", SubscriberID: userID}}, nil
}
func (m *mockPaymentRepo) SaveSurgeRule(ctx context.Context, rule *models.SurgePricingRule) error {
	rule.ID = "surge-1"
	return nil
}
func (m *mockPaymentRepo) GetSurgeRules(ctx context.Context, mentorID string) ([]models.SurgePricingRule, error) {
	return []models.SurgePricingRule{{ID: "surge-1", MentorID: mentorID, MultiplierPercent: 150}}, nil
}
func (m *mockPaymentRepo) CreateMilestoneContract(ctx context.Context, contract *models.MilestoneContract, milestones []models.ContractMilestone) error {
	contract.ID = "cnt-1"
	return nil
}
func (m *mockPaymentRepo) GetMilestoneContract(ctx context.Context, contractID string) (*models.MilestoneContract, []models.ContractMilestone, error) {
	return &models.MilestoneContract{ID: contractID, Title: "Mentorship Contract", TotalAmountCents: 50000}, []models.ContractMilestone{{ID: "ms-1", Title: "Phase 1", AmountCents: 25000}}, nil
}
func (m *mockPaymentRepo) ListUserContracts(ctx context.Context, userID, role string) ([]models.MilestoneContract, error) {
	return []models.MilestoneContract{{ID: "cnt-1", Title: "Mentorship Contract"}}, nil
}
func (m *mockPaymentRepo) SubmitMilestoneProof(ctx context.Context, milestoneID, proofURL string) error {
	return nil
}
func (m *mockPaymentRepo) ReleaseMilestonePayment(ctx context.Context, milestoneID string) error {
	return nil
}
func (m *mockPaymentRepo) GetUserEmail(ctx context.Context, userID string) (string, error) {
	return "user@getpromentor.com", nil
}
func (m *mockPaymentRepo) GetSubscriptionPlanBySlug(ctx context.Context, slug string) (*models.SubscriptionPlan, error) {
	return nil, errors.New("not found")
}
func (m *mockPaymentRepo) GetProfileByUserID(ctx context.Context, userID string) (*models.Profile, error) {
	return &models.Profile{
		UserID:                 userID,
		StripeCustomerID:       "cus_test123",
		StripeConnectAccountID: "acct_test123",
	}, nil
}
func (m *mockPaymentRepo) UpdateProfileStripeInfo(ctx context.Context, userID, stripeCustomerID, stripeConnectAccountID string, chargesEnabled, payoutsEnabled, onboarded bool) error {
	return nil
}



func TestProcessPayment_PlatformFeeAndDuplicateCheck(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)

	ctx := context.Background()
	req := &domain.CreatePaymentRequest{
		SessionID:   "sess-1",
		MentorID:    "mentor-1",
		AmountCents: 10000, // $100.00
		Currency:    "USD",
	}

	payment, err := uc.ProcessPayment(ctx, "mentee-1", req)
	if err != nil {
		t.Fatalf("unexpected ProcessPayment error: %v", err)
	}

	// 15% Platform fee: $15, Mentor payout: $85
	if payment.PlatformFeeCents != 1500 {
		t.Errorf("expected platform fee 1500 cents, got %d", payment.PlatformFeeCents)
	}
	if payment.MentorPayoutCents != 8500 {
		t.Errorf("expected mentor payout 8500 cents, got %d", payment.MentorPayoutCents)
	}
	if payment.Status != "held_in_escrow" {
		t.Errorf("expected status 'held_in_escrow', got %s", payment.Status)
	}

	// Duplicate payment attempt should fail (Gap 9)
	_, err = uc.ProcessPayment(ctx, "mentee-1", req)
	if err == nil {
		t.Error("expected error for duplicate payment on same session, got nil")
	}
}

func TestRequestPayout_MinimumThreshold(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	// Below minimum ($10.00 = 1000 cents)
	_, err := uc.RequestPayout(ctx, "mentor-1", &domain.RequestPayoutRequest{
		AmountCents:       500,
		PayoutMethod:      "bank_transfer",
		PayoutDestination: "account-123",
	})
	if err == nil || err.Error() != "minimum payout amount is $10.00 (1000 cents)" {
		t.Errorf("expected min payout error, got %v", err)
	}

	// Exactly at minimum (1000 cents) fails on balance but not on threshold
	_, err = uc.RequestPayout(ctx, "mentor-1", &domain.RequestPayoutRequest{
		AmountCents:       1000,
		PayoutMethod:      "bank_transfer",
		PayoutDestination: "account-123",
	})
	if !errors.Is(err, domain.ErrInsufficientBalance) {
		t.Errorf("expected ErrInsufficientBalance (not threshold error), got %v", err)
	}
}

func TestRequestPayout_AvailableBalanceCheck(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	// Initial balance is 0 (uses amount >= 1000 to pass threshold check)
	_, err := uc.RequestPayout(ctx, "mentor-1", &domain.RequestPayoutRequest{
		AmountCents:       5000,
		PayoutMethod:      "bank_transfer",
		PayoutDestination: "account-123",
	})
	if !errors.Is(err, domain.ErrInsufficientBalance) {
		t.Errorf("expected ErrInsufficientBalance, got %v", err)
	}

	// Create and release a payment
	payment := &domain.Payment{
		ID:                "pay-1",
		SessionID:         "sess-1",
		MentorID:          "mentor-1",
		MenteeID:          "mentee-1",
		AmountCents:       10000,
		MentorPayoutCents: 8500,
		Status:            "released",
	}
	repo.payments[payment.ID] = payment

	// Now request payout <= 8500
	payout, err := uc.RequestPayout(ctx, "mentor-1", &domain.RequestPayoutRequest{
		AmountCents:       5000,
		PayoutMethod:      "bank_transfer",
		PayoutDestination: "account-123",
	})
	if err != nil {
		t.Fatalf("unexpected error requesting payout: %v", err)
	}
	if payout.AmountCents != 5000 {
		t.Errorf("expected payout 5000, got %d", payout.AmountCents)
	}

	// Request remaining 3500 succeeds
	_, err = uc.RequestPayout(ctx, "mentor-1", &domain.RequestPayoutRequest{
		AmountCents:       3500,
		PayoutMethod:      "bank_transfer",
		PayoutDestination: "account-123",
	})
	if err != nil {
		t.Fatalf("unexpected error requesting remaining balance: %v", err)
	}

	// Further request fails due to pending payouts locked (Gap 11)
	_, err = uc.RequestPayout(ctx, "mentor-1", &domain.RequestPayoutRequest{
		AmountCents:       1000,
		PayoutMethod:      "bank_transfer",
		PayoutDestination: "account-123",
	})
	if !errors.Is(err, domain.ErrInsufficientBalance) {
		t.Errorf("expected ErrInsufficientBalance after pending payouts deducted, got %v", err)
	}
}

func TestConvertCurrency(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	// 100 USD to EUR (at rate 0.9) => 90 EUR
	converted, rate, err := uc.ConvertCurrency(ctx, 10000, "USD", "EUR")
	if err != nil {
		t.Fatalf("convert currency error: %v", err)
	}
	if converted != 9000 || rate != 0.9 {
		t.Errorf("expected 9000 cents EUR and rate 0.9, got %d and %f", converted, rate)
	}
}

func TestCreateCheckoutSession(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	req := &domain.CreateCheckoutSessionRequest{
		SessionID:   "sess-checkout-1",
		MentorID:    "mentor-1",
		AmountCents: 5000,
		Currency:    "USD",
		SuccessURL:  "http://localhost:3000/success",
		CancelURL:   "http://localhost:3000/cancel",
	}

	res, err := uc.CreateCheckoutSession(ctx, "mentee-1", req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.CheckoutSessionID == "" {
		t.Errorf("expected non-empty CheckoutSessionID")
	}
	if res.CheckoutURL == "" {
		t.Errorf("expected non-empty CheckoutURL")
	}
}

func TestReleaseAndRefundEscrow(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	p := &domain.Payment{
		ID:                "pay-escrow-1",
		SessionID:         "sess-escrow-1",
		MenteeID:          "mentee-1",
		MentorID:          "mentor-1",
		AmountCents:       5000,
		MentorPayoutCents: 4250,
		Status:            "held_in_escrow",
		PaymentIntentID:   "pi_mock_123",
	}
	repo.payments[p.ID] = p
	repo.sessionPay[p.SessionID] = p

	// Mentor cannot unilaterally release their own escrow
	if err := uc.ReleaseEscrow(ctx, "sess-escrow-1", "mentor-1", "mentor"); err != domain.ErrPaymentForbidden {
		t.Fatalf("expected ErrPaymentForbidden when mentor tries to release escrow, got %v", err)
	}

	// Release Escrow
	err := uc.ReleaseEscrow(ctx, "sess-escrow-1", "mentee-1", "mentee")
	if err != nil {
		t.Fatalf("ReleaseEscrow failed: %v", err)
	}
	if repo.payments["pay-escrow-1"].Status != "released" {
		t.Errorf("expected status 'released', got '%s'", repo.payments["pay-escrow-1"].Status)
	}

	// Refund another escrow
	p2 := &domain.Payment{
		ID:                "pay-escrow-2",
		SessionID:         "sess-escrow-2",
		MenteeID:          "mentee-1",
		MentorID:          "mentor-1",
		AmountCents:       5000,
		MentorPayoutCents: 4250,
		Status:            "held_in_escrow",
		PaymentIntentID:   "pi_mock_456",
	}
	repo.payments[p2.ID] = p2
	repo.sessionPay[p2.SessionID] = p2

	err = uc.RefundEscrow(ctx, "sess-escrow-2", "mentee-1", "mentee")
	if err != nil {
		t.Fatalf("RefundEscrow failed: %v", err)
	}
	if repo.payments["pay-escrow-2"].Status != "refunded" {
		t.Errorf("expected status 'refunded', got '%s'", repo.payments["pay-escrow-2"].Status)
	}
}

func TestHandleWebhook(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	p := &domain.Payment{
		ID:              "pay-wh-1",
		SessionID:       "sess-wh-1",
		Status:          "pending",
		PaymentIntentID: "pi_webhook_test_123",
	}
	repo.payments[p.ID] = p

	// First event should process
	err := uc.HandleWebhook(ctx, &domain.WebhookEventRequest{
		EventID:         "evt_test_dedup_001",
		Type:            "payment_intent.succeeded",
		PaymentIntentID: "pi_webhook_test_123",
	}, "")
	if err != nil {
		t.Fatalf("HandleWebhook failed: %v", err)
	}
	if repo.payments["pay-wh-1"].Status != "held_in_escrow" {
		t.Errorf("expected status 'held_in_escrow', got '%s'", repo.payments["pay-wh-1"].Status)
	}

	// Change status back to test deduplication
	repo.payments["pay-wh-1"].Status = "released"

	// Replayed event with same EventID should be skipped (idempotent)
	err = uc.HandleWebhook(ctx, &domain.WebhookEventRequest{
		EventID:         "evt_test_dedup_001",
		Type:            "payment_intent.succeeded",
		PaymentIntentID: "pi_webhook_test_123",
	}, "")
	if err != nil {
		t.Fatalf("Replayed HandleWebhook failed: %v", err)
	}
	if repo.payments["pay-wh-1"].Status != "released" {
		t.Errorf("expected status to remain 'released' on replayed webhook, got '%s'", repo.payments["pay-wh-1"].Status)
	}
}

func TestSubscriptionLifecycle(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	// Unconfigured paid tier must fail when no Admin plan exists
	if _, err := uc.Subscribe(ctx, "user-sub-1", &domain.SubscribeRequest{
		Tier: "premium_monthly",
	}); err == nil {
		t.Fatalf("expected error subscribing to unconfigured tier when no admin plan exists")
	}

	sub, err := uc.Subscribe(ctx, "user-sub-1", &domain.SubscribeRequest{
		Tier: "free",
	})
	if err != nil {
		t.Fatalf("Subscribe failed: %v", err)
	}
	if sub.Tier != "free" || sub.Status != "active" {
		t.Errorf("unexpected subscription: %+v", sub)
	}

	fetched, err := uc.GetSubscription(ctx, "user-sub-1")
	if err != nil {
		t.Fatalf("GetSubscription failed: %v", err)
	}
	if fetched.ID != sub.ID {
		t.Errorf("expected sub ID %s, got %s", sub.ID, fetched.ID)
	}
}

func TestCouponsAndGifting(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	// Coupon validation
	discount, coupon, err := uc.ValidateCoupon(ctx, "SAVE20", 10000)
	if err != nil {
		t.Fatalf("ValidateCoupon error: %v", err)
	}
	if discount != 2000 || coupon == nil {
		t.Errorf("expected discount 2000, got %d", discount)
	}

	// Gift session
	gift, err := uc.GiftSession(ctx, "payer-1", &domain.GiftSessionRequest{
		MentorID:       "mentor-1",
		RecipientEmail: "friend@example.com",
		AmountCents:    5000,
		Currency:       "USD",
	})
	if err != nil {
		t.Fatalf("GiftSession error: %v", err)
	}
	if gift.RedemptionToken == "" {
		t.Errorf("expected non-empty redemption token")
	}

	// Redeem gift
	redeemed, err := uc.RedeemGift(ctx, "recipient-1", &domain.RedeemGiftRequest{
		RedemptionToken: gift.RedemptionToken,
	})
	if err != nil {
		t.Fatalf("RedeemGift error: %v", err)
	}
	if redeemed == nil {
		t.Errorf("expected redeemed gift")
	}
}

func TestStripeConnectAndPaymentMethods(t *testing.T) {
	repo := newMockPaymentRepo()
	uc := NewPaymentUsecase(repo)
	ctx := context.Background()

	// Get Connect Status with existing Stripe account
	status, err := uc.GetConnectStatus(ctx, "mentor-1")
	if err != nil {
		t.Fatalf("GetConnectStatus error: %v", err)
	}
	if status == nil {
		t.Fatalf("expected non-nil status")
	}

	// List Payment Methods (falls back gracefully without live stripe key in test)
	pms, err := uc.ListPaymentMethods(ctx, "mentee-1")
	if err != nil {
		t.Fatalf("ListPaymentMethods error: %v", err)
	}
	if pms == nil {
		t.Errorf("expected non-nil pms slice")
	}
}

