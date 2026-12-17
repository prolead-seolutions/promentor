package repository

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"promentor/internal/payment/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresPaymentRepository struct {
	db *gorm.DB
}

func NewPostgresPaymentRepository(db *gorm.DB) domain.PaymentRepository {
	return &postgresPaymentRepository{db: db}
}

func (r *postgresPaymentRepository) CreatePayment(ctx context.Context, p *domain.Payment) error {
	m := &models.Payment{
		SessionID:          p.SessionID,
		MenteeID:           p.MenteeID,
		MentorID:           p.MentorID,
		AmountCents:        p.AmountCents,
		PlatformFeeCents:   p.PlatformFeeCents,
		MentorPayoutCents:  p.MentorPayoutCents,
		DiscountCents:      p.DiscountCents,
		TaxCents:           p.TaxCents,
		TaxRate:            p.TaxRate,
		CouponID:           p.CouponID,
		IsGift:             p.IsGift,
		GiftRecipientEmail: p.GiftRecipientEmail,
		GiftToken:          p.GiftToken,
		Currency:           p.Currency,
		Status:             p.Status,
		PaymentIntentID:    p.PaymentIntentID,
		StripeCustomerID:   p.StripeCustomerID,
		EscrowUntil:        p.EscrowUntil,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	p.ID = m.ID
	p.CreatedAt = m.CreatedAt
	p.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresPaymentRepository) GetPaymentByID(ctx context.Context, id string) (*domain.Payment, error) {
	var m models.Payment
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, err
	}
	return modelToPayment(&m), nil
}

func (r *postgresPaymentRepository) GetPaymentBySessionID(ctx context.Context, sessionID string) (*domain.Payment, error) {
	var m models.Payment
	err := r.db.WithContext(ctx).Where("session_id = ?", sessionID).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, err
	}
	return modelToPayment(&m), nil
}

func (r *postgresPaymentRepository) GetPaymentByIntentID(ctx context.Context, intentID string) (*domain.Payment, error) {
	var m models.Payment
	err := r.db.WithContext(ctx).Where("payment_intent_id = ?", intentID).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, err
	}
	return modelToPayment(&m), nil
}

func (r *postgresPaymentRepository) GetPaymentsByUser(ctx context.Context, userID, role string) ([]domain.Payment, error) {
	var rows []models.Payment

	roleColumn := map[string]string{
		"mentor": "mentor_id",
		"mentee": "mentee_id",
	}

	q := r.db.WithContext(ctx).Order("created_at DESC")
	if col, ok := roleColumn[role]; ok {
		q = q.Where(col+" = ?", userID)
	} else if role == "admin" {
		// admin sees all payments
	} else {
		q = q.Where("mentee_id = ?", userID)
	}

	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}

	payments := make([]domain.Payment, 0, len(rows))
	for _, m := range rows {
		payments = append(payments, *modelToPayment(&m))
	}
	return payments, nil
}

func (r *postgresPaymentRepository) UpdatePaymentStatus(ctx context.Context, id, status string) error {
	res := r.db.WithContext(ctx).Model(&models.Payment{}).
		Where("id = ?", id).
		Updates(map[string]interface{}{
			"status":     status,
			"updated_at": time.Now().UTC(),
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrPaymentNotFound
	}
	return nil
}

func (r *postgresPaymentRepository) GetMentorEarnings(ctx context.Context, mentorID string) (*domain.MentorEarningsSummary, error) {
	type summaryResult struct {
		TotalEarnings    int64
		HeldInEscrow     int64
		ReleasedEarnings int64
		CompletedCount   int
	}

	var res summaryResult

	err := r.db.WithContext(ctx).Model(&models.Payment{}).
		Select(`
			COALESCE(SUM(mentor_payout_cents), 0) AS total_earnings,
			COALESCE(SUM(CASE WHEN status = 'held_in_escrow' THEN mentor_payout_cents ELSE 0 END), 0) AS held_in_escrow,
			COALESCE(SUM(CASE WHEN status = 'released' THEN mentor_payout_cents ELSE 0 END), 0) AS released_earnings,
			COUNT(CASE WHEN status = 'released' THEN 1 END) AS completed_count
		`).
		Where("mentor_id = ? AND status IN ('held_in_escrow', 'released')", mentorID).
		Scan(&res).Error
	if err != nil {
		return nil, err
	}

	var totalWithdrawn int64
	err = r.db.WithContext(ctx).Model(&models.Payout{}).
		Select("COALESCE(SUM(amount_cents), 0)").
		Where("mentor_id = ? AND status IN ('completed', 'processing', 'pending')", mentorID).
		Scan(&totalWithdrawn).Error
	if err != nil {
		return nil, err
	}

	availablePayout := res.ReleasedEarnings - totalWithdrawn
	if availablePayout < 0 {
		availablePayout = 0
	}

	return &domain.MentorEarningsSummary{
		TotalEarningsCents:    res.TotalEarnings,
		HeldInEscrowCents:     res.HeldInEscrow,
		ReleasedEarningsCents: res.ReleasedEarnings,
		AvailablePayoutCents:  availablePayout,
		CompletedSessions:     res.CompletedCount,
		Currency:              "USD",
	}, nil
}

func (r *postgresPaymentRepository) GetMenteeExpenditure(ctx context.Context, menteeID string) (*domain.MenteeExpenditureSummary, error) {
	type summaryResult struct {
		TotalSpent    int64
		HeldInEscrow  int64
		TotalSessions int
	}

	var res summaryResult

	err := r.db.WithContext(ctx).Model(&models.Payment{}).
		Select(`
			COALESCE(SUM(amount_cents), 0) AS total_spent,
			COALESCE(SUM(CASE WHEN status = 'held_in_escrow' THEN amount_cents ELSE 0 END), 0) AS held_in_escrow,
			COUNT(*) AS total_sessions
		`).
		Where("mentee_id = ? AND status IN ('held_in_escrow', 'released')", menteeID).
		Scan(&res).Error
	if err != nil {
		return nil, err
	}

	return &domain.MenteeExpenditureSummary{
		TotalSpentCents:   res.TotalSpent,
		HeldInEscrowCents: res.HeldInEscrow,
		TotalSessions:     res.TotalSessions,
		Currency:          "USD",
	}, nil
}

func (r *postgresPaymentRepository) GetMentorAnalytics(ctx context.Context, mentorID string) (*domain.MentorRevenueAnalytics, error) {
	now := time.Now().UTC()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)

	var totalRevenue, thisMonthRevenue int64
	_ = r.db.WithContext(ctx).Model(&models.Payment{}).
		Select("COALESCE(SUM(mentor_payout_cents), 0)").
		Where("mentor_id = ? AND status = 'released'", mentorID).
		Scan(&totalRevenue)

	_ = r.db.WithContext(ctx).Model(&models.Payment{}).
		Select("COALESCE(SUM(mentor_payout_cents), 0)").
		Where("mentor_id = ? AND status = 'released' AND created_at >= ?", mentorID, startOfMonth).
		Scan(&thisMonthRevenue)

	type DayRow struct {
		DayStr string
		Sum    int64
		Cnt    int
	}
	var dayRows []DayRow
	fourWeeksAgo := now.AddDate(0, 0, -28)
	_ = r.db.WithContext(ctx).Model(&models.Payment{}).
		Select("TO_CHAR(created_at, 'YYYY-MM-DD') as day_str, COALESCE(SUM(mentor_payout_cents), 0) as sum, COUNT(*) as cnt").
		Where("mentor_id = ? AND status = 'released' AND created_at >= ?", mentorID, fourWeeksAgo).
		Group("TO_CHAR(created_at, 'YYYY-MM-DD')").
		Order("day_str ASC").
		Scan(&dayRows)

	points := make([]domain.RevenueTimeSeriesPoint, len(dayRows))
	for i, d := range dayRows {
		points[i] = domain.RevenueTimeSeriesPoint{
			Date:        d.DayStr,
			AmountCents: d.Sum,
			Count:       d.Cnt,
		}
	}

	return &domain.MentorRevenueAnalytics{
		TotalRevenueCents: totalRevenue,
		ThisMonthCents:    thisMonthRevenue,
		WeeklyTimeSeries:  points,
	}, nil
}

func (r *postgresPaymentRepository) SaveSubscription(ctx context.Context, sub *domain.Subscription) error {
	m := &models.Subscription{
		UserID:               sub.UserID,
		Tier:                 sub.Tier,
		Status:               sub.Status,
		StripeCustomerID:     sub.StripeCustomerID,
		StripeSubscriptionID: sub.StripeSubscriptionID,
		CurrentPeriodEnd:     sub.CurrentPeriodEnd,
	}

	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "user_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"tier", "status", "stripe_customer_id", "stripe_subscription_id", "current_period_end", "updated_at"}),
		}).
		Create(m).Error
	if err != nil {
		return err
	}

	sub.ID = m.ID
	sub.CreatedAt = m.CreatedAt
	sub.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresPaymentRepository) GetSubscription(ctx context.Context, userID string) (*domain.Subscription, error) {
	var m models.Subscription
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrSubscriptionNotFound
		}
		return nil, err
	}
	return &domain.Subscription{
		ID:                   m.ID,
		UserID:               m.UserID,
		Tier:                 m.Tier,
		Status:               m.Status,
		StripeCustomerID:     m.StripeCustomerID,
		StripeSubscriptionID: m.StripeSubscriptionID,
		CurrentPeriodEnd:     m.CurrentPeriodEnd,
		CreatedAt:            m.CreatedAt,
		UpdatedAt:            m.UpdatedAt,
	}, nil
}

func (r *postgresPaymentRepository) CancelSubscription(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Model(&models.Subscription{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"status":     "canceled",
			"tier":       "free",
			"updated_at": time.Now().UTC(),
		}).Error
}

func (r *postgresPaymentRepository) SaveNewsletterSubscriber(ctx context.Context, email, source string) error {
	if source == "" {
		source = "footer"
	}
	sub := &models.NewsletterSubscriber{
		Email:  email,
		Source: source,
		Status: "active",
	}
	return r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "email"}},
			DoUpdates: clause.AssignmentColumns([]string{"status", "updated_at"}),
		}).
		Create(sub).Error
}

func (r *postgresPaymentRepository) CreatePayout(ctx context.Context, p *domain.Payout) error {
	m := &models.Payout{
		MentorID:          p.MentorID,
		AmountCents:       p.AmountCents,
		Currency:          p.Currency,
		Status:            p.Status,
		PayoutMethod:      p.PayoutMethod,
		PayoutDestination: p.PayoutDestination,
		StripeTransferID:  p.StripeTransferID,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	p.ID = m.ID
	p.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresPaymentRepository) CreatePayoutAtomic(ctx context.Context, p *domain.Payout) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if r.db.Dialector != nil && r.db.Dialector.Name() == "postgres" {
			lockKey := fmt.Sprintf("payout:%s", p.MentorID)
			if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", lockKey).Error; err != nil {
				return err
			}
		}

		var releasedEarnings int64
		err := tx.Model(&models.Payment{}).
			Select("COALESCE(SUM(mentor_payout_cents), 0)").
			Where("mentor_id = ? AND status = 'released'", p.MentorID).
			Scan(&releasedEarnings).Error
		if err != nil {
			return err
		}

		var totalWithdrawn int64
		err = tx.Model(&models.Payout{}).
			Select("COALESCE(SUM(amount_cents), 0)").
			Where("mentor_id = ? AND status IN ('completed', 'processing', 'pending')", p.MentorID).
			Scan(&totalWithdrawn).Error
		if err != nil {
			return err
		}

		availablePayout := releasedEarnings - totalWithdrawn
		if p.AmountCents > availablePayout {
			return domain.ErrInsufficientBalance
		}

		m := &models.Payout{
			MentorID:          p.MentorID,
			AmountCents:       p.AmountCents,
			Currency:          p.Currency,
			Status:            p.Status,
			PayoutMethod:      p.PayoutMethod,
			PayoutDestination: p.PayoutDestination,
			StripeTransferID:  p.StripeTransferID,
			CreatedAt:         time.Now().UTC(),
		}
		if err := tx.Create(m).Error; err != nil {
			return err
		}
		p.ID = m.ID
		p.CreatedAt = m.CreatedAt
		return nil
	})
}

func (r *postgresPaymentRepository) UpdatePayoutStatus(ctx context.Context, payoutID, status string) error {
	now := time.Now().UTC()
	updates := map[string]interface{}{"status": status}
	if status == "completed" || status == "processing" {
		updates["processed_at"] = &now
	}
	return r.db.WithContext(ctx).Model(&models.Payout{}).Where("id = ?", payoutID).Updates(updates).Error
}

func (r *postgresPaymentRepository) UpdatePayoutStatusWithTransfer(ctx context.Context, payoutID, status, transferID string) error {
	now := time.Now().UTC()
	updates := map[string]interface{}{
		"status":             status,
		"stripe_transfer_id": transferID,
		"processed_at":       &now,
	}
	return r.db.WithContext(ctx).Model(&models.Payout{}).Where("id = ?", payoutID).Updates(updates).Error
}

func (r *postgresPaymentRepository) GetPayoutsByMentor(ctx context.Context, mentorID string) ([]domain.Payout, error) {
	var rows []models.Payout
	err := r.db.WithContext(ctx).
		Where("mentor_id = ?", mentorID).
		Order("created_at DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	payouts := make([]domain.Payout, 0, len(rows))
	for _, m := range rows {
		payouts = append(payouts, domain.Payout{
			ID:                m.ID,
			MentorID:          m.MentorID,
			AmountCents:       m.AmountCents,
			Currency:          m.Currency,
			Status:            m.Status,
			PayoutMethod:      m.PayoutMethod,
			PayoutDestination: m.PayoutDestination,
			StripeTransferID:  m.StripeTransferID,
			CreatedAt:         m.CreatedAt,
			ProcessedAt:       m.ProcessedAt,
		})
	}
	return payouts, nil
}

// Coupons
func (r *postgresPaymentRepository) CreateCoupon(ctx context.Context, c *domain.Coupon) error {
	m := &models.Coupon{
		Code:          c.Code,
		DiscountType:  c.DiscountType,
		DiscountValue: c.DiscountValue,
		MaxUses:       c.MaxUses,
		IsActive:      true,
		ExpiresAt:     c.ExpiresAt,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	c.ID = m.ID
	return nil
}

func (r *postgresPaymentRepository) GetCouponByCode(ctx context.Context, code string) (*domain.Coupon, error) {
	var m models.Coupon
	if err := r.db.WithContext(ctx).Where("code = ? AND is_active = true", code).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrInvalidCoupon
		}
		return nil, err
	}
	if m.ExpiresAt != nil && m.ExpiresAt.Before(time.Now().UTC()) {
		return nil, domain.ErrInvalidCoupon
	}
	if m.MaxUses > 0 && m.UsesCount >= m.MaxUses {
		return nil, domain.ErrInvalidCoupon
	}
	return &domain.Coupon{
		ID:            m.ID,
		Code:          m.Code,
		DiscountType:  m.DiscountType,
		DiscountValue: m.DiscountValue,
		MaxUses:       m.MaxUses,
		UsesCount:     m.UsesCount,
		ExpiresAt:     m.ExpiresAt,
		IsActive:      m.IsActive,
	}, nil
}

func (r *postgresPaymentRepository) RecordCouponRedemption(ctx context.Context, couponID, userID, paymentID string, discountCents int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Coupon{}).
			Where("id = ? AND is_active = true AND (max_uses = 0 OR uses_count < max_uses)", couponID).
			UpdateColumn("uses_count", gorm.Expr("uses_count + 1"))
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return domain.ErrInvalidCoupon
		}

		cr := &models.CouponRedemption{
			CouponID:      couponID,
			UserID:        userID,
			PaymentID:     paymentID,
			DiscountCents: discountCents,
			CreatedAt:     time.Now().UTC(),
		}
		return tx.Create(cr).Error
	})
}

// Gifting
func (r *postgresPaymentRepository) CreateGift(ctx context.Context, g *domain.SessionGift) error {
	m := &models.SessionGift{
		PayerID:         g.PayerID,
		RecipientEmail:  g.RecipientEmail,
		RedemptionToken: g.RedemptionToken,
		PaymentID:       g.PaymentID,
		Status:          "pending",
		CreatedAt:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	g.ID = m.ID
	g.Status = m.Status
	g.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresPaymentRepository) GetGiftByToken(ctx context.Context, token string) (*domain.SessionGift, error) {
	var m models.SessionGift
	if err := r.db.WithContext(ctx).Where("redemption_token = ?", token).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrGiftNotFound
		}
		return nil, err
	}
	return &domain.SessionGift{
		ID:               m.ID,
		PayerID:          m.PayerID,
		RecipientEmail:   m.RecipientEmail,
		RedemptionToken:  m.RedemptionToken,
		PaymentID:        m.PaymentID,
		Status:           m.Status,
		RedeemedByUserID: m.RedeemedByUserID,
		RedeemedAt:       m.RedeemedAt,
		CreatedAt:        m.CreatedAt,
	}, nil
}

func (r *postgresPaymentRepository) RedeemGift(ctx context.Context, token, userID string) error {
	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&models.SessionGift{}).
		Where("redemption_token = ? AND status = 'pending'", token).
		Updates(map[string]interface{}{
			"status":              "redeemed",
			"redeemed_by_user_id": userID,
			"redeemed_at":         &now,
			"updated_at":          now,
		})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return domain.ErrGiftNotFound
	}
	return nil
}

// Referrals
func (r *postgresPaymentRepository) GetOrCreateReferralCode(ctx context.Context, userID string) (*domain.ReferralInfo, error) {
	var rc models.ReferralCode
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&rc).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			tokenBytes := make([]byte, 4)
			_, _ = rand.Read(tokenBytes)
			prefix := userID
			if len(prefix) > 4 {
				prefix = prefix[:4]
			}
			code := fmt.Sprintf("REF-%s-%s", prefix, hex.EncodeToString(tokenBytes))
			rc = models.ReferralCode{
				UserID:      userID,
				Code:        code,
				CreditCents: 1000,
				CreatedAt:   time.Now().UTC(),
			}
			_ = r.db.WithContext(ctx).Create(&rc)
		} else {
			return nil, err
		}
	}

	var count int64
	_ = r.db.WithContext(ctx).Model(&models.Referral{}).Where("referrer_id = ?", userID).Count(&count)

	return &domain.ReferralInfo{
		Code:             rc.Code,
		TotalReferred:    int(count),
		TotalEarnedCents: count * rc.CreditCents,
	}, nil
}

func (r *postgresPaymentRepository) ApplyReferral(ctx context.Context, referrerCode, newUserID string) error {
	var rc models.ReferralCode
	if err := r.db.WithContext(ctx).Where("code = ?", referrerCode).First(&rc).Error; err != nil {
		return errors.New("invalid referral code")
	}
	if rc.UserID == newUserID {
		return errors.New("cannot apply your own referral code")
	}
	var existing int64
	if err := r.db.WithContext(ctx).Model(&models.Referral{}).Where("referred_user_id = ?", newUserID).Count(&existing).Error; err == nil && existing > 0 {
		return errors.New("referral code has already been applied to this account")
	}
	ref := &models.Referral{
		ReferrerID:     rc.UserID,
		ReferredUserID: newUserID,
		Code:           referrerCode,
		Status:         "rewarded",
		RewardGranted:  true,
		CreatedAt:      time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Create(ref).Error
}

func (r *postgresPaymentRepository) GetExchangeRate(ctx context.Context, currency string) (float64, error) {
	if currency == "USD" || currency == "" {
		return 1.0, nil
	}
	var rate models.ExchangeRate
	err := r.db.WithContext(ctx).Where("currency = ?", currency).First(&rate).Error
	if err != nil {
		// Default fallback rates if table not yet populated
		fallbacks := map[string]float64{
			"EUR": 0.92,
			"GBP": 0.79,
			"CAD": 1.36,
			"AUD": 1.52,
			"JPY": 155.0,
			"NGN": 1500.0,
			"INR": 83.5,
		}
		if f, ok := fallbacks[currency]; ok {
			return f, nil
		}
		return 1.0, nil
	}
	return rate.RateToUSD, nil
}

func (r *postgresPaymentRepository) SetExchangeRate(ctx context.Context, currency string, rate float64) error {
	er := &models.ExchangeRate{
		Currency:    currency,
		RateToUSD:   rate,
		LastUpdated: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Where("currency = ?", currency).
		Assign(models.ExchangeRate{RateToUSD: rate, LastUpdated: time.Now().UTC()}).
		FirstOrCreate(er).Error
}

func (r *postgresPaymentRepository) IsWebhookProcessed(ctx context.Context, eventID string) (bool, error) {
	if eventID == "" {
		return false, nil
	}
	var count int64
	err := r.db.WithContext(ctx).Model(&models.ProcessedWebhookEvent{}).Where("event_id = ?", eventID).Count(&count).Error
	return count > 0, err
}

func (r *postgresPaymentRepository) RecordProcessedWebhook(ctx context.Context, eventID, source string) (bool, error) {
	if eventID == "" {
		return true, nil
	}
	if source == "" {
		source = "stripe"
	}
	item := &models.ProcessedWebhookEvent{
		EventID: eventID,
		Source:  source,
	}
	res := r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(item)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}

func modelToPayment(m *models.Payment) *domain.Payment {
	return &domain.Payment{
		ID:                 m.ID,
		SessionID:          m.SessionID,
		MenteeID:           m.MenteeID,
		MentorID:           m.MentorID,
		AmountCents:        m.AmountCents,
		PlatformFeeCents:   m.PlatformFeeCents,
		MentorPayoutCents:  m.MentorPayoutCents,
		DiscountCents:      m.DiscountCents,
		TaxCents:           m.TaxCents,
		TaxRate:            m.TaxRate,
		CouponID:           m.CouponID,
		IsGift:             m.IsGift,
		GiftRecipientEmail: m.GiftRecipientEmail,
		GiftToken:          m.GiftToken,
		Currency:           m.Currency,
		Status:             m.Status,
		PaymentIntentID:    m.PaymentIntentID,
		StripeCustomerID:   m.StripeCustomerID,
		EscrowUntil:        m.EscrowUntil,
		CreatedAt:          m.CreatedAt,
		UpdatedAt:          m.UpdatedAt,
	}
}

// ── Creator Membership Tiers & Surge Pricing ──────────────────────────────────

func (r *postgresPaymentRepository) CreateMembershipTier(ctx context.Context, tier *models.MentorMembershipTier) error {
	tier.CreatedAt = time.Now().UTC()
	tier.UpdatedAt = time.Now().UTC()
	tier.IsActive = true
	return r.db.WithContext(ctx).Create(tier).Error
}

func (r *postgresPaymentRepository) GetMembershipTiers(ctx context.Context, mentorID string) ([]models.MentorMembershipTier, error) {
	var list []models.MentorMembershipTier
	err := r.db.WithContext(ctx).Where("mentor_id = ? AND is_active = ?", mentorID, true).Find(&list).Error
	return list, err
}

func (r *postgresPaymentRepository) GetMembershipTierByID(ctx context.Context, id string) (*models.MentorMembershipTier, error) {
	var tier models.MentorMembershipTier
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&tier).Error
	if err != nil {
		return nil, err
	}
	return &tier, nil
}

func (r *postgresPaymentRepository) DeactivateMembershipTier(ctx context.Context, tierID, mentorID string) error {
	res := r.db.WithContext(ctx).Model(&models.MentorMembershipTier{}).
		Where("id = ? AND mentor_id = ?", tierID, mentorID).
		Update("is_active", false)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return errors.New("membership tier not found or unauthorized")
	}
	return nil
}

func (r *postgresPaymentRepository) SaveTierSubscription(ctx context.Context, sub *models.TierSubscription) error {
	sub.CreatedAt = time.Now().UTC()
	return r.db.WithContext(ctx).Create(sub).Error
}

func (r *postgresPaymentRepository) GetTierSubscriptions(ctx context.Context, userID, role string) ([]models.TierSubscription, error) {
	var list []models.TierSubscription
	q := r.db.WithContext(ctx)
	if role == "mentor" {
		q = q.Where("mentor_id = ?", userID)
	} else {
		q = q.Where("subscriber_id = ?", userID)
	}
	err := q.Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *postgresPaymentRepository) SaveSurgeRule(ctx context.Context, rule *models.SurgePricingRule) error {
	rule.CreatedAt = time.Now().UTC()
	rule.IsActive = true
	return r.db.WithContext(ctx).Create(rule).Error
}

func (r *postgresPaymentRepository) GetSurgeRules(ctx context.Context, mentorID string) ([]models.SurgePricingRule, error) {
	var list []models.SurgePricingRule
	err := r.db.WithContext(ctx).Where("mentor_id = ? AND is_active = ?", mentorID, true).Find(&list).Error
	return list, err
}

// ── Milestone Escrow Contracts ───────────────────────────────────────────────

func (r *postgresPaymentRepository) CreateMilestoneContract(ctx context.Context, contract *models.MilestoneContract, milestones []models.ContractMilestone) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(contract).Error; err != nil {
			return err
		}
		for i := range milestones {
			milestones[i].ContractID = contract.ID
			milestones[i].CreatedAt = time.Now().UTC()
			if err := tx.Create(&milestones[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresPaymentRepository) GetMilestoneContract(ctx context.Context, contractID string) (*models.MilestoneContract, []models.ContractMilestone, error) {
	var contract models.MilestoneContract
	if err := r.db.WithContext(ctx).Where("id = ?", contractID).First(&contract).Error; err != nil {
		return nil, nil, err
	}
	var milestones []models.ContractMilestone
	if err := r.db.WithContext(ctx).Where("contract_id = ?", contractID).Order("order_index ASC").Find(&milestones).Error; err != nil {
		return nil, nil, err
	}
	return &contract, milestones, nil
}

func (r *postgresPaymentRepository) ListUserContracts(ctx context.Context, userID, role string) ([]models.MilestoneContract, error) {
	var list []models.MilestoneContract
	q := r.db.WithContext(ctx)
	if role == "mentor" {
		q = q.Where("mentor_id = ?", userID)
	} else {
		q = q.Where("mentee_id = ?", userID)
	}
	err := q.Preload("Milestones").Order("created_at DESC").Find(&list).Error
	return list, err
}

func (r *postgresPaymentRepository) SubmitMilestoneProof(ctx context.Context, milestoneID, proofURL string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.ContractMilestone{}).
		Where("id = ?", milestoneID).
		Updates(map[string]interface{}{
			"status":            "submitted",
			"proof_of_work_url": proofURL,
			"submitted_at":      &now,
		}).Error
}

func (r *postgresPaymentRepository) ReleaseMilestonePayment(ctx context.Context, milestoneID string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.ContractMilestone{}).
		Where("id = ?", milestoneID).
		Updates(map[string]interface{}{
			"status":      "released",
			"approved_at": &now,
			"released_at": &now,
		}).Error
}

func (r *postgresPaymentRepository) GetUserEmail(ctx context.Context, userID string) (string, error) {
	var user models.User
	if err := r.db.WithContext(ctx).Select("email").Where("id = ?", userID).First(&user).Error; err != nil {
		return "", err
	}
	return user.Email, nil
}

func (r *postgresPaymentRepository) GetProfileByUserID(ctx context.Context, userID string) (*models.Profile, error) {
	var profile models.Profile
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&profile).Error; err != nil {
		return nil, err
	}
	return &profile, nil
}

func (r *postgresPaymentRepository) UpdateProfileStripeInfo(ctx context.Context, userID, stripeCustomerID, stripeConnectAccountID string, chargesEnabled, payoutsEnabled, onboarded bool) error {
	updates := map[string]interface{}{}
	if stripeCustomerID != "" {
		updates["stripe_customer_id"] = stripeCustomerID
	}
	if stripeConnectAccountID != "" {
		updates["stripe_connect_account_id"] = stripeConnectAccountID
	}
	updates["stripe_connect_charges_enabled"] = chargesEnabled
	updates["stripe_connect_payouts_enabled"] = payoutsEnabled
	updates["stripe_connect_onboarded"] = onboarded

	return r.db.WithContext(ctx).Model(&models.Profile{}).
		Where("user_id = ?", userID).
		Updates(updates).Error
}

func (r *postgresPaymentRepository) GetSubscriptionPlanBySlug(ctx context.Context, slug string) (*models.SubscriptionPlan, error) {
	var plan models.SubscriptionPlan
	if err := r.db.WithContext(ctx).Where("slug = ? AND is_active = true", slug).First(&plan).Error; err != nil {
		return nil, err
	}
	return &plan, nil
}

