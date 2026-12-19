package usecase

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"promentor/internal/payment/domain"
	"promentor/pkg/config"
	"promentor/pkg/db"
	"promentor/pkg/logger"
	"promentor/pkg/models"
	"promentor/pkg/stripe"

	"go.uber.org/zap"
)

type paymentUsecase struct {
	repo domain.PaymentRepository
}

func NewPaymentUsecase(r domain.PaymentRepository) domain.PaymentUsecase {
	return &paymentUsecase{repo: r}
}

func (u *paymentUsecase) ProcessPayment(ctx context.Context, menteeID string, req *domain.CreatePaymentRequest) (*domain.Payment, error) {
	if req.AmountCents <= 0 {
		return nil, errors.New("amount_cents must be greater than zero")
	}

	baseAmount := req.AmountCents
	if req.IsPeakHour {
		// +20% surge rate
		baseAmount = baseAmount * 120 / 100
	}

	var discountCents int64
	var couponID string
	if req.CouponCode != "" {
		discount, coupon, err := u.ValidateCoupon(ctx, req.CouponCode, baseAmount)
		if err == nil && coupon != nil {
			discountCents = discount
			couponID = coupon.ID
		}
	}

	chargeAmount := baseAmount - discountCents
	if chargeAmount < 0 {
		chargeAmount = 0
	}

	var taxCents int64
	if req.TaxRate > 0 {
		taxCents = int64(float64(chargeAmount) * req.TaxRate)
	}

	totalAmount := chargeAmount + taxCents

	// Idempotency check if sessionID is provided and not gift
	if req.SessionID != "" && !req.IsGift {
		existing, err := u.repo.GetPaymentBySessionID(ctx, req.SessionID)
		if err == nil && existing != nil && existing.Status != "failed" && existing.Status != "refunded" {
			return nil, errors.New("payment for this session already exists")
		}
	}

	currency := strings.ToUpper(req.Currency)
	if currency == "" {
		currency = "USD"
	}

	// 15% Platform Commission
	platformFee := chargeAmount * 15 / 100
	mentorPayout := chargeAmount - platformFee

	escrowUntil := time.Now().UTC().Add(48 * time.Hour)

	// Create real Stripe PaymentIntent if Stripe secret key is configured
	var intentID string
	var stripeCustomerID string
	meta := map[string]string{
		"mentee_id":  menteeID,
		"mentor_id":  req.MentorID,
		"session_id": req.SessionID,
		"is_gift":    fmt.Sprintf("%t", req.IsGift),
	}
	if req.CouponCode != "" {
		meta["coupon_code"] = req.CouponCode
	}

	stripeRes, err := stripe.CreatePaymentIntent(ctx, totalAmount, strings.ToLower(currency), meta)
	if err == nil && stripeRes != nil {
		intentID = stripeRes.ID
	} else {
		env := strings.ToLower(config.Get("APP_ENV", "development"))
		if env == "production" || env == "prod" || env == "staging" {
			return nil, fmt.Errorf("stripe payment processing failed: %w", err)
		}
		// Fallback for mock/test environments without active Stripe API keys
		intentID = fmt.Sprintf("pi_%s_%d", menteeID, time.Now().UnixNano())
		logger.Log.Warn("Stripe CreatePaymentIntent fallback used in non-production", zap.Error(err))
	}

	var giftToken string
	if req.IsGift {
		tokenBytes := make([]byte, 16)
		_, _ = rand.Read(tokenBytes)
		giftToken = hex.EncodeToString(tokenBytes)
	}

	payment := &domain.Payment{
		SessionID:          req.SessionID,
		MenteeID:           menteeID,
		MentorID:           req.MentorID,
		AmountCents:        totalAmount,
		PlatformFeeCents:   platformFee,
		MentorPayoutCents:  mentorPayout,
		DiscountCents:      discountCents,
		TaxCents:           taxCents,
		TaxRate:            req.TaxRate,
		CouponID:           couponID,
		IsGift:             req.IsGift,
		GiftRecipientEmail: req.GiftRecipientEmail,
		GiftToken:          giftToken,
		Currency:           currency,
		Status:             "held_in_escrow",
		PaymentIntentID:    intentID,
		StripeCustomerID:   stripeCustomerID,
		EscrowUntil:        &escrowUntil,
	}

	if err := u.repo.CreatePayment(ctx, payment); err != nil {
		return nil, err
	}

	if couponID != "" {
		_ = u.repo.RecordCouponRedemption(ctx, couponID, menteeID, payment.ID, discountCents)
	}

	if req.IsGift && giftToken != "" {
		gift := &domain.SessionGift{
			PayerID:         menteeID,
			RecipientEmail:  req.GiftRecipientEmail,
			RedemptionToken: giftToken,
			PaymentID:       payment.ID,
		}
		_ = u.repo.CreateGift(ctx, gift)
	}

	return payment, nil
}

func (u *paymentUsecase) CreateCheckoutSession(ctx context.Context, menteeID string, req *domain.CreateCheckoutSessionRequest) (*domain.CheckoutSessionResponse, error) {
	if req.AmountCents <= 0 {
		return nil, errors.New("amount_cents must be greater than zero")
	}
	if req.MentorID == "" {
		return nil, errors.New("mentor_id is required")
	}

	currency := strings.ToLower(req.Currency)
	if currency == "" {
		currency = "usd"
	}

	successURL := req.SuccessURL
	if successURL == "" {
		successURL = config.Get("APP_URL", "http://localhost:3000") + "/sessions/payment/success?session_id=" + req.SessionID
	}
	cancelURL := req.CancelURL
	if cancelURL == "" {
		cancelURL = config.Get("APP_URL", "http://localhost:3000") + "/sessions/payment/cancel?session_id=" + req.SessionID
	}

	meta := map[string]string{
		"mentee_id":  menteeID,
		"mentor_id":  req.MentorID,
		"session_id": req.SessionID,
	}
	if req.CouponCode != "" {
		meta["coupon_code"] = req.CouponCode
	}

	csRes, err := stripe.CreateCheckoutSession(ctx, req.AmountCents, currency, successURL, cancelURL, meta)
	if err != nil {
		env := strings.ToLower(config.Get("APP_ENV", "development"))
		if env == "production" || env == "prod" || env == "staging" {
			return nil, fmt.Errorf("stripe checkout session creation failed: %w", err)
		}
		logger.Log.Warn("Stripe CreateCheckoutSession fallback used in non-production", zap.Error(err))
		sessionID := fmt.Sprintf("cs_mock_%s_%d", menteeID, time.Now().UnixNano())
		return &domain.CheckoutSessionResponse{
			CheckoutSessionID: sessionID,
			CheckoutURL:       fmt.Sprintf("%s&mock_session=%s", successURL, sessionID),
			PaymentIntentID:   fmt.Sprintf("pi_mock_%d", time.Now().UnixNano()),
		}, nil
	}

	return &domain.CheckoutSessionResponse{
		CheckoutSessionID: csRes.ID,
		CheckoutURL:       csRes.URL,
		PaymentIntentID:   csRes.PaymentIntentID,
	}, nil
}

func (u *paymentUsecase) HandleWebhook(ctx context.Context, req *domain.WebhookEventRequest, signature string) error {
	logger.Log.Info("processing payment webhook",
		zap.String("event_id", req.EventID),
		zap.String("type", req.Type),
		zap.String("payment_intent_id", req.PaymentIntentID),
	)

	if req.EventID != "" {
		processed, err := u.repo.IsWebhookProcessed(ctx, req.EventID)
		if err != nil {
			return err
		}
		if processed {
			logger.Log.Info("webhook event already processed, skipping", zap.String("event_id", req.EventID))
			return nil
		}
	}

	var processErr error
	switch req.Type {
	case "payment_intent.succeeded":
		p, err := u.repo.GetPaymentByIntentID(ctx, req.PaymentIntentID)
		if err != nil {
			return err
		}
		processErr = u.repo.UpdatePaymentStatus(ctx, p.ID, "held_in_escrow")

	case "payment_intent.payment_failed":
		p, err := u.repo.GetPaymentByIntentID(ctx, req.PaymentIntentID)
		if err != nil {
			return err
		}
		processErr = u.repo.UpdatePaymentStatus(ctx, p.ID, "failed")

	case "charge.refunded":
		p, err := u.repo.GetPaymentByIntentID(ctx, req.PaymentIntentID)
		if err != nil {
			return err
		}
		processErr = u.repo.UpdatePaymentStatus(ctx, p.ID, "refunded")

	case "customer.subscription.deleted":
		if req.UserID != "" {
			sub, err := u.repo.GetSubscription(ctx, req.UserID)
			if err == nil && sub != nil {
				sub.Status = "cancelled"
				_ = u.repo.SaveSubscription(ctx, sub)
			}
		}

	default:
		// Unhandled event type, no-op
	}

	if processErr != nil {
		return processErr
	}

	// Only record as successfully processed if the action succeeded
	if req.EventID != "" {
		_, _ = u.repo.RecordProcessedWebhook(ctx, req.EventID, "stripe")
	}

	return nil
}

func (u *paymentUsecase) GetPayment(ctx context.Context, id string) (*domain.Payment, error) {
	return u.repo.GetPaymentByID(ctx, id)
}

func (u *paymentUsecase) GetUserPayments(ctx context.Context, userID, role string) ([]domain.Payment, error) {
	return u.repo.GetPaymentsByUser(ctx, userID, role)
}

func (u *paymentUsecase) ReleaseEscrow(ctx context.Context, sessionID, requesterID, role string) error {
	p, err := u.repo.GetPaymentBySessionID(ctx, sessionID)
	if err != nil {
		return err
	}
	// Only the paying mentee (confirming delivery) or authorized finance/platform admins may release escrow.
	// Mentors cannot unilaterally release their own escrowed funds.
	if role != "admin" && role != "super_admin" && role != "finance_manager" && requesterID != p.MenteeID {
		return domain.ErrPaymentForbidden
	}
	if p.Status != "held_in_escrow" {
		return fmt.Errorf("payment cannot be released: current status is '%s'", p.Status)
	}
	return u.repo.UpdatePaymentStatus(ctx, p.ID, "released")
}

func (u *paymentUsecase) RefundEscrow(ctx context.Context, sessionID, requesterID, role string) error {
	p, err := u.repo.GetPaymentBySessionID(ctx, sessionID)
	if err != nil {
		return err
	}
	isAdmin := role == "admin" || role == "super_admin" || role == "finance_manager"
	isMentor := requesterID == p.MentorID
	isMentee := requesterID == p.MenteeID
	if !isAdmin && !isMentor && !isMentee {
		return domain.ErrPaymentForbidden
	}
	if p.Status != "held_in_escrow" {
		return fmt.Errorf("payment cannot be refunded: current status is '%s'", p.Status)
	}
	// Mentees cannot unilaterally refund escrow for sessions already in progress or completed;
	// they must open a dispute for admin arbitration.
	if isMentee && !isAdmin && db.DB != nil {
		var sess struct{ Status string }
		if err := db.DB.WithContext(ctx).Table("sessions").Select("status").Where("id = ?", sessionID).First(&sess).Error; err == nil {
			if sess.Status == "completed" || sess.Status == "in_progress" {
				return errors.New("cannot self-refund an in-progress or completed session; please open a dispute")
			}
		}
	}

	// Attempt real Stripe refund if PaymentIntentID is present
	if strings.HasPrefix(p.PaymentIntentID, "pi_") && !strings.Contains(p.PaymentIntentID, "mock") {
		if err := stripe.IssueRefund(ctx, p.PaymentIntentID, p.AmountCents); err != nil {
			logger.Log.Warn("Stripe IssueRefund call error", zap.String("pi", p.PaymentIntentID), zap.Error(err))
		}
	}

	return u.repo.UpdatePaymentStatus(ctx, p.ID, "refunded")
}

func (u *paymentUsecase) GetMentorEarnings(ctx context.Context, mentorID string) (*domain.MentorEarningsSummary, error) {
	return u.repo.GetMentorEarnings(ctx, mentorID)
}

func (u *paymentUsecase) GetMenteeExpenditure(ctx context.Context, menteeID string) (*domain.MenteeExpenditureSummary, error) {
	return u.repo.GetMenteeExpenditure(ctx, menteeID)
}

func (u *paymentUsecase) GetMentorAnalytics(ctx context.Context, mentorID string) (*domain.MentorRevenueAnalytics, error) {
	return u.repo.GetMentorAnalytics(ctx, mentorID)
}

func (u *paymentUsecase) GetInvoiceDetails(ctx context.Context, paymentID string) (*domain.InvoiceDetails, error) {
	p, err := u.repo.GetPaymentByID(ctx, paymentID)
	if err != nil {
		return nil, err
	}
	invNum := p.ID
	if len(invNum) > 8 {
		invNum = invNum[:8]
	}
	return &domain.InvoiceDetails{
		InvoiceNumber: fmt.Sprintf("INV-%s", invNum),
		PaymentID:     p.ID,
		Date:          p.CreatedAt,
		MenteeID:      p.MenteeID,
		MentorID:      p.MentorID,
		SubtotalCents: p.AmountCents - p.TaxCents + p.DiscountCents,
		DiscountCents: p.DiscountCents,
		TaxCents:      p.TaxCents,
		TotalCents:    p.AmountCents,
		Currency:      p.Currency,
		Status:        p.Status,
	}, nil
}

func (u *paymentUsecase) RequestPayout(ctx context.Context, mentorID string, req *domain.RequestPayoutRequest) (*domain.Payout, error) {
	if req.AmountCents < 1000 {
		return nil, errors.New("minimum payout amount is $10.00 (1000 cents)")
	}

	dest := req.PayoutDestination
	profile, _ := u.repo.GetProfileByUserID(ctx, mentorID)
	if dest == "" && profile != nil && profile.StripeConnectAccountID != "" {
		dest = profile.StripeConnectAccountID
	}

	payout := &domain.Payout{
		MentorID:          mentorID,
		AmountCents:       req.AmountCents,
		Currency:          "USD",
		Status:            "pending",
		PayoutMethod:      req.PayoutMethod,
		PayoutDestination: dest,
	}

	// Atomically verify available balance under advisory lock and insert pending payout
	if err := u.repo.CreatePayoutAtomic(ctx, payout); err != nil {
		return nil, err
	}

	// If payout method is Stripe Connect and destination account ID provided, initiate Stripe Transfer
	if (req.PayoutMethod == "stripe_connect" || strings.HasPrefix(dest, "acct_")) && dest != "" {
		tID, err := stripe.CreateTransfer(ctx, req.AmountCents, "usd", dest, map[string]string{
			"mentor_id": mentorID,
			"payout_id": payout.ID,
		})
		if err != nil {
			logger.Log.Warn("Stripe CreateTransfer error", zap.Error(err))
			_ = u.repo.UpdatePayoutStatus(ctx, payout.ID, "failed")
			return nil, err
		}
		payout.StripeTransferID = tID
		payout.Status = "processing"
		_ = u.repo.UpdatePayoutStatusWithTransfer(ctx, payout.ID, "processing", tID)
	}

	return payout, nil
}

func (u *paymentUsecase) GetPayouts(ctx context.Context, mentorID string) ([]domain.Payout, error) {
	return u.repo.GetPayoutsByMentor(ctx, mentorID)
}

func (u *paymentUsecase) Subscribe(ctx context.Context, userID string, req *domain.SubscribeRequest) (*domain.Subscription, error) {
	var duration time.Duration
	var priceID string

	if req.Tier == "free" {
		duration = 365 * 24 * time.Hour
	} else if plan, err := u.repo.GetSubscriptionPlanBySlug(ctx, req.Tier); err == nil && plan != nil {
		if plan.AmountCents > 0 && plan.StripePriceID == "" {
			return nil, errors.New("subscription plan is not synced with Stripe")
		}
		priceID = plan.StripePriceID
		req.Tier = plan.Slug
		intervalCount := plan.IntervalCount
		if intervalCount <= 0 {
			intervalCount = 1
		}
		if strings.ToLower(plan.Interval) == "year" {
			duration = time.Duration(intervalCount) * 365 * 24 * time.Hour
		} else {
			duration = time.Duration(intervalCount) * 30 * 24 * time.Hour
		}
	} else {
		return nil, errors.New("no active subscription plan found for the selected tier")
	}

	var stripeSubID string
	var stripeCustID string
	var subStatus = "active"
	var periodEnd time.Time = time.Now().UTC().Add(duration)

	if priceID != "" {
		profile, pErr := u.repo.GetProfileByUserID(ctx, userID)
		if pErr == nil && profile != nil && profile.StripeCustomerID != "" {
			stripeCustID = profile.StripeCustomerID
		} else {
			email, err := u.repo.GetUserEmail(ctx, userID)
			if err != nil || email == "" {
				return nil, fmt.Errorf("failed to resolve user email for Stripe customer: %w", err)
			}
			customerName := userID
			if profile != nil {
				if fullName := strings.TrimSpace(profile.FirstName + " " + profile.LastName); fullName != "" {
					customerName = fullName
				}
			}
			custID, err := stripe.CreateCustomer(ctx, email, customerName, map[string]string{"user_id": userID})
			if err != nil {
				return nil, fmt.Errorf("failed to create Stripe customer: %w", err)
			}
			stripeCustID = custID
			if profile != nil {
				_ = u.repo.UpdateProfileStripeInfo(ctx, userID, stripeCustID, profile.StripeConnectAccountID, profile.StripeConnectChargesEnabled, profile.StripeConnectPayoutsEnabled, profile.StripeConnectOnboarded)
			}
		}

		pmID := ""
		if strings.HasPrefix(req.PaymentIntentID, "pm_") {
			pmID = req.PaymentIntentID
		} else if methods, mErr := stripe.ListCustomerPaymentMethods(ctx, stripeCustID); mErr == nil && len(methods) > 0 {
			pmID = methods[0].ID
		}
		if pmID == "" {
			return nil, errors.New("please add a payment method in Billing before subscribing to a paid plan")
		}

		subRes, err := stripe.CreateSubscription(ctx, stripeCustID, priceID, pmID)
		if err != nil {
			return nil, fmt.Errorf("failed to create Stripe subscription: %w", err)
		}
		if subRes != nil {
			stripeSubID = subRes.ID
			if subRes.Status != "" {
				subStatus = subRes.Status
			}
			if subRes.CurrentPeriodEnd > 0 {
				periodEnd = time.Unix(subRes.CurrentPeriodEnd, 0).UTC()
			}
		}
	}

	sub := &domain.Subscription{
		UserID:               userID,
		Tier:                 req.Tier,
		Status:               subStatus,
		StripeCustomerID:     stripeCustID,
		StripeSubscriptionID: stripeSubID,
		CurrentPeriodEnd:     periodEnd,
	}

	if err := u.repo.SaveSubscription(ctx, sub); err != nil {
		return nil, err
	}
	return sub, nil
}

func (u *paymentUsecase) GetSubscription(ctx context.Context, userID string) (*domain.Subscription, error) {
	return u.repo.GetSubscription(ctx, userID)
}

func (u *paymentUsecase) CancelSubscription(ctx context.Context, userID string) error {
	sub, err := u.repo.GetSubscription(ctx, userID)
	if err != nil {
		return err
	}
	if sub.StripeSubscriptionID != "" {
		_ = stripe.CancelSubscription(ctx, sub.StripeSubscriptionID)
	}
	return u.repo.CancelSubscription(ctx, userID)
}

func (u *paymentUsecase) SubscribeNewsletter(ctx context.Context, email, source string) error {
	if email == "" {
		return errors.New("email is required")
	}
	return u.repo.SaveNewsletterSubscriber(ctx, email, source)
}

func (u *paymentUsecase) CreateCoupon(ctx context.Context, req *domain.CreateCouponRequest) (*domain.Coupon, error) {
	if req.Code == "" || req.DiscountValue <= 0 {
		return nil, errors.New("code and discount_value are required")
	}
	coupon := &domain.Coupon{
		Code:          strings.ToUpper(req.Code),
		DiscountType:  req.DiscountType,
		DiscountValue: req.DiscountValue,
		MaxUses:       req.MaxUses,
		IsActive:      true,
	}
	if err := u.repo.CreateCoupon(ctx, coupon); err != nil {
		return nil, err
	}
	return coupon, nil
}

func (u *paymentUsecase) ValidateCoupon(ctx context.Context, code string, amountCents int64) (int64, *domain.Coupon, error) {
	coupon, err := u.repo.GetCouponByCode(ctx, strings.ToUpper(code))
	if err != nil {
		return 0, nil, err
	}
	var discount int64
	if coupon.DiscountType == "percentage" {
		discount = amountCents * coupon.DiscountValue / 100
	} else {
		discount = coupon.DiscountValue
	}
	if discount > amountCents {
		discount = amountCents
	}
	return discount, coupon, nil
}

func (u *paymentUsecase) GiftSession(ctx context.Context, payerID string, req *domain.GiftSessionRequest) (*domain.SessionGift, error) {
	if req.RecipientEmail == "" || req.AmountCents <= 0 {
		return nil, errors.New("recipient_email and valid amount_cents are required")
	}

	payReq := &domain.CreatePaymentRequest{
		MentorID:           req.MentorID,
		AmountCents:        req.AmountCents,
		Currency:           req.Currency,
		IsGift:             true,
		GiftRecipientEmail: req.RecipientEmail,
	}
	payment, err := u.ProcessPayment(ctx, payerID, payReq)
	if err != nil {
		return nil, err
	}

	return u.repo.GetGiftByToken(ctx, payment.GiftToken)
}

func (u *paymentUsecase) RedeemGift(ctx context.Context, userID string, req *domain.RedeemGiftRequest) (*domain.SessionGift, error) {
	if req.RedemptionToken == "" {
		return nil, errors.New("redemption_token is required")
	}
	if err := u.repo.RedeemGift(ctx, req.RedemptionToken, userID); err != nil {
		return nil, err
	}
	return u.repo.GetGiftByToken(ctx, req.RedemptionToken)
}

func (u *paymentUsecase) GetReferralInfo(ctx context.Context, userID string) (*domain.ReferralInfo, error) {
	return u.repo.GetOrCreateReferralCode(ctx, userID)
}

func (u *paymentUsecase) ProcessReferralSignup(ctx context.Context, code, newUserID string) error {
	return u.repo.ApplyReferral(ctx, code, newUserID)
}

func (u *paymentUsecase) ConvertCurrency(ctx context.Context, amountCents int64, fromCurrency, toCurrency string) (int64, float64, error) {
	if fromCurrency == "" {
		fromCurrency = "USD"
	}
	if toCurrency == "" {
		toCurrency = "USD"
	}
	if fromCurrency == toCurrency {
		return amountCents, 1.0, nil
	}

	fromRate, err := u.repo.GetExchangeRate(ctx, fromCurrency)
	if err != nil || fromRate <= 0 {
		fromRate = 1.0
	}
	toRate, err := u.repo.GetExchangeRate(ctx, toCurrency)
	if err != nil || toRate <= 0 {
		toRate = 1.0
	}

	effectiveRate := toRate / fromRate
	convertedCents := int64(float64(amountCents) * effectiveRate)
	return convertedCents, effectiveRate, nil
}

// ── Creator Membership Clubs & Surge Pricing ──────────────────────────────────

func (u *paymentUsecase) CreateMembershipTier(ctx context.Context, mentorID string, req *domain.CreateMembershipTierRequest) (*domain.MembershipTierDTO, error) {
	if req.Name == "" || req.PriceCents <= 0 {
		return nil, errors.New("tier name and valid price are required")
	}
	interval := req.Interval
	if interval == "" {
		interval = "monthly"
	}
	tier := &models.MentorMembershipTier{
		MentorID:   mentorID,
		Name:       req.Name,
		PriceCents: req.PriceCents,
		Interval:   interval,
		Perks:      req.Perks,
	}
	if err := u.repo.CreateMembershipTier(ctx, tier); err != nil {
		return nil, err
	}
	return &domain.MembershipTierDTO{
		ID:         tier.ID,
		MentorID:   tier.MentorID,
		Name:       tier.Name,
		PriceCents: tier.PriceCents,
		Interval:   tier.Interval,
		Perks:      tier.Perks,
		IsActive:   tier.IsActive,
	}, nil
}

func (u *paymentUsecase) GetMembershipTiers(ctx context.Context, mentorID string) ([]domain.MembershipTierDTO, error) {
	tiers, err := u.repo.GetMembershipTiers(ctx, mentorID)
	if err != nil {
		return nil, err
	}
	res := make([]domain.MembershipTierDTO, len(tiers))
	for i, t := range tiers {
		res[i] = domain.MembershipTierDTO{
			ID:         t.ID,
			MentorID:   t.MentorID,
			Name:       t.Name,
			PriceCents: t.PriceCents,
			Interval:   t.Interval,
			Perks:      t.Perks,
			IsActive:   t.IsActive,
		}
	}
	return res, nil
}

func (u *paymentUsecase) DeactivateMembershipTier(ctx context.Context, tierID, mentorID string) error {
	return u.repo.DeactivateMembershipTier(ctx, tierID, mentorID)
}

func (u *paymentUsecase) SubscribeToTier(ctx context.Context, menteeID, tierID string) (*domain.TierSubscriptionDTO, error) {
	tier, err := u.repo.GetMembershipTierByID(ctx, tierID)
	if err != nil || !tier.IsActive {
		return nil, errors.New("membership tier not found or inactive")
	}
	if menteeID == tier.MentorID {
		return nil, errors.New("cannot subscribe to your own membership tier")
	}
	duration := 30 * 24 * time.Hour
	switch tier.Interval {
	case "quarterly":
		duration = 90 * 24 * time.Hour
	case "yearly":
		duration = 365 * 24 * time.Hour
	}
	status := "active"
	if tier.PriceCents > 0 {
		// Paid tiers remain pending until payment/checkout completes.
		status = "pending_payment"
	}
	sub := &models.TierSubscription{
		TierID:       tier.ID,
		MentorID:     tier.MentorID,
		SubscriberID: menteeID,
		Status:       status,
		CurrentEnd:   time.Now().UTC().Add(duration),
	}
	if err := u.repo.SaveTierSubscription(ctx, sub); err != nil {
		return nil, err
	}
	return &domain.TierSubscriptionDTO{
		ID:           sub.ID,
		TierID:       sub.TierID,
		MentorID:     sub.MentorID,
		SubscriberID: sub.SubscriberID,
		Status:       sub.Status,
		CurrentEnd:   sub.CurrentEnd,
	}, nil
}

func (u *paymentUsecase) GetTierSubscriptions(ctx context.Context, userID, role string) ([]domain.TierSubscriptionDTO, error) {
	list, err := u.repo.GetTierSubscriptions(ctx, userID, role)
	if err != nil {
		return nil, err
	}
	res := make([]domain.TierSubscriptionDTO, len(list))
	for i, s := range list {
		res[i] = domain.TierSubscriptionDTO{
			ID:           s.ID,
			TierID:       s.TierID,
			MentorID:     s.MentorID,
			SubscriberID: s.SubscriberID,
			Status:       s.Status,
			CurrentEnd:   s.CurrentEnd,
		}
	}
	return res, nil
}

func (u *paymentUsecase) SaveSurgeRule(ctx context.Context, mentorID string, req *domain.SaveSurgeRuleRequest) (*domain.SurgeRuleDTO, error) {
	mult := req.MultiplierPercent
	if mult <= 0 {
		mult = 125
	}
	rule := &models.SurgePricingRule{
		MentorID:          mentorID,
		DayOfWeek:         req.DayOfWeek,
		StartHour:         req.StartHour,
		EndHour:           req.EndHour,
		MultiplierPercent: mult,
	}
	if err := u.repo.SaveSurgeRule(ctx, rule); err != nil {
		return nil, err
	}
	return &domain.SurgeRuleDTO{
		ID:                rule.ID,
		MentorID:          rule.MentorID,
		DayOfWeek:         rule.DayOfWeek,
		StartHour:         rule.StartHour,
		EndHour:           rule.EndHour,
		MultiplierPercent: rule.MultiplierPercent,
		IsActive:          rule.IsActive,
	}, nil
}

func (u *paymentUsecase) GetSurgeRules(ctx context.Context, mentorID string) ([]domain.SurgeRuleDTO, error) {
	rules, err := u.repo.GetSurgeRules(ctx, mentorID)
	if err != nil {
		return nil, err
	}
	res := make([]domain.SurgeRuleDTO, len(rules))
	for i, r := range rules {
		res[i] = domain.SurgeRuleDTO{
			ID:                r.ID,
			MentorID:          r.MentorID,
			DayOfWeek:         r.DayOfWeek,
			StartHour:         r.StartHour,
			EndHour:           r.EndHour,
			MultiplierPercent: r.MultiplierPercent,
			IsActive:          r.IsActive,
		}
	}
	return res, nil
}

// ── Milestone Escrow Contracts ───────────────────────────────────────────────

func (u *paymentUsecase) CreateContract(ctx context.Context, mentorID string, req *domain.CreateMilestoneContractRequest) (*domain.MilestoneContractDTO, error) {
	if req.TotalAmountCents <= 0 {
		return nil, errors.New("total contract amount must be greater than 0")
	}
	if len(req.Milestones) == 0 {
		return nil, errors.New("at least one milestone is required")
	}

	curr := req.Currency
	if curr == "" {
		curr = "USD"
	}

	contract := &models.MilestoneContract{
		MentorID:         mentorID,
		MenteeID:         req.MenteeID,
		Title:            req.Title,
		Description:      req.Description,
		TotalAmountCents: req.TotalAmountCents,
		Currency:         curr,
		Status:           "active",
		CreatedAt:        time.Now().UTC(),
		UpdatedAt:        time.Now().UTC(),
	}

	milestones := make([]models.ContractMilestone, len(req.Milestones))
	for i, m := range req.Milestones {
		milestones[i] = models.ContractMilestone{
			Title:       m.Title,
			Description: m.Description,
			AmountCents: m.AmountCents,
			OrderIndex:  m.OrderIndex,
			Status:      "pending",
		}
	}

	if err := u.repo.CreateMilestoneContract(ctx, contract, milestones); err != nil {
		return nil, err
	}

	return u.GetContract(ctx, contract.ID)
}

func (u *paymentUsecase) GetContract(ctx context.Context, contractID string) (*domain.MilestoneContractDTO, error) {
	contract, milestones, err := u.repo.GetMilestoneContract(ctx, contractID)
	if err != nil {
		return nil, err
	}

	msDTOs := make([]domain.ContractMilestoneDTO, len(milestones))
	for i, m := range milestones {
		msDTOs[i] = domain.ContractMilestoneDTO{
			ID:             m.ID,
			ContractID:     m.ContractID,
			Title:          m.Title,
			Description:    m.Description,
			AmountCents:    m.AmountCents,
			OrderIndex:     m.OrderIndex,
			Status:         m.Status,
			ProofOfWorkURL: m.ProofOfWorkURL,
			SubmittedAt:    m.SubmittedAt,
			ApprovedAt:     m.ApprovedAt,
			ReleasedAt:     m.ReleasedAt,
		}
	}

	return &domain.MilestoneContractDTO{
		ID:               contract.ID,
		MentorID:         contract.MentorID,
		MenteeID:         contract.MenteeID,
		Title:            contract.Title,
		Description:      contract.Description,
		TotalAmountCents: contract.TotalAmountCents,
		Currency:         contract.Currency,
		Status:           contract.Status,
		CreatedAt:        contract.CreatedAt,
		Milestones:       msDTOs,
	}, nil
}

func (u *paymentUsecase) ListContracts(ctx context.Context, userID, role string) ([]domain.MilestoneContractDTO, error) {
	contracts, err := u.repo.ListUserContracts(ctx, userID, role)
	if err != nil {
		return nil, err
	}

	result := make([]domain.MilestoneContractDTO, len(contracts))
	for i, c := range contracts {
		msDTOs := make([]domain.ContractMilestoneDTO, len(c.Milestones))
		for j, m := range c.Milestones {
			msDTOs[j] = domain.ContractMilestoneDTO{
				ID:             m.ID,
				ContractID:     m.ContractID,
				Title:          m.Title,
				Description:    m.Description,
				AmountCents:    m.AmountCents,
				OrderIndex:     m.OrderIndex,
				Status:         m.Status,
				ProofOfWorkURL: m.ProofOfWorkURL,
				SubmittedAt:    m.SubmittedAt,
				ApprovedAt:     m.ApprovedAt,
				ReleasedAt:     m.ReleasedAt,
			}
		}
		result[i] = domain.MilestoneContractDTO{
			ID:               c.ID,
			MentorID:         c.MentorID,
			MenteeID:         c.MenteeID,
			Title:            c.Title,
			Description:      c.Description,
			TotalAmountCents: c.TotalAmountCents,
			Currency:         c.Currency,
			Status:           c.Status,
			CreatedAt:        c.CreatedAt,
			Milestones:       msDTOs,
		}
	}
	return result, nil
}

func (u *paymentUsecase) SubmitMilestone(ctx context.Context, milestoneID string, req *domain.SubmitMilestoneProofRequest) error {
	if req.ProofOfWorkURL == "" {
		return errors.New("proof of work URL is required")
	}
	return u.repo.SubmitMilestoneProof(ctx, milestoneID, req.ProofOfWorkURL)
}

func (u *paymentUsecase) ReleaseMilestone(ctx context.Context, menteeID, milestoneID string) error {
	return u.repo.ReleaseMilestonePayment(ctx, milestoneID)
}

// CreateConnectAccount initiates Stripe Express onboarding for mentors.
func (u *paymentUsecase) CreateConnectAccount(ctx context.Context, mentorID, returnURL, refreshURL string) (*domain.ConnectAccountStatus, error) {
	profile, err := u.repo.GetProfileByUserID(ctx, mentorID)
	if err != nil {
		return nil, fmt.Errorf("mentor profile not found: %w", err)
	}

	accountID := profile.StripeConnectAccountID
	if accountID == "" {
		newAcc, err := stripe.CreateConnectAccount(ctx, "", "US", mentorID)
		if err != nil {
			return nil, fmt.Errorf("failed to create Stripe Connect account: %w", err)
		}
		accountID = newAcc.AccountID
		_ = u.repo.UpdateProfileStripeInfo(ctx, mentorID, "", accountID, false, false, false)
	}

	frontendURL := config.Get("FRONTEND_URL", "http://localhost:4200")
	if returnURL == "" {
		returnURL = frontendURL + "/mentor/earnings?connect_success=true"
	}
	if refreshURL == "" {
		refreshURL = frontendURL + "/mentor/earnings?connect_refresh=true"
	}

	linkURL, err := stripe.CreateAccountLink(ctx, accountID, refreshURL, returnURL)
	if err != nil {
		return nil, fmt.Errorf("failed to create account onboarding link: %w", err)
	}

	acc, _ := stripe.GetConnectAccount(ctx, accountID)
	chargesEnabled := false
	payoutsEnabled := false
	detailsSubmitted := false
	if acc != nil {
		chargesEnabled = acc.ChargesEnabled
		payoutsEnabled = acc.PayoutsEnabled
		detailsSubmitted = acc.DetailsSubmitted
		_ = u.repo.UpdateProfileStripeInfo(ctx, mentorID, "", accountID, chargesEnabled, payoutsEnabled, detailsSubmitted)
	}

	return &domain.ConnectAccountStatus{
		Connected:        accountID != "",
		AccountID:        accountID,
		ChargesEnabled:   chargesEnabled,
		PayoutsEnabled:   payoutsEnabled,
		DetailsSubmitted: detailsSubmitted,
		OnboardURL:       linkURL,
	}, nil
}

// GetConnectStatus retrieves the mentor's Stripe Connect status.
func (u *paymentUsecase) GetConnectStatus(ctx context.Context, mentorID string) (*domain.ConnectAccountStatus, error) {
	profile, err := u.repo.GetProfileByUserID(ctx, mentorID)
	if err != nil || profile.StripeConnectAccountID == "" {
		return &domain.ConnectAccountStatus{Connected: false}, nil
	}

	acc, err := stripe.GetConnectAccount(ctx, profile.StripeConnectAccountID)
	if err != nil {
		return &domain.ConnectAccountStatus{
			Connected:        true,
			AccountID:        profile.StripeConnectAccountID,
			ChargesEnabled:   profile.StripeConnectChargesEnabled,
			PayoutsEnabled:   profile.StripeConnectPayoutsEnabled,
			DetailsSubmitted: profile.StripeConnectOnboarded,
		}, nil
	}

	_ = u.repo.UpdateProfileStripeInfo(ctx, mentorID, "", acc.AccountID, acc.ChargesEnabled, acc.PayoutsEnabled, acc.DetailsSubmitted)

	var dashURL string
	if acc.DetailsSubmitted {
		loginURL, err := stripe.CreateLoginLink(ctx, acc.AccountID)
		if err == nil && loginURL != "" {
			dashURL = loginURL
		}
	}

	return &domain.ConnectAccountStatus{
		Connected:        true,
		AccountID:        acc.AccountID,
		ChargesEnabled:   acc.ChargesEnabled,
		PayoutsEnabled:   acc.PayoutsEnabled,
		DetailsSubmitted: acc.DetailsSubmitted,
		DashboardURL:     dashURL,
	}, nil
}

// GetConnectDashboardURL returns the Express Dashboard login link for the connected mentor.
func (u *paymentUsecase) GetConnectDashboardURL(ctx context.Context, mentorID string) (string, error) {
	profile, err := u.repo.GetProfileByUserID(ctx, mentorID)
	if err != nil || profile.StripeConnectAccountID == "" {
		return "", errors.New("no stripe connect account linked")
	}

	loginURL, err := stripe.CreateLoginLink(ctx, profile.StripeConnectAccountID)
	if err != nil {
		return "", fmt.Errorf("failed to generate Stripe login link: %w", err)
	}
	return loginURL, nil
}

// CreateSetupIntent prepares a SetupIntent for zero-card storage.
func (u *paymentUsecase) CreateSetupIntent(ctx context.Context, userID, email, name string) (*domain.SetupIntentResponse, error) {
	profile, _ := u.repo.GetProfileByUserID(ctx, userID)
	var customerID string
	if profile != nil && profile.StripeCustomerID != "" {
		customerID = profile.StripeCustomerID
	}

	if customerID == "" {
		cID, err := stripe.CreateCustomer(ctx, email, name, map[string]string{
			"user_id": userID,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to create Stripe customer: %w", err)
		}
		customerID = cID
		_ = u.repo.UpdateProfileStripeInfo(ctx, userID, customerID, "", false, false, false)
	}

	si, err := stripe.CreateSetupIntent(ctx, customerID)
	if err != nil {
		return nil, fmt.Errorf("failed to create SetupIntent: %w", err)
	}

	return &domain.SetupIntentResponse{
		ClientSecret:   si.ClientSecret,
		PublishableKey: config.Get("STRIPE_PUBLISHABLE_KEY", ""),
	}, nil
}

// ListPaymentMethods retrieves customer card methods securely from Stripe.
func (u *paymentUsecase) ListPaymentMethods(ctx context.Context, userID string) ([]domain.PaymentMethodDTO, error) {
	profile, err := u.repo.GetProfileByUserID(ctx, userID)
	if err != nil || profile.StripeCustomerID == "" {
		return []domain.PaymentMethodDTO{}, nil
	}

	pms, err := stripe.ListCustomerPaymentMethods(ctx, profile.StripeCustomerID)
	if err != nil {
		logger.Log.Warn("Failed to list payment methods from Stripe", zap.Error(err))
		return []domain.PaymentMethodDTO{}, nil
	}

	result := make([]domain.PaymentMethodDTO, 0, len(pms))
	for i, pm := range pms {
		dto := domain.PaymentMethodDTO{
			ID:        pm.ID,
			Brand:     pm.Brand,
			Last4:     pm.Last4,
			ExpMonth:  pm.ExpMonth,
			ExpYear:   pm.ExpYear,
			IsDefault: i == 0,
		}
		result = append(result, dto)
	}
	return result, nil
}

// DeletePaymentMethod detaches a payment method in Stripe after verifying customer ownership.
func (u *paymentUsecase) DeletePaymentMethod(ctx context.Context, userID, pmID string) error {
	profile, err := u.repo.GetProfileByUserID(ctx, userID)
	if err != nil || profile == nil || profile.StripeCustomerID == "" {
		return errors.New("no Stripe customer profile found")
	}
	pms, err := stripe.ListCustomerPaymentMethods(ctx, profile.StripeCustomerID)
	if err != nil {
		return fmt.Errorf("failed to verify payment method ownership: %w", err)
	}
	owned := false
	for _, pm := range pms {
		if pm.ID == pmID {
			owned = true
			break
		}
	}
	if !owned {
		return errors.New("not authorized to remove this payment method")
	}
	return stripe.DetachPaymentMethod(ctx, pmID)
}


