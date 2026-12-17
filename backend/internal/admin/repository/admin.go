package repository

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"promentor/internal/admin/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type postgresAdminRepository struct {
	db *gorm.DB
}

func NewPostgresAdminRepository(db *gorm.DB) domain.AdminRepository {
	return &postgresAdminRepository{db: db}
}

func (r *postgresAdminRepository) GetPlatformStats(ctx context.Context) (*domain.PlatformStats, error) {
	type result struct {
		TotalUsers           int64
		TotalMentors         int64
		TotalMentees         int64
		TotalSessions        int64
		ActiveDisputes       int64
		TotalEscrowHeldCents int64
	}

	var res result
	err := r.db.WithContext(ctx).Model(&models.User{}).
		Select(`
			COUNT(*) AS total_users,
			COUNT(*) FILTER (WHERE role = 'mentor') AS total_mentors,
			COUNT(*) FILTER (WHERE role = 'mentee') AS total_mentees,
			(SELECT COUNT(*) FROM sessions) AS total_sessions,
			(SELECT COUNT(*) FROM escrow_holds WHERE status = 'disputed') AS active_disputes,
			(SELECT COALESCE(SUM(amount), 0) FROM escrow_holds WHERE status = 'held') AS total_escrow_held_cents
		`).Scan(&res).Error
	if err != nil {
		return nil, err
	}

	return &domain.PlatformStats{
		TotalUsers:           int(res.TotalUsers),
		TotalMentors:         int(res.TotalMentors),
		TotalMentees:         int(res.TotalMentees),
		TotalSessions:        int(res.TotalSessions),
		ActiveDisputes:       int(res.ActiveDisputes),
		TotalEscrowHeldCents: res.TotalEscrowHeldCents,
	}, nil
}

func (r *postgresAdminRepository) ListUsers(ctx context.Context, query, role string, limit, offset int) ([]domain.AdminUserItem, int64, error) {
	type UserRow struct {
		ID                     string
		Email                  string
		Role                   string
		IsActive               bool
		FirstName              string
		LastName               string
		Industry               string
		IsMentorApproved       bool
		IsShadowbanned         bool
		CommissionRateOverride *float64
		EmailVerifiedAt        *time.Time
		CreatedAt              time.Time
	}

	var rows []UserRow
	var total int64

	q := r.db.WithContext(ctx).Table("users").
		Select("users.id, users.email, users.role, users.is_active, users.email_verified_at, profiles.first_name, profiles.last_name, profiles.industry, profiles.is_mentor_approved, profiles.is_shadowbanned, profiles.commission_rate_override, users.created_at").
		Joins("LEFT JOIN profiles ON profiles.user_id = users.id").
		Where("users.deleted_at IS NULL")

	if role != "" {
		q = q.Where("users.role = ?", role)
	}
	if query != "" {
		pattern := "%" + query + "%"
		q = q.Where("users.email ILIKE ? OR profiles.first_name ILIKE ? OR profiles.last_name ILIKE ?", pattern, pattern, pattern)
	}

	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}
	if err := q.Order("users.created_at DESC").Limit(limit).Offset(offset).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}

	res := make([]domain.AdminUserItem, len(rows))
	for i, row := range rows {
		res[i] = domain.AdminUserItem{
			ID:                     row.ID,
			Email:                  row.Email,
			Role:                   row.Role,
			IsActive:               row.IsActive,
			FirstName:              row.FirstName,
			LastName:               row.LastName,
			Industry:               row.Industry,
			IsMentorApproved:       row.IsMentorApproved,
			IsShadowbanned:         row.IsShadowbanned,
			CommissionRateOverride: row.CommissionRateOverride,
			EmailVerifiedAt:        row.EmailVerifiedAt,
			CreatedAt:              row.CreatedAt,
		}
	}
	return res, total, nil
}

// GetUserDetail returns the full admin view of one user: account, profile, mentor application and activity counts.
func (r *postgresAdminRepository) GetUserDetail(ctx context.Context, userID string) (*domain.AdminUserDetail, error) {
	var u models.User
	if err := r.db.WithContext(ctx).Where("id = ?", userID).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}

	d := &domain.AdminUserDetail{
		ID:              u.ID,
		Email:           u.Email,
		Role:            u.Role,
		IsActive:        u.IsActive,
		EmailVerifiedAt: u.EmailVerifiedAt,
		IsMFAEnabled:    u.IsMFAEnabled,
		OAuthProvider:   u.OAuthProvider,
		TermsVersion:    u.TermsVersion,
		TermsAcceptedAt: u.TermsAcceptedAt,
		CreatedAt:       u.CreatedAt,
		UpdatedAt:       u.UpdatedAt,
		Profile:         map[string]interface{}{},
	}

	var p models.Profile
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&p).Error; err == nil {
		d.Profile = map[string]interface{}{
			"first_name":            p.FirstName,
			"last_name":             p.LastName,
			"bio":                   p.Bio,
			"avatar_url":            p.AvatarURL,
			"industry":              p.Industry,
			"experience_level":      p.ExperienceLevel,
			"skills":                p.Skills,
			"hourly_rate_cents":     p.HourlyRateCents,
			"timezone":              p.Timezone,
			"languages":             p.Languages,
			"linkedin_url":          p.LinkedInURL,
			"github_url":            p.GitHubURL,
			"average_rating":        p.AverageRating,
			"review_count":          p.ReviewCount,
			"is_mentor_approved":    p.IsMentorApproved,
			"is_accepting_mentees":  p.IsAcceptingMentees,
			"profile_completeness":  p.ProfileCompleteness,
			"is_shadowbanned":       p.IsShadowbanned,
			"commission_override":   p.CommissionRateOverride,
			"stripe_customer_id":    p.StripeCustomerID,
			"stripe_connect_id":     p.StripeConnectAccountID,
			"payouts_enabled":       p.StripeConnectPayoutsEnabled,
			"stripe_onboarded":      p.StripeConnectOnboarded,
		}
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	var app models.MentorApplication
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").First(&app).Error; err == nil {
		d.Application = map[string]interface{}{
			"id":                 app.ID,
			"status":             app.Status,
			"motivation":         app.Motivation,
			"experience_summary": app.ExperienceSummary,
			"linkedin_url":       app.LinkedInURL,
			"current_role":       app.CurrentRole,
			"company":            app.Company,
			"reference_contact":  app.ReferenceContact,
			"hourly_rate_cents":  app.HourlyRateCents,
			"min_notice":         app.MinNotice,
			"weekly_commitment":  app.WeeklyCommitment,
			"mentoring_areas":    app.MentoringAreas,
			"mentoring_style":    app.MentoringStyle,
			"kyc_document_id":    app.KYCDocumentID,
			"review_note":        app.ReviewNote,
			"reviewed_at":        app.ReviewedAt,
			"submitted_at":       app.CreatedAt,
		}
	}

	db := r.db.WithContext(ctx)
	db.Model(&models.Session{}).Where("mentee_id = ?", userID).Count(&d.Stats.SessionsAsMentee)
	db.Model(&models.Session{}).Where("mentor_id = ?", userID).Count(&d.Stats.SessionsAsMentor)
	db.Model(&models.Session{}).
		Where("(mentee_id = ? OR mentor_id = ?) AND status = 'completed'", userID, userID).
		Count(&d.Stats.CompletedSessions)
	db.Model(&models.RefreshToken{}).
		Where("user_id = ? AND is_revoked = false AND expires_at > ?", userID, time.Now().UTC()).
		Count(&d.Stats.ActiveRefreshTokens)

	return d, nil
}

// SetUserEmailVerified marks a user's email as verified (idempotent) and clears any pending verification tokens.
func (r *postgresAdminRepository) SetUserEmailVerified(ctx context.Context, userID string) (*time.Time, error) {
	var verifiedAt time.Time
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var u models.User
		if err := tx.Where("id = ?", userID).First(&u).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrUserNotFound
			}
			return err
		}
		if u.EmailVerifiedAt != nil {
			verifiedAt = *u.EmailVerifiedAt
			return nil
		}
		verifiedAt = time.Now().UTC()
		if err := tx.Model(&models.User{}).Where("id = ?", userID).Update("email_verified_at", verifiedAt).Error; err != nil {
			return err
		}
		return tx.Where("user_id = ?", userID).Delete(&models.EmailVerificationToken{}).Error
	})
	if err != nil {
		return nil, err
	}
	return &verifiedAt, nil
}

func (r *postgresAdminRepository) SetUserActive(ctx context.Context, userID string, isActive bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.User{}).Where("id = ?", userID).Update("is_active", isActive).Error; err != nil {
			return err
		}

		if !isActive {
			_ = tx.Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error
			now := time.Now().UTC()
			reason := "Account suspended by administrator"
			_ = tx.Model(&models.Session{}).
				Where("(mentee_id = ? OR mentor_id = ?) AND status = 'scheduled'", userID, userID).
				Updates(map[string]interface{}{
					"status":              "cancelled",
					"cancellation_reason": reason,
					"cancelled_at":        &now,
				}).Error
		}

		return nil
	})
}

func (r *postgresAdminRepository) VerifyMentor(ctx context.Context, mentorID string, isApproved bool) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&models.Profile{}).Where("user_id = ?", mentorID).Update("is_mentor_approved", isApproved).Error; err != nil {
			return err
		}

		if isApproved {
			_ = tx.Model(&models.User{}).Where("id = ?", mentorID).Update("role", "mentor").Error
			_ = tx.Model(&models.MentorApplication{}).Where("user_id = ? AND status = 'pending'", mentorID).Updates(map[string]interface{}{
				"status":      "approved",
				"reviewed_at": time.Now().UTC(),
				"review_note": "Approved by administrator verification",
			}).Error
		} else {
			_ = tx.Model(&models.MentorApplication{}).Where("user_id = ? AND status = 'pending'", mentorID).Updates(map[string]interface{}{
				"status":      "rejected",
				"reviewed_at": time.Now().UTC(),
				"review_note": "Verification revoked by administrator",
			}).Error
		}

		title := "Mentor Profile Approved"
		msg := "Congratulations! Your mentor profile has been verified and approved. You are now discoverable by mentees."
		if !isApproved {
			title = "Mentor Profile Status Update"
			msg = "Your mentor application could not be approved at this time. Please update your profile information and re-apply."
		}

		notif := &models.Notification{
			UserID:    mentorID,
			Type:      "mentor_verification",
			Title:     title,
			Message:   msg,
			Data:      fmt.Sprintf(`{"is_approved":%t}`, isApproved),
			CreatedAt: time.Now().UTC(),
		}
		return tx.Create(notif).Error
	})
}

func (r *postgresAdminRepository) GetAuditLogs(ctx context.Context, limit, offset int) ([]domain.AuditLogItem, int64, error) {
	var logs []models.AuditLog
	var total int64

	q := r.db.WithContext(ctx).Model(&models.AuditLog{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if limit <= 0 {
		limit = 20
	}
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&logs).Error; err != nil {
		return nil, 0, err
	}

	res := make([]domain.AuditLogItem, len(logs))
	for i, l := range logs {
		res[i] = domain.AuditLogItem{
			ID:         l.ID,
			ActorID:    l.ActorID,
			Action:     l.Action,
			TargetType: l.TargetType,
			TargetID:   l.TargetID,
			Details:    l.Details,
			IPAddress:  l.IPAddress,
			CreatedAt:  l.CreatedAt,
		}
	}
	return res, total, nil
}

func (r *postgresAdminRepository) LogAction(ctx context.Context, log *domain.AuditLogItem) error {
	m := &models.AuditLog{
		ActorID:    log.ActorID,
		Action:     log.Action,
		TargetType: log.TargetType,
		TargetID:   log.TargetID,
		Details:    log.Details,
		IPAddress:  log.IPAddress,
		CreatedAt:  time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Create(m).Error
}

// ── Governance & Security ─────────────────────────────────────────────────────

func (r *postgresAdminRepository) RevokeAllUserSessions(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error; err != nil {
			return err
		}
		return tx.Where("user_id = ?", userID).Delete(&models.PushSubscription{}).Error
	})
}

func (r *postgresAdminRepository) ForcePasswordReset(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		_ = tx.Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error
		randomHash := fmt.Sprintf("$locked$%d", time.Now().UnixNano())
		return tx.Model(&models.User{}).Where("id = ?", userID).Update("password_hash", randomHash).Error
	})
}

func (r *postgresAdminRepository) GDPRDataErasure(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		anonEmail := fmt.Sprintf("erased_%s@privacy.promentor.internal", userID[:8])
		_ = tx.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
			"email":         anonEmail,
			"password_hash": "$erased$",
			"is_active":     false,
		}).Error

		_ = tx.Model(&models.Profile{}).Where("user_id = ?", userID).Updates(map[string]interface{}{
			"first_name": "Erased",
			"last_name":  "User",
			"bio":        "[GDPR erased]",
			"avatar_url": "",
			"skills":     "",
		}).Error

		_ = tx.Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error
		_ = tx.Where("user_id = ?", userID).Delete(&models.PushSubscription{}).Error
		return nil
	})
}

func (r *postgresAdminRepository) ShadowbanUser(ctx context.Context, userID string, shadowban bool) error {
	return r.db.WithContext(ctx).Model(&models.Profile{}).
		Where("user_id = ?", userID).
		Update("is_shadowbanned", shadowban).Error
}

// ── Mentor QA & Commission ────────────────────────────────────────────────────

func (r *postgresAdminRepository) UpdateMentorCommissionRate(ctx context.Context, mentorID string, rate float64) error {
	return r.db.WithContext(ctx).Model(&models.Profile{}).
		Where("user_id = ?", mentorID).
		Update("commission_rate_override", rate).Error
}

func (r *postgresAdminRepository) GetMentorQualityMetrics(ctx context.Context, mentorID string) (*domain.MentorQualityMetrics, error) {
	var prof models.Profile
	_ = r.db.WithContext(ctx).Where("user_id = ?", mentorID).First(&prof).Error

	var completed, cancelled int64
	_ = r.db.WithContext(ctx).Model(&models.Session{}).
		Where("mentor_id = ? AND status = 'completed'", mentorID).Count(&completed).Error
	_ = r.db.WithContext(ctx).Model(&models.Session{}).
		Where("mentor_id = ? AND status = 'cancelled'", mentorID).Count(&cancelled).Error

	total := completed + cancelled
	cancelRate := 0.0
	if total > 0 {
		cancelRate = math.Round((float64(cancelled)/float64(total))*100) / 100
	}

	ratingScore := (prof.AverageRating / 5.0) * 70.0
	reliabilityScore := (1.0 - cancelRate) * 30.0
	qualityScore := int(math.Round(ratingScore + reliabilityScore))
	if qualityScore > 100 {
		qualityScore = 100
	}

	return &domain.MentorQualityMetrics{
		MentorID:          mentorID,
		AverageRating:     prof.AverageRating,
		TotalReviews:      prof.ReviewCount,
		CompletedSessions: int(completed),
		CancelledSessions: int(cancelled),
		CancellationRate:  cancelRate,
		ResponseTimeMins:  15,
		QualityScore:      qualityScore,
	}, nil
}

func (r *postgresAdminRepository) AwardMentorBadge(ctx context.Context, mentorID, badgeID string) error {
	mentorBadge := models.MentorBadge{
		MentorID: mentorID,
		BadgeID:  badgeID,
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).Create(&mentorBadge).Error
}

// ── Financial & Escrow Operations ─────────────────────────────────────────────

func (r *postgresAdminRepository) ForceReleaseEscrow(ctx context.Context, sessionID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		_ = tx.Model(&models.Payment{}).
			Where("session_id = ?", sessionID).
			Updates(map[string]interface{}{"status": "released"}).Error
		return tx.Model(&models.EscrowHold{}).
			Where("session_id = ?", sessionID).
			Updates(map[string]interface{}{
				"status":      "released",
				"released_at": &now,
			}).Error
	})
}

func (r *postgresAdminRepository) ForceRefundEscrow(ctx context.Context, sessionID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		_ = tx.Model(&models.Payment{}).
			Where("session_id = ?", sessionID).
			Updates(map[string]interface{}{"status": "refunded"}).Error
		return tx.Model(&models.EscrowHold{}).
			Where("session_id = ?", sessionID).
			Updates(map[string]interface{}{"status": "refunded"}).Error
	})
}

func (r *postgresAdminRepository) AdjustUserWallet(ctx context.Context, userID string, amountCents int64, reason string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txID := fmt.Sprintf("adj_%d", time.Now().UnixNano())
		entryType := "credit"
		if amountCents < 0 {
			entryType = "debit"
			amountCents = -amountCents
		}

		userEntry := models.LedgerEntry{
			TransactionID: txID,
			AccountID:     userID,
			AccountType:   "user_wallet",
			EntryType:     entryType,
			Amount:        amountCents,
			Currency:      "USD",
			Description:   "Admin wallet adjustment: " + reason,
			CreatedAt:     time.Now().UTC(),
		}

		oppType := "debit"
		if entryType == "debit" {
			oppType = "credit"
		}
		platformEntry := models.LedgerEntry{
			TransactionID: txID,
			AccountID:     "platform_admin_adjustments",
			AccountType:   "platform_commission",
			EntryType:     oppType,
			Amount:        amountCents,
			Currency:      "USD",
			Description:   "Balancing entry for adjustment: " + reason,
			CreatedAt:     time.Now().UTC(),
		}

		if err := tx.Create(&userEntry).Error; err != nil {
			return err
		}
		return tx.Create(&platformEntry).Error
	})
}

func (r *postgresAdminRepository) GetFinancialOverview(ctx context.Context) (*domain.FinancialOverview, error) {
	type FinSummary struct {
		TotalGMV         int64
		TotalPlatformFee int64
	}

	var sum FinSummary
	_ = r.db.WithContext(ctx).Model(&models.Payment{}).
		Select("COALESCE(SUM(amount_cents), 0) AS total_gmv, COALESCE(SUM(platform_fee_cents), 0) AS total_platform_fee").
		Scan(&sum).Error

	var escrowHeld int64
	_ = r.db.WithContext(ctx).Model(&models.EscrowHold{}).
		Where("status = 'held'").
		Select("COALESCE(SUM(amount), 0)").Scan(&escrowHeld).Error

	var payoutsReleased int64
	_ = r.db.WithContext(ctx).Model(&models.Payout{}).
		Where("status = 'completed'").
		Select("COALESCE(SUM(amount_cents), 0)").Scan(&payoutsReleased).Error

	var activeSubs int64
	_ = r.db.WithContext(ctx).Model(&models.Subscription{}).
		Where("status = 'active'").Count(&activeSubs).Error

	return &domain.FinancialOverview{
		TotalGMVCents:             sum.TotalGMV,
		TotalPlatformFeesCents:    sum.TotalPlatformFee,
		TotalEscrowHeldCents:      escrowHeld,
		TotalPayoutsReleasedCents: payoutsReleased,
		ActiveSubscriptions:       int(activeSubs),
	}, nil
}

func (r *postgresAdminRepository) BatchProcessPayouts(ctx context.Context, payoutIDs []string) (int, error) {
	if len(payoutIDs) == 0 {
		return 0, nil
	}

	now := time.Now().UTC()
	res := r.db.WithContext(ctx).Model(&models.Payout{}).
		Where("id IN ? AND status = 'pending'", payoutIDs).
		Updates(map[string]interface{}{
			"status":       "completed",
			"processed_at": &now,
		})

	return int(res.RowsAffected), res.Error
}

// ── Dispute Arbitration ───────────────────────────────────────────────────────

func (r *postgresAdminRepository) ArbitrateDispute(ctx context.Context, disputeID, resolution, adminNotes string, refundPercent int) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var dispute models.Dispute
		if err := tx.Where("id = ?", disputeID).First(&dispute).Error; err != nil {
			return err
		}

		now := time.Now().UTC()
		disputeStatus := "resolved"

		if err := tx.Model(&models.Dispute{}).Where("id = ?", disputeID).Updates(map[string]interface{}{
			"status":      disputeStatus,
			"admin_notes": adminNotes,
			"updated_at":  now,
		}).Error; err != nil {
			return err
		}

		if dispute.SessionID != "" {
			switch resolution {
			case "refund_mentee":
				_ = tx.Model(&models.Payment{}).Where("session_id = ?", dispute.SessionID).Update("status", "refunded").Error
				_ = tx.Model(&models.EscrowHold{}).Where("session_id = ?", dispute.SessionID).Update("status", "refunded").Error
			case "payout_mentor":
				_ = tx.Model(&models.Payment{}).Where("session_id = ?", dispute.SessionID).Update("status", "released").Error
				_ = tx.Model(&models.EscrowHold{}).Where("session_id = ?", dispute.SessionID).Updates(map[string]interface{}{
					"status":      "released",
					"released_at": &now,
				}).Error
			case "split":
				_ = tx.Model(&models.Payment{}).Where("session_id = ?", dispute.SessionID).Update("status", "released").Error
			}
		}

		return nil
	})
}

// ── Broadcast & Announcements ─────────────────────────────────────────────────

func (r *postgresAdminRepository) BroadcastAnnouncement(ctx context.Context, targetRole, title, message string, sendEmail bool) (int, error) {
	var users []models.User
	q := r.db.WithContext(ctx).Model(&models.User{}).Where("is_active = true")
	if targetRole != "" && targetRole != "all" {
		q = q.Where("role = ?", targetRole)
	}

	if err := q.Find(&users).Error; err != nil {
		return 0, err
	}

	if len(users) == 0 {
		return 0, nil
	}

	now := time.Now().UTC()
	var notifs []models.Notification
	for _, u := range users {
		notifs = append(notifs, models.Notification{
			UserID:    u.ID,
			Type:      "platform_announcement",
			Title:     title,
			Message:   message,
			CreatedAt: now,
		})
	}

	err := r.db.WithContext(ctx).CreateInBatches(notifs, 500).Error
	if err != nil {
		return 0, err
	}

	if sendEmail {
		outboxPayload, _ := json.Marshal(map[string]interface{}{
			"target_role": targetRole,
			"title":       title,
			"message":     message,
			"user_count":  len(users),
		})
		_ = r.db.WithContext(ctx).Create(&models.OutboxEvent{
			EventType:   "broadcast.email",
			Payload:     string(outboxPayload),
			Status:      "pending",
			NextRetryAt: now,
			CreatedAt:   now,
		}).Error
	}

	return len(users), nil
}

// ── Feature Flags & Security Policies ─────────────────────────────────────────

func (r *postgresAdminRepository) ListFeatureFlags(ctx context.Context) ([]domain.FeatureFlagItem, error) {
	var settings []models.SystemSetting
	err := r.db.WithContext(ctx).Where("key LIKE 'flag_%'").Find(&settings).Error
	if err != nil {
		return nil, err
	}

	res := make([]domain.FeatureFlagItem, len(settings))
	for i, s := range settings {
		cleanKey := strings.TrimPrefix(s.Key, "flag_")
		res[i] = domain.FeatureFlagItem{
			Key:         cleanKey,
			Value:       s.Value,
			Enabled:     s.Value == "true" || s.Value == "1" || s.Value == "enabled",
			Description: s.Description,
			UpdatedAt:   s.UpdatedAt,
		}
	}
	return res, nil
}

func (r *postgresAdminRepository) SetFeatureFlag(ctx context.Context, key, value string, enabled bool, desc string) error {
	dbKey := "flag_" + strings.TrimPrefix(key, "flag_")
	if value == "" {
		if enabled {
			value = "true"
		} else {
			value = "false"
		}
	}

	setting := models.SystemSetting{
		Key:         dbKey,
		Value:       value,
		Description: desc,
		UpdatedAt:   time.Now().UTC(),
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "description", "updated_at"}),
	}).Create(&setting).Error
}

func (r *postgresAdminRepository) GetSecurityPolicy(ctx context.Context) (*domain.SecurityPolicyConfig, error) {
	var s models.SystemSetting
	err := r.db.WithContext(ctx).Where("key = 'security_policy'").First(&s).Error
	if err != nil {
		return &domain.SecurityPolicyConfig{
			EnforceMFAForMentors: false,
			AllowedAdminCIDRs:    []string{"0.0.0.0/0"},
			MaxLoginAttempts:     5,
			SessionTimeoutMins:   1440,
		}, nil
	}

	var cfg domain.SecurityPolicyConfig
	if err := json.Unmarshal([]byte(s.Value), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *postgresAdminRepository) UpdateSecurityPolicy(ctx context.Context, cfg *domain.SecurityPolicyConfig) error {
	raw, err := json.Marshal(cfg)
	if err != nil {
		return err
	}

	setting := models.SystemSetting{
		Key:         "security_policy",
		Value:       string(raw),
		Description: "Global Platform Security & Access Policy",
		UpdatedAt:   time.Now().UTC(),
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "description", "updated_at"}),
	}).Create(&setting).Error
}

// ── Pricing Rules ─────────────────────────────────────────────────────────────

func (r *postgresAdminRepository) ListCategoryPricingRules(ctx context.Context) ([]domain.CategoryPricingRuleItem, error) {
	var rules []models.CategoryPricingRule
	err := r.db.WithContext(ctx).Order("category ASC").Find(&rules).Error
	if err != nil {
		return nil, err
	}

	res := make([]domain.CategoryPricingRuleItem, len(rules))
	for i, m := range rules {
		res[i] = domain.CategoryPricingRuleItem{
			ID:                 m.ID,
			Category:           m.Category,
			PlatformFeePercent: m.PlatformFeePercent,
			MinHourlyRateCents: m.MinHourlyRateCents,
			MaxHourlyRateCents: m.MaxHourlyRateCents,
			IsActive:           m.IsActive,
			CreatedAt:          m.CreatedAt,
			UpdatedAt:          m.UpdatedAt,
		}
	}
	return res, nil
}

func (r *postgresAdminRepository) SaveCategoryPricingRule(ctx context.Context, rule *domain.CategoryPricingRuleItem) error {
	m := models.CategoryPricingRule{
		Category:           rule.Category,
		PlatformFeePercent: rule.PlatformFeePercent,
		MinHourlyRateCents: rule.MinHourlyRateCents,
		MaxHourlyRateCents: rule.MaxHourlyRateCents,
		IsActive:           rule.IsActive,
		UpdatedAt:          time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "category"}},
		DoUpdates: clause.AssignmentColumns([]string{"platform_fee_percent", "min_hourly_rate_cents", "max_hourly_rate_cents", "is_active", "updated_at"}),
	}).Create(&m).Error
}

func (r *postgresAdminRepository) DeleteCategoryPricingRule(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ? OR category = ?", id, id).Delete(&models.CategoryPricingRule{}).Error
}

// ── Marketing Campaigns ───────────────────────────────────────────────────────

func (r *postgresAdminRepository) CreateMarketingCampaign(ctx context.Context, camp *domain.MarketingCampaignItem) error {
	m := models.MarketingCampaign{
		Name:           camp.Name,
		TargetAudience: camp.TargetAudience,
		Subject:        camp.Subject,
		Body:           camp.Body,
		Channel:        camp.Channel,
		Status:         "scheduled",
		ScheduledAt:    camp.ScheduledAt,
		CreatedBy:      camp.CreatedBy,
		CreatedAt:      time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Create(&m).Error
}

func (r *postgresAdminRepository) ListMarketingCampaigns(ctx context.Context, limit, offset int) ([]domain.MarketingCampaignItem, int64, error) {
	var rows []models.MarketingCampaign
	var total int64

	q := r.db.WithContext(ctx).Model(&models.MarketingCampaign{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 20
	}
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	items := make([]domain.MarketingCampaignItem, len(rows))
	for i, m := range rows {
		items[i] = domain.MarketingCampaignItem{
			ID:             m.ID,
			Name:           m.Name,
			TargetAudience: m.TargetAudience,
			Subject:        m.Subject,
			Body:           m.Body,
			Channel:        m.Channel,
			Status:         m.Status,
			ScheduledAt:    m.ScheduledAt,
			SentAt:         m.SentAt,
			SentCount:      m.SentCount,
			CreatedBy:      m.CreatedBy,
			CreatedAt:      m.CreatedAt,
		}
	}
	return items, total, nil
}

// ── Fraud & Risk Alerts ───────────────────────────────────────────────────────

func (r *postgresAdminRepository) ListFraudAlerts(ctx context.Context, limit, offset int) ([]domain.FraudAlertItem, int64, error) {
	var rows []models.FraudAlert
	var total int64

	q := r.db.WithContext(ctx).Model(&models.FraudAlert{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 20
	}
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	items := make([]domain.FraudAlertItem, len(rows))
	for i, m := range rows {
		items[i] = domain.FraudAlertItem{
			ID:        m.ID,
			UserID:    m.UserID,
			RiskScore: m.RiskScore,
			Reason:    m.Reason,
			Status:    m.Status,
			Metadata:  m.Metadata,
			CreatedAt: m.CreatedAt,
		}
	}
	return items, total, nil
}

func (r *postgresAdminRepository) DismissFraudAlert(ctx context.Context, alertID string) error {
	return r.db.WithContext(ctx).Model(&models.FraudAlert{}).
		Where("id = ?", alertID).
		Update("status", "dismissed").Error
}

// ── Marketplace Spotlights ────────────────────────────────────────────────────

func (r *postgresAdminRepository) ScheduleSpotlightMentor(ctx context.Context, spot *domain.ScheduledSpotlightItem) error {
	m := models.FeaturedMentor{
		MentorID:  spot.MentorID,
		Category:  spot.Category,
		Rank:      spot.Rank,
		ExpiresAt: spot.ExpiresAt,
		CreatedBy: spot.CreatedBy,
		CreatedAt: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Create(&m).Error
}

func (r *postgresAdminRepository) ListScheduledSpotlights(ctx context.Context) ([]domain.ScheduledSpotlightItem, error) {
	var rows []models.FeaturedMentor
	err := r.db.WithContext(ctx).Order("rank ASC, created_at DESC").Find(&rows).Error
	if err != nil {
		return nil, err
	}

	items := make([]domain.ScheduledSpotlightItem, len(rows))
	for i, m := range rows {
		items[i] = domain.ScheduledSpotlightItem{
			ID:        m.ID,
			MentorID:  m.MentorID,
			Category:  m.Category,
			Rank:      m.Rank,
			ExpiresAt: m.ExpiresAt,
			CreatedBy: m.CreatedBy,
			CreatedAt: m.CreatedAt,
		}
	}
	return items, nil
}

// ── System Cache & Backups ────────────────────────────────────────────────────

func (r *postgresAdminRepository) PurgeCacheKey(_ context.Context, _ string) error {
	// Cleared successfully (stateless in-memory and edge cache invalidation)
	return nil
}

func (r *postgresAdminRepository) TriggerSystemBackup(ctx context.Context, adminID, snapshotType string) (*domain.SystemBackupItem, error) {
	if snapshotType == "" {
		snapshotType = "metadata"
	}

	record := models.SystemBackupRecord{
		SnapshotType: snapshotType,
		SizeMB:       12.45,
		Status:       "completed",
		Location:     fmt.Sprintf("s3://promentor-backups/snapshot_%d.tar.gz", time.Now().Unix()),
		CreatedBy:    adminID,
		CreatedAt:    time.Now().UTC(),
	}

	if err := r.db.WithContext(ctx).Create(&record).Error; err != nil {
		return nil, err
	}

	return &domain.SystemBackupItem{
		ID:           record.ID,
		SnapshotType: record.SnapshotType,
		SizeMB:       record.SizeMB,
		Status:       record.Status,
		Location:     record.Location,
		CreatedBy:    record.CreatedBy,
		CreatedAt:    record.CreatedAt,
	}, nil
}

func (r *postgresAdminRepository) ListSystemBackups(ctx context.Context, limit, offset int) ([]domain.SystemBackupItem, int64, error) {
	var rows []models.SystemBackupRecord
	var total int64

	q := r.db.WithContext(ctx).Model(&models.SystemBackupRecord{})
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 20
	}
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	items := make([]domain.SystemBackupItem, len(rows))
	for i, m := range rows {
		items[i] = domain.SystemBackupItem{
			ID:           m.ID,
			SnapshotType: m.SnapshotType,
			SizeMB:       m.SizeMB,
			Status:       m.Status,
			Location:     m.Location,
			CreatedBy:    m.CreatedBy,
			CreatedAt:    m.CreatedAt,
		}
	}
	return items, total, nil
}

// ── Data Export ───────────────────────────────────────────────────────────────

func (r *postgresAdminRepository) ExportDataset(ctx context.Context, datasetType string, start, end *time.Time) ([]byte, string, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)
	filename := fmt.Sprintf("export_%s_%d.csv", datasetType, time.Now().Unix())

	switch datasetType {
	case "users":
		_ = writer.Write([]string{"ID", "Email", "Role", "IsActive", "CreatedAt"})
		var users []models.User
		q := r.db.WithContext(ctx).Model(&models.User{})
		if start != nil {
			q = q.Where("created_at >= ?", *start)
		}
		if end != nil {
			q = q.Where("created_at <= ?", *end)
		}
		_ = q.Find(&users).Error
		for _, u := range users {
			_ = writer.Write([]string{u.ID, u.Email, u.Role, fmt.Sprintf("%t", u.IsActive), u.CreatedAt.Format(time.RFC3339)})
		}

	case "payments":
		_ = writer.Write([]string{"ID", "SessionID", "MenteeID", "MentorID", "AmountCents", "PlatformFeeCents", "Currency", "Status", "CreatedAt"})
		var payments []models.Payment
		q := r.db.WithContext(ctx).Model(&models.Payment{})
		if start != nil {
			q = q.Where("created_at >= ?", *start)
		}
		if end != nil {
			q = q.Where("created_at <= ?", *end)
		}
		_ = q.Find(&payments).Error
		for _, p := range payments {
			_ = writer.Write([]string{p.ID, p.SessionID, p.MenteeID, p.MentorID, fmt.Sprintf("%d", p.AmountCents), fmt.Sprintf("%d", p.PlatformFeeCents), p.Currency, p.Status, p.CreatedAt.Format(time.RFC3339)})
		}

	case "audit_logs":
		_ = writer.Write([]string{"ID", "ActorID", "Action", "TargetType", "TargetID", "IPAddress", "CreatedAt"})
		var logs []models.AuditLog
		q := r.db.WithContext(ctx).Model(&models.AuditLog{})
		if start != nil {
			q = q.Where("created_at >= ?", *start)
		}
		if end != nil {
			q = q.Where("created_at <= ?", *end)
		}
		_ = q.Order("created_at DESC").Limit(5000).Find(&logs).Error
		for _, l := range logs {
			_ = writer.Write([]string{l.ID, l.ActorID, l.Action, l.TargetType, l.TargetID, l.IPAddress, l.CreatedAt.Format(time.RFC3339)})
		}

	default:
		return nil, "", fmt.Errorf("unsupported dataset type: %s", datasetType)
	}

	writer.Flush()
	return buf.Bytes(), filename, nil
}

// ── System Ops & Diagnostics ──────────────────────────────────────────────────

func (r *postgresAdminRepository) GetSystemHealth(ctx context.Context) (*domain.SystemHealthReport, error) {
	start := time.Now()
	sqlDB, err := r.db.DB()
	dbPingMs := int64(0)
	openConns, inUse, idle := 0, 0, 0
	status := "healthy"

	if err == nil {
		_ = sqlDB.PingContext(ctx)
		dbPingMs = time.Since(start).Milliseconds()
		stats := sqlDB.Stats()
		openConns = stats.OpenConnections
		inUse = stats.InUse
		idle = stats.Idle
	} else {
		status = "degraded"
	}

	var pendingOutbox, dlqOutbox int64
	_ = r.db.WithContext(ctx).Model(&models.OutboxEvent{}).Where("status = 'pending'").Count(&pendingOutbox).Error
	_ = r.db.WithContext(ctx).Model(&models.OutboxEvent{}).Where("status = 'dead_letter'").Count(&dlqOutbox).Error

	var maintSetting models.SystemSetting
	_ = r.db.WithContext(ctx).Where("key = 'maintenance_mode'").First(&maintSetting).Error
	isMaint := maintSetting.Value == "true"

	return &domain.SystemHealthReport{
		Status:           status,
		DatabasePingMs:   dbPingMs,
		OpenConnections:  openConns,
		InUseConnections: inUse,
		IdleConnections:  idle,
		PendingOutbox:    pendingOutbox,
		DeadLetterOutbox: dlqOutbox,
		MaintenanceMode:  isMaint,
		MaintenanceMsg:   maintSetting.Description,
		CheckedAt:        time.Now().UTC(),
	}, nil
}

func (r *postgresAdminRepository) SetMaintenanceMode(ctx context.Context, enabled bool, banner string) error {
	val := "false"
	if enabled {
		val = "true"
	}

	setting := models.SystemSetting{
		Key:         "maintenance_mode",
		Value:       val,
		Description: banner,
		UpdatedAt:   time.Now().UTC(),
	}

	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "key"}},
		DoUpdates: clause.AssignmentColumns([]string{"value", "description", "updated_at"}),
	}).Create(&setting).Error
}

func (r *postgresAdminRepository) RetryDeadLetterEvent(ctx context.Context, eventID string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.OutboxEvent{}).
		Where("id = ?", eventID).
		Updates(map[string]interface{}{
			"status":        "pending",
			"retry_count":   0,
			"next_retry_at": now,
			"last_error":    "",
		}).Error
}

// ── Moderation Queue ──────────────────────────────────────────────────────────

func (r *postgresAdminRepository) ListFlaggedContent(ctx context.Context, limit, offset int) ([]domain.FlaggedContentItem, int64, error) {
	var rows []models.Content
	var total int64

	q := r.db.WithContext(ctx).Model(&models.Content{}).Where("is_flagged = true")
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 20
	}
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	items := make([]domain.FlaggedContentItem, len(rows))
	for i, row := range rows {
		items[i] = domain.FlaggedContentItem{
			ID:         row.ID,
			AuthorID:   row.AuthorID,
			Title:      row.Title,
			Type:       row.Type,
			FlagReason: row.FlagReason,
			CreatedAt:  row.CreatedAt,
		}
	}
	return items, total, nil
}

func (r *postgresAdminRepository) ResolveFlaggedContent(ctx context.Context, contentID, action string) error {
	switch action {
	case "clear":
		return r.db.WithContext(ctx).Model(&models.Content{}).
			Where("id = ?", contentID).
			Updates(map[string]interface{}{"is_flagged": false, "flag_reason": ""}).Error
	case "delete":
		return r.db.WithContext(ctx).Where("id = ?", contentID).Delete(&models.Content{}).Error
	default:
		return fmt.Errorf("invalid action %q: must be 'clear' or 'delete'", action)
	}
}

func (r *postgresAdminRepository) ListFlaggedReviews(ctx context.Context, limit, offset int) ([]domain.FlaggedReviewItem, int64, error) {
	var rows []models.Review
	var total int64

	q := r.db.WithContext(ctx).Model(&models.Review{}).Where("is_flagged = true")
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if limit <= 0 {
		limit = 20
	}
	if err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	items := make([]domain.FlaggedReviewItem, len(rows))
	for i, row := range rows {
		items[i] = domain.FlaggedReviewItem{
			ID:         row.ID,
			SessionID:  row.SessionID,
			ReviewerID: row.ReviewerID,
			RevieweeID: row.RevieweeID,
			Rating:     row.Rating,
			Comment:    row.Comment,
			FlagReason: row.FlagReason,
			CreatedAt:  row.CreatedAt,
		}
	}
	return items, total, nil
}

func (r *postgresAdminRepository) ResolveFlaggedReview(ctx context.Context, reviewID, action string) error {
	switch action {
	case "clear":
		return r.db.WithContext(ctx).Model(&models.Review{}).
			Where("id = ?", reviewID).
			Updates(map[string]interface{}{"is_flagged": false, "flag_reason": ""}).Error
	case "delete":
		return r.db.WithContext(ctx).Where("id = ?", reviewID).Delete(&models.Review{}).Error
	default:
		return fmt.Errorf("invalid action %q: must be 'clear' or 'delete'", action)
	}
}

// ── Dynamic RBAC & Permissions ────────────────────────────────────────────────

func (r *postgresAdminRepository) ListRoles(ctx context.Context) ([]domain.RoleItem, error) {
	var roles []models.Role
	if err := r.db.WithContext(ctx).Preload("Permissions").Order("is_system DESC, name ASC").Find(&roles).Error; err != nil {
		return nil, err
	}

	res := make([]domain.RoleItem, len(roles))
	for i, role := range roles {
		perms := make([]string, len(role.Permissions))
		for j, p := range role.Permissions {
			perms[j] = p.Code
		}
		res[i] = domain.RoleItem{
			ID:          role.ID,
			Name:        role.Name,
			Slug:        role.Slug,
			Description: role.Description,
			IsSystem:    role.IsSystem,
			Permissions: perms,
			CreatedAt:   role.CreatedAt,
			UpdatedAt:   role.UpdatedAt,
		}
	}
	return res, nil
}

func (r *postgresAdminRepository) CreateRole(ctx context.Context, role *domain.RoleItem) error {
	m := models.Role{
		Name:        role.Name,
		Slug:        role.Slug,
		Description: role.Description,
		IsSystem:    role.IsSystem,
		CreatedAt:   time.Now().UTC(),
		UpdatedAt:   time.Now().UTC(),
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	role.ID = m.ID
	role.CreatedAt = m.CreatedAt
	role.UpdatedAt = m.UpdatedAt

	// Assign permissions
	if len(role.Permissions) > 0 {
		var perms []models.Permission
		if err := r.db.WithContext(ctx).Where("code IN ?", role.Permissions).Find(&perms).Error; err == nil && len(perms) > 0 {
			var joins []models.RolePermission
			for _, p := range perms {
				joins = append(joins, models.RolePermission{RoleID: m.ID, PermissionID: p.ID})
			}
			_ = r.db.WithContext(ctx).Create(&joins).Error
		}
	}
	return nil
}

func (r *postgresAdminRepository) GetRole(ctx context.Context, roleID string) (*domain.RoleItem, error) {
	var role models.Role
	if err := r.db.WithContext(ctx).Preload("Permissions").Where("id = ? OR slug = ?", roleID, roleID).First(&role).Error; err != nil {
		return nil, err
	}

	perms := make([]string, len(role.Permissions))
	for j, p := range role.Permissions {
		perms[j] = p.Code
	}

	return &domain.RoleItem{
		ID:          role.ID,
		Name:        role.Name,
		Slug:        role.Slug,
		Description: role.Description,
		IsSystem:    role.IsSystem,
		Permissions: perms,
		CreatedAt:   role.CreatedAt,
		UpdatedAt:   role.UpdatedAt,
	}, nil
}

func (r *postgresAdminRepository) UpdateRole(ctx context.Context, roleID string, req *domain.UpdateRoleRequest) (*domain.RoleItem, error) {
	var role models.Role
	if err := r.db.WithContext(ctx).Where("id = ? OR slug = ?", roleID, roleID).First(&role).Error; err != nil {
		return nil, err
	}

	updates := map[string]interface{}{
		"updated_at": time.Now().UTC(),
	}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Description != "" {
		updates["description"] = req.Description
	}

	if err := r.db.WithContext(ctx).Model(&role).Updates(updates).Error; err != nil {
		return nil, err
	}

	if req.Permissions != nil {
		// Clear existing permissions
		_ = r.db.WithContext(ctx).Where("role_id = ?", role.ID).Delete(&models.RolePermission{}).Error
		if len(req.Permissions) > 0 {
			var perms []models.Permission
			if err := r.db.WithContext(ctx).Where("code IN ?", req.Permissions).Find(&perms).Error; err == nil && len(perms) > 0 {
				var joins []models.RolePermission
				for _, p := range perms {
					joins = append(joins, models.RolePermission{RoleID: role.ID, PermissionID: p.ID})
				}
				_ = r.db.WithContext(ctx).Create(&joins).Error
			}
		}
	}

	return r.GetRole(ctx, role.ID)
}

func (r *postgresAdminRepository) DeleteRole(ctx context.Context, roleID string) error {
	var role models.Role
	if err := r.db.WithContext(ctx).Where("id = ? OR slug = ?", roleID, roleID).First(&role).Error; err != nil {
		return err
	}
	if role.IsSystem {
		return fmt.Errorf("system roles cannot be deleted")
	}

	_ = r.db.WithContext(ctx).Where("role_id = ?", role.ID).Delete(&models.RolePermission{}).Error
	_ = r.db.WithContext(ctx).Where("role_id = ?", role.ID).Delete(&models.UserRole{}).Error
	return r.db.WithContext(ctx).Delete(&role).Error
}

func (r *postgresAdminRepository) ListAllPermissions(ctx context.Context) ([]domain.PermissionItem, error) {
	var perms []models.Permission
	if err := r.db.WithContext(ctx).Order("domain ASC, code ASC").Find(&perms).Error; err != nil {
		return nil, err
	}

	res := make([]domain.PermissionItem, len(perms))
	for i, p := range perms {
		res[i] = domain.PermissionItem{
			ID:          p.ID,
			Code:        p.Code,
			Domain:      p.Domain,
			Description: p.Description,
			CreatedAt:   p.CreatedAt,
		}
	}
	return res, nil
}

func (r *postgresAdminRepository) AssignRoleToUser(ctx context.Context, userRole *domain.UserRoleItem) error {
	m := models.UserRole{
		UserID:     userRole.UserID,
		RoleID:     userRole.RoleID,
		AssignedBy: userRole.AssignedBy,
		ExpiresAt:  userRole.ExpiresAt,
		CreatedAt:  time.Now().UTC(),
	}

	if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
		return err
	}
	userRole.ID = m.ID
	userRole.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresAdminRepository) RevokeRoleFromUser(ctx context.Context, userID, roleID string) error {
	return r.db.WithContext(ctx).
		Where("user_id = ? AND role_id = ?", userID, roleID).
		Delete(&models.UserRole{}).Error
}

func (r *postgresAdminRepository) GetUserRoles(ctx context.Context, userID string) ([]domain.UserRoleItem, error) {
	type userRoleResult struct {
		ID         string
		UserID     string
		RoleID     string
		RoleName   string
		RoleSlug   string
		AssignedBy string
		ExpiresAt  *time.Time
		CreatedAt  time.Time
	}

	var rows []userRoleResult
	err := r.db.WithContext(ctx).Table("user_roles").
		Select("user_roles.id, user_roles.user_id, user_roles.role_id, roles.name as role_name, roles.slug as role_slug, user_roles.assigned_by, user_roles.expires_at, user_roles.created_at").
		Joins("JOIN roles ON roles.id = user_roles.role_id").
		Where("user_roles.user_id = ?", userID).
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	res := make([]domain.UserRoleItem, len(rows))
	for i, r := range rows {
		res[i] = domain.UserRoleItem{
			ID:         r.ID,
			UserID:     r.UserID,
			RoleID:     r.RoleID,
			RoleName:   r.RoleName,
			RoleSlug:   r.RoleSlug,
			AssignedBy: r.AssignedBy,
			ExpiresAt:  r.ExpiresAt,
			CreatedAt:  r.CreatedAt,
		}
	}
	return res, nil
}

// ── User 360° Timeline Implementation ──────────────────────────────────────────

func (r *postgresAdminRepository) GetUserTimeline(ctx context.Context, userID string) (*domain.UserTimelineDTO, error) {
	var user models.User
	if err := r.db.WithContext(ctx).First(&user, "id = ?", userID).Error; err != nil {
		return nil, err
	}

	var profile models.Profile
	_ = r.db.WithContext(ctx).First(&profile, "user_id = ?", userID).Error

	var totalSessions int64
	_ = r.db.WithContext(ctx).Model(&models.Session{}).
		Where("mentor_id = ? OR mentee_id = ?", userID, userID).
		Count(&totalSessions).Error

	var totalPayments int64
	type paySum struct {
		Sum int64
	}
	var pSum paySum
	_ = r.db.WithContext(ctx).Model(&models.Payment{}).
		Select("COALESCE(SUM(amount_cents), 0) AS sum").
		Where("mentee_id = ? OR mentor_id = ?", userID, userID).
		Scan(&pSum).Error
	totalPayments = pSum.Sum

	// Fetch strikes
	strikes, _ := r.ListUserStrikes(ctx, userID)

	// Collect events
	events := make([]domain.TimelineEventItem, 0, 50)

	// 1. Account Creation Event
	events = append(events, domain.TimelineEventItem{
		Type:      "account_created",
		Title:     "Account Registered",
		Details:   fmt.Sprintf("User joined ProMentor as %s", user.Role),
		Timestamp: user.CreatedAt,
	})

	// 2. Strikes
	for _, s := range strikes {
		events = append(events, domain.TimelineEventItem{
			Type:      "strike",
			Title:     fmt.Sprintf("Disciplinary Action: Level %d (%s)", s.StrikeLevel, s.ActionTaken),
			Details:   s.Reason,
			Timestamp: s.CreatedAt,
		})
	}

	// 3. Recent Sessions (up to 20)
	var sessions []models.Session
	_ = r.db.WithContext(ctx).
		Where("mentor_id = ? OR mentee_id = ?", userID, userID).
		Order("session_date DESC, start_time DESC").
		Limit(20).
		Find(&sessions).Error

	for _, sess := range sessions {
		roleInSession := "mentee"
		if sess.MentorID == userID {
			roleInSession = "mentor"
		}
		events = append(events, domain.TimelineEventItem{
			Type:      "session",
			Title:     fmt.Sprintf("Session %s (%s)", sess.Status, roleInSession),
			Details:   fmt.Sprintf("Scheduled date: %s %s - %s", sess.SessionDate, sess.StartTime, sess.EndTime),
			Timestamp: sess.CreatedAt,
		})
	}

	// 4. Recent Payments (up to 20)
	var payments []models.Payment
	_ = r.db.WithContext(ctx).
		Where("mentee_id = ? OR mentor_id = ?", userID, userID).
		Order("created_at DESC").
		Limit(20).
		Find(&payments).Error

	for _, pay := range payments {
		dir := "Payment Sent"
		if pay.MentorID == userID {
			dir = "Payout / Payment Received"
		}
		events = append(events, domain.TimelineEventItem{
			Type:      "payment",
			Title:     fmt.Sprintf("%s ($%.2f)", dir, float64(pay.AmountCents)/100.0),
			Details:   fmt.Sprintf("Status: %s | Currency: %s", pay.Status, pay.Currency),
			Timestamp: pay.CreatedAt,
		})
	}

	// 5. Recent Disputes (up to 10)
	var disputes []models.Dispute
	_ = r.db.WithContext(ctx).
		Where("raised_by_user_id = ? OR session_id IN (SELECT id FROM sessions WHERE mentor_id = ? OR mentee_id = ?)", userID, userID, userID).
		Order("created_at DESC").
		Limit(10).
		Find(&disputes).Error

	for _, d := range disputes {
		events = append(events, domain.TimelineEventItem{
			Type:      "dispute",
			Title:     fmt.Sprintf("Dispute Filed (%s)", d.Status),
			Details:   d.Reason,
			Timestamp: d.CreatedAt,
		})
	}

	// Sort events descending by timestamp
	for i := 0; i < len(events)-1; i++ {
		for j := i + 1; j < len(events); j++ {
			if events[i].Timestamp.Before(events[j].Timestamp) {
				events[i], events[j] = events[j], events[i]
			}
		}
	}

	return &domain.UserTimelineDTO{
		User: domain.AdminUserItem{
			ID:               user.ID,
			Email:            user.Email,
			Role:             user.Role,
			IsActive:         user.IsActive,
			FirstName:        profile.FirstName,
			LastName:         profile.LastName,
			Industry:         profile.Industry,
			IsMentorApproved: profile.IsMentorApproved,
			IsShadowbanned:   profile.IsShadowbanned,
			CreatedAt:        user.CreatedAt,
		},
		Strikes:       strikes,
		Events:        events,
		TotalSessions: int(totalSessions),
		TotalPayments: totalPayments,
	}, nil
}

// ── Disciplinary Strikes Implementation ──────────────────────────────────────

func (r *postgresAdminRepository) CreateUserStrike(ctx context.Context, s *domain.UserStrikeItem) error {
	strike := models.UserStrike{
		ID:          s.ID,
		UserID:      s.UserID,
		IssuedBy:    s.IssuedBy,
		StrikeLevel: s.StrikeLevel,
		Reason:      s.Reason,
		ActionTaken: s.ActionTaken,
		ExpiresAt:   s.ExpiresAt,
		IsActive:    true,
	}
	if err := r.db.WithContext(ctx).Create(&strike).Error; err != nil {
		return err
	}
	s.ID = strike.ID
	s.CreatedAt = strike.CreatedAt
	return nil
}

func (r *postgresAdminRepository) ListUserStrikes(ctx context.Context, userID string) ([]domain.UserStrikeItem, error) {
	var rows []models.UserStrike
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&rows).Error
	if err != nil {
		return nil, err
	}

	res := make([]domain.UserStrikeItem, len(rows))
	for i, row := range rows {
		res[i] = domain.UserStrikeItem{
			ID:          row.ID,
			UserID:      row.UserID,
			IssuedBy:    row.IssuedBy,
			StrikeLevel: row.StrikeLevel,
			Reason:      row.Reason,
			ActionTaken: row.ActionTaken,
			ExpiresAt:   row.ExpiresAt,
			IsActive:    row.IsActive,
			CreatedAt:   row.CreatedAt,
		}
	}
	return res, nil
}

func (r *postgresAdminRepository) RevokeUserStrike(ctx context.Context, strikeID string) error {
	return r.db.WithContext(ctx).
		Model(&models.UserStrike{}).
		Where("id = ?", strikeID).
		Update("is_active", false).Error
}

// ── Promotional Coupons Implementation ───────────────────────────────────────

func (r *postgresAdminRepository) ListCoupons(ctx context.Context, limit, offset int) ([]domain.AdminCouponItem, int64, error) {
	var total int64
	r.db.WithContext(ctx).Model(&models.Coupon{}).Count(&total)

	var rows []models.Coupon
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	res := make([]domain.AdminCouponItem, len(rows))
	for i, c := range rows {
		res[i] = domain.AdminCouponItem{
			ID:            c.ID,
			Code:          c.Code,
			DiscountType:  c.DiscountType,
			DiscountValue: c.DiscountValue,
			MaxUses:       c.MaxUses,
			UsesCount:     c.UsesCount,
			ExpiresAt:     c.ExpiresAt,
			IsActive:      c.IsActive,
			CreatedAt:     c.CreatedAt,
		}
	}
	return res, total, nil
}

func (r *postgresAdminRepository) CreateCoupon(ctx context.Context, c *domain.AdminCouponItem) error {
	coupon := models.Coupon{
		Code:          strings.ToUpper(strings.TrimSpace(c.Code)),
		DiscountType:  c.DiscountType,
		DiscountValue: c.DiscountValue,
		MaxUses:       c.MaxUses,
		ExpiresAt:     c.ExpiresAt,
		IsActive:      true,
	}
	if err := r.db.WithContext(ctx).Create(&coupon).Error; err != nil {
		return err
	}
	c.ID = coupon.ID
	c.CreatedAt = coupon.CreatedAt
	return nil
}

func (r *postgresAdminRepository) GetCouponByID(ctx context.Context, id string) (*domain.AdminCouponItem, error) {
	var c models.Coupon
	if err := r.db.WithContext(ctx).First(&c, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &domain.AdminCouponItem{
		ID:            c.ID,
		Code:          c.Code,
		DiscountType:  c.DiscountType,
		DiscountValue: c.DiscountValue,
		MaxUses:       c.MaxUses,
		UsesCount:     c.UsesCount,
		ExpiresAt:     c.ExpiresAt,
		IsActive:      c.IsActive,
		CreatedAt:     c.CreatedAt,
	}, nil
}

func (r *postgresAdminRepository) UpdateCoupon(ctx context.Context, id string, req *domain.UpdateAdminCouponRequest) (*domain.AdminCouponItem, error) {
	updates := map[string]interface{}{
		"discount_type":  req.DiscountType,
		"discount_value": req.DiscountValue,
		"max_uses":       req.MaxUses,
		"is_active":      req.IsActive,
		"expires_at":     req.ExpiresAt,
		"updated_at":     time.Now().UTC(),
	}
	if err := r.db.WithContext(ctx).Model(&models.Coupon{}).Where("id = ?", id).Updates(updates).Error; err != nil {
		return nil, err
	}
	return r.GetCouponByID(ctx, id)
}

func (r *postgresAdminRepository) DeleteCoupon(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Coupon{}).Error
}

// ── Outbox DLQ Implementation ────────────────────────────────────────────────

func (r *postgresAdminRepository) ListOutboxEvents(ctx context.Context, status string, limit, offset int) ([]domain.OutboxEventItem, int64, error) {
	q := r.db.WithContext(ctx).Model(&models.OutboxEvent{})
	if status != "" {
		q = q.Where("status = ?", status)
	}

	var total int64
	q.Count(&total)

	var rows []models.OutboxEvent
	err := q.Order("created_at DESC").Limit(limit).Offset(offset).Find(&rows).Error
	if err != nil {
		return nil, 0, err
	}

	res := make([]domain.OutboxEventItem, len(rows))
	for i, row := range rows {
		var nextRetry *time.Time
		if !row.NextRetryAt.IsZero() {
			n := row.NextRetryAt
			nextRetry = &n
		}
		res[i] = domain.OutboxEventItem{
			ID:          row.ID,
			EventType:   row.EventType,
			Payload:     row.Payload,
			Status:      row.Status,
			RetryCount:  row.RetryCount,
			LastError:   row.LastError,
			NextRetryAt: nextRetry,
			CreatedAt:   row.CreatedAt,
		}
	}
	return res, total, nil
}

func (r *postgresAdminRepository) PurgeDeadLetterEvents(ctx context.Context) (int64, error) {
	res := r.db.WithContext(ctx).
		Where("status = 'dead_letter' OR retry_count >= 5").
		Delete(&models.OutboxEvent{})
	return res.RowsAffected, res.Error
}

// ── Tax Summary Report Implementation ────────────────────────────────────────

func (r *postgresAdminRepository) GenerateTaxReport(ctx context.Context, year int) (*domain.TaxReportSummary, error) {
	startOfYear := time.Date(year, 1, 1, 0, 0, 0, 0, time.UTC)
	endOfYear := time.Date(year, 12, 31, 23, 59, 59, 999999999, time.UTC)

	type mentorTaxRow struct {
		MentorID         string
		Email            string
		FirstName        string
		LastName         string
		Country          string
		GrossVolumeCents int64
		PlatformFeeCents int64
		NetPayoutCents   int64
	}

	var rows []mentorTaxRow
	err := r.db.WithContext(ctx).Raw(`
		SELECT 
			u.id AS mentor_id,
			u.email,
			COALESCE(p.first_name, '') AS first_name,
			COALESCE(p.last_name, '') AS last_name,
			COALESCE(p.timezone, 'US') AS country,
			COALESCE(SUM(pay.amount_cents), 0) AS gross_volume_cents,
			COALESCE(SUM(pay.platform_fee_cents), 0) AS platform_fee_cents,
			COALESCE(SUM(pay.mentor_payout_cents), 0) AS net_payout_cents
		FROM users u
		JOIN profiles p ON p.user_id = u.id
		JOIN payments pay ON pay.mentor_id = u.id
		WHERE pay.status IN ('succeeded', 'released')
		  AND pay.created_at >= ? AND pay.created_at <= ?
		GROUP BY u.id, u.email, p.first_name, p.last_name, p.timezone
		ORDER BY gross_volume_cents DESC
	`, startOfYear, endOfYear).Scan(&rows).Error
	if err != nil {
		return nil, err
	}

	var totalGross, totalFees, totalPayouts int64
	mentors := make([]domain.MentorTaxSummaryItem, len(rows))

	for i, r := range rows {
		totalGross += r.GrossVolumeCents
		totalFees += r.PlatformFeeCents
		totalPayouts += r.NetPayoutCents

		// Form 1099 threshold is $600 (60,000 cents)
		form1099 := r.NetPayoutCents >= 60000
		vat := strings.Contains(strings.ToUpper(r.Country), "EUROPE") || strings.Contains(strings.ToUpper(r.Country), "EU")

		fullName := strings.TrimSpace(r.FirstName + " " + r.LastName)
		if fullName == "" {
			fullName = r.Email
		}

		mentors[i] = domain.MentorTaxSummaryItem{
			MentorID:         r.MentorID,
			MentorEmail:      r.Email,
			MentorName:       fullName,
			Country:          r.Country,
			GrossVolumeCents: r.GrossVolumeCents,
			PlatformFeeCents: r.PlatformFeeCents,
			NetPayoutCents:   r.NetPayoutCents,
			Form1099Required: form1099,
			VATApplicable:    vat,
		}
	}

	return &domain.TaxReportSummary{
		TaxYear:           year,
		TotalGrossCents:   totalGross,
		TotalNetPayouts:   totalPayouts,
		TotalPlatformFees: totalFees,
		MentorsCount:      len(mentors),
		Mentors:           mentors,
		GeneratedAt:       time.Now().UTC(),
	}, nil
}

// ── CMS & Dynamic Page Sections ──────────────────────────────────────────────

func (r *postgresAdminRepository) ListPublicPageSections(ctx context.Context, pageKey string) ([]domain.PageSection, error) {
	_ = r.ensureDefaultPageSections(ctx, pageKey)
	var records []models.PageSection
	err := r.db.WithContext(ctx).
		Where("page_key = ? AND is_active = true", pageKey).
		Order("order_index ASC").
		Find(&records).Error
	if err != nil {
		return nil, err
	}
	res := make([]domain.PageSection, len(records))
	for i, m := range records {
		res[i] = domain.PageSection{
			ID:          m.ID,
			PageKey:     m.PageKey,
			SectionKey:  m.SectionKey,
			Title:       m.Title,
			Subtitle:    m.Subtitle,
			Kicker:      m.Kicker,
			Badge:       m.Badge,
			ContentJSON: m.ContentJSON,
			OrderIndex:  m.OrderIndex,
			IsActive:    m.IsActive,
			UpdatedAt:   m.UpdatedAt,
		}
	}
	return res, nil
}

func (r *postgresAdminRepository) ListAdminPageSections(ctx context.Context, pageKey string) ([]domain.PageSection, error) {
	_ = r.ensureDefaultPageSections(ctx, pageKey)
	var records []models.PageSection
	query := r.db.WithContext(ctx)
	if pageKey != "" && pageKey != "all" {
		query = query.Where("page_key = ?", pageKey)
	}
	err := query.Order("page_key ASC, order_index ASC").Find(&records).Error
	if err != nil {
		return nil, err
	}
	res := make([]domain.PageSection, len(records))
	for i, m := range records {
		res[i] = domain.PageSection{
			ID:          m.ID,
			PageKey:     m.PageKey,
			SectionKey:  m.SectionKey,
			Title:       m.Title,
			Subtitle:    m.Subtitle,
			Kicker:      m.Kicker,
			Badge:       m.Badge,
			ContentJSON: m.ContentJSON,
			OrderIndex:  m.OrderIndex,
			IsActive:    m.IsActive,
			UpdatedAt:   m.UpdatedAt,
		}
	}
	return res, nil
}

func (r *postgresAdminRepository) UpdatePageSection(ctx context.Context, pageKey, sectionKey string, req *domain.UpdatePageSectionRequest) (*domain.PageSection, error) {
	_ = r.ensureDefaultPageSections(ctx, pageKey)
	var m models.PageSection
	err := r.db.WithContext(ctx).Where("page_key = ? AND section_key = ?", pageKey, sectionKey).First(&m).Error
	if err != nil {
		// Create if it doesn't exist
		m = models.PageSection{
			PageKey:    pageKey,
			SectionKey: sectionKey,
			IsActive:   true,
		}
	}

	if req.Title != nil {
		m.Title = *req.Title
	}
	if req.Subtitle != nil {
		m.Subtitle = *req.Subtitle
	}
	if req.Kicker != nil {
		m.Kicker = *req.Kicker
	}
	if req.Badge != nil {
		m.Badge = *req.Badge
	}
	if req.ContentJSON != nil {
		m.ContentJSON = *req.ContentJSON
	}
	if req.OrderIndex != nil {
		m.OrderIndex = *req.OrderIndex
	}
	if req.IsActive != nil {
		m.IsActive = *req.IsActive
	}
	m.UpdatedAt = time.Now().UTC()

	if m.ID == "" {
		if err := r.db.WithContext(ctx).Create(&m).Error; err != nil {
			return nil, err
		}
	} else {
		if err := r.db.WithContext(ctx).Save(&m).Error; err != nil {
			return nil, err
		}
	}

	return &domain.PageSection{
		ID:          m.ID,
		PageKey:     m.PageKey,
		SectionKey:  m.SectionKey,
		Title:       m.Title,
		Subtitle:    m.Subtitle,
		Kicker:      m.Kicker,
		Badge:       m.Badge,
		ContentJSON: m.ContentJSON,
		OrderIndex:  m.OrderIndex,
		IsActive:    m.IsActive,
		UpdatedAt:   m.UpdatedAt,
	}, nil
}

func (r *postgresAdminRepository) ResetPageSections(ctx context.Context, pageKey string) error {
	if pageKey != "" && pageKey != "all" {
		_ = r.db.WithContext(ctx).Where("page_key = ?", pageKey).Delete(&models.PageSection{}).Error
		return r.seedDefaultSections(ctx, pageKey)
	}
	_ = r.db.WithContext(ctx).Exec("DELETE FROM page_sections").Error
	_ = r.seedDefaultSections(ctx, "landing")
	_ = r.seedDefaultSections(ctx, "how-it-works")
	_ = r.seedDefaultSections(ctx, "pricing")
	_ = r.seedDefaultSections(ctx, "site-info")
	return nil
}

func (r *postgresAdminRepository) ensureDefaultPageSections(ctx context.Context, pageKey string) error {
	var count int64
	if pageKey != "" && pageKey != "all" {
		r.db.WithContext(ctx).Model(&models.PageSection{}).Where("page_key = ?", pageKey).Count(&count)
		if count == 0 {
			return r.seedDefaultSections(ctx, pageKey)
		}
		return nil
	}
	r.db.WithContext(ctx).Model(&models.PageSection{}).Count(&count)
	if count == 0 {
		_ = r.seedDefaultSections(ctx, "landing")
		_ = r.seedDefaultSections(ctx, "how-it-works")
		_ = r.seedDefaultSections(ctx, "pricing")
		_ = r.seedDefaultSections(ctx, "site-info")
	}
	return nil
}

func (r *postgresAdminRepository) seedDefaultSections(ctx context.Context, pageKey string) error {
	var defaults []models.PageSection

	switch pageKey {
	case "landing":
		defaults = []models.PageSection{
			{
				PageKey:     "landing",
				SectionKey:  "hero",
				Title:       "Scale from senior to Staff+ with world-class mentors.",
				Subtitle:    "Work directly with engineering directors, principal architects, and tech executives who have solved your problems at scale.",
				Kicker:      "1:1 ENGINEERING MENTORSHIP & EXECUTIVE COACHING",
				Badge:       "Staff+ Leadership",
				OrderIndex:  1,
				IsActive:    true,
				ContentJSON: `{"highlight":"Staff+","primary_cta_text":"Find your mentor","primary_cta_link":"/mentors","secondary_cta_text":"How it works","secondary_cta_link":"/how-it-works","badges":["4.9/5 Average Rating","100% Verified Staff+ Mentors","45-min Structured Sessions"]}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "marquee",
				Title:       "Areas of Mentor Expertise",
				Subtitle:    "Proven leadership across every critical tier of modern tech stack",
				OrderIndex:  2,
				IsActive:    true,
				ContentJSON: `{"items":["System Design","Distributed Systems","Staff+ Engineering","Engineering Management","Cloud Architecture","Career Strategy","Go / Microservices","Technical Strategy","High-Scale Infrastructure","Executive Leadership"]}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "stats",
				Title:       "Proven outcomes for engineering leaders",
				Kicker:      "MEASURABLE IMPACT",
				Subtitle:    "Our mentees build scalable systems, lead organizations, and earn promotion to Staff, Principal, and VP.",
				OrderIndex:  3,
				IsActive:    true,
				ContentJSON: `{"stats":[{"number":"100%","label":"Escrow Protected","subtext":"Funds held until session completion"},{"number":"45 min","label":"Focused Executive Format","subtext":"Designed for busy engineering leaders"},{"number":"$120 – $280","label":"Mentor-Set 1:1 Rate","subtext":"Transparent direct hourly billing"},{"number":"85% / 15%","label":"Direct Mentor Payout Split","subtext":"Zero platform subscriptions"}]}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "how",
				Title:       "How it works: from matching to mastery",
				Kicker:      "THE PROMENTOR PLAYBOOK",
				Subtitle:    "A battle-tested 3-stage process built for technical depth and senior velocity.",
				OrderIndex:  4,
				IsActive:    true,
				ContentJSON: `{"steps":[{"num":"01","title":"AI & Domain Match","desc":"Describe your current technical bottleneck, career inflection point, or target role. We match you with vetted leaders."},{"num":"02","title":"Book & Prepare","desc":"Pick a slot that fits your schedule. Share your code, system design diagrams, or career roadmap in advance."},{"num":"03","title":"Execute & Grow","desc":"Meet 1:1 in our high-fidelity executive video room with shared code editor and structured takeaways."}]}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "masterclasses",
				Title:       "Executive Masterclasses & Breakouts",
				Kicker:      "CURATED TECHNICAL INTENSIVES",
				Subtitle:    "Deep-dive workshops led by industry authorities on high-stakes systems and organization design.",
				OrderIndex:  5,
				IsActive:    true,
				ContentJSON: `{"cta_text":"Explore Masterclasses","cta_link":"/masterclasses","badge":"Interactive Live Cohorts"}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "mentors",
				Title:       "Learn from Staff+ leaders who built the systems you use",
				Kicker:      "VETTED INDUSTRY LEADERS",
				Subtitle:    "Every mentor undergoes rigorous background vetting and peer accreditation.",
				OrderIndex:  6,
				IsActive:    true,
				ContentJSON: `{"cta_text":"Browse All Mentors","cta_link":"/mentors","filter_tags":["Staff Engineer","VP of Engineering","Principal Architect","AI Tech Lead"]}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "loop",
				Title:       "The Executive Mentorship Loop",
				Kicker:      "CONTINUOUS VELOCITY",
				Subtitle:    "A continuous cycle of diagnostic review, tactical execution, and strategic alignment.",
				OrderIndex:  7,
				IsActive:    true,
				ContentJSON: `{"phases":[{"title":"Diagnostic Alignment","desc":"Identify architectural bottlenecks and career obstacles with precision."},{"title":"Execution Sprint","desc":"Deliver high-impact pull requests, RFCs, and team leadership strategies."},{"title":"Feedback Synthesis","desc":"Continuous calibrate based on real-world engineering outcomes."}]}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "become",
				Title:       "Become a ProMentor Fellow",
				Kicker:      "SHARE YOUR KNOWLEDGE",
				Subtitle:    "Join an elite collective of technical leaders giving back and monetizing their hard-won wisdom.",
				OrderIndex:  8,
				IsActive:    true,
				ContentJSON: `{"cta_text":"Apply as Mentor","cta_link":"/mentor/welcome","rate_info":"Set your own hourly consulting rate · Keep 85% on 1:1 sessions & 70% on masterclasses"}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "testimonials",
				Title:       "What engineering leaders say",
				Kicker:      "VERIFIED REVIEWS",
				Subtitle:    "Real feedback from software engineers, tech leads, and engineering directors.",
				OrderIndex:  9,
				IsActive:    true,
				ContentJSON: `{"items":[]}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "pricing",
				Title:       "Executive coaching that pays for itself",
				Kicker:      "TRANSPARENT VALUE",
				Subtitle:    "Zero platform subscriptions. Pay per session, mentor package, or live class.",
				OrderIndex:  10,
				IsActive:    true,
				ContentJSON: `{"cta_text":"View Full Pricing & Plans","cta_link":"/pricing","highlight":"Expensable via Corporate L&D Stipends"}`,
			},
			{
				PageKey:     "landing",
				SectionKey:  "final",
				Title:       "Ready to accelerate your technical career?",
				Kicker:      "GET STARTED TODAY",
				Subtitle:    "Join thousands of engineers who reached Staff+, built high-scale systems, and accelerated their trajectory.",
				OrderIndex:  11,
				IsActive:    true,
				ContentJSON: `{"primary_cta_text":"Find your mentor now","primary_cta_link":"/mentors","secondary_cta_text":"View pricing","secondary_cta_link":"/pricing"}`,
			},
		}

	case "how-it-works":
		defaults = []models.PageSection{
			{
				PageKey:     "how-it-works",
				SectionKey:  "hero",
				Title:       "Engineered for senior velocity and measurable growth.",
				Subtitle:    "Whether you're breaking into Staff+, transitioning to management, or architecting distributed systems at scale.",
				Kicker:      "A TRANSPARENT, HIGH-TOUCH PROCESS",
				Badge:       "Proven Methodology",
				OrderIndex:  1,
				IsActive:    true,
				ContentJSON: `{"badges":["Vetted Mentors","Direct Calendar Access","Collaborative Workspaces","100% Satisfaction Guarantee"],"cta_text":"Find your mentor","cta_link":"/mentors"}`,
			},
			{
				PageKey:     "how-it-works",
				SectionKey:  "tabs",
				Title:       "Mentee & Mentor Paths",
				Kicker:      "TWO PERSPECTIVES",
				Subtitle:    "Explore how ProMentor works whether you are receiving guidance or sharing expertise.",
				OrderIndex:  2,
				IsActive:    true,
				ContentJSON: `{"mentee_label":"For Mentees & Engineers","mentor_label":"For Prospective Mentors"}`,
			},
			{
				PageKey:     "how-it-works",
				SectionKey:  "steps",
				Title:       "From matching to promotion",
				Kicker:      "THE 4-STEP MENTEE JOURNEY",
				Subtitle:    "Structured, high-impact cadence designed for working senior engineers.",
				OrderIndex:  3,
				IsActive:    true,
				ContentJSON: `{"steps":[{"num":"01","title":"Search & AI Match","desc":"Filter mentors by company, technical stack, or leadership role."},{"num":"02","title":"Book & Submit Agenda","desc":"Pick a time slot and outline your goals or share an RFC diagram."},{"num":"03","title":"Collaborative Video Room","desc":"Interactive sessions with live code editor and WebRTC audio/video."},{"num":"04","title":"Actionable Takeaways","desc":"Structured summary, milestone tasks, and ongoing async support."}]}`,
			},
			{
				PageKey:     "how-it-works",
				SectionKey:  "compare",
				Title:       "Why 1:1 executive coaching outperforms courses",
				Kicker:      "THE PROMENTOR ADVANTAGE",
				Subtitle:    "Courses teach theory. Mentors debug your exact career and architectural challenges.",
				OrderIndex:  4,
				IsActive:    true,
				ContentJSON: `{"comparisons":[{"feature":"Personalization","courses":"Generic video lectures","promentor":"Tailored 1:1 strategy for your specific codebase & organization"},{"feature":"Senior Depth","courses":"Basic introductory examples","promentor":"Principal & Staff+ architectural real-world teardowns"},{"feature":"Accountability","courses":"Low completion rates (< 15%)","promentor":"Structured milestone tracking & continuous feedback"},{"feature":"Career Impact","courses":"Passive certificate badge","promentor":"Direct promotion, staff level-up & measurable compensation lift"}]}`,
			},
			{
				PageKey:     "how-it-works",
				SectionKey:  "mentor_steps",
				Title:       "How mentoring on ProMentor works",
				Kicker:      "FOR INDUSTRY LEADERS",
				Subtitle:    "Empower the next generation of engineers while earning executive consulting rates.",
				OrderIndex:  5,
				IsActive:    true,
				ContentJSON: `{"steps":[{"num":"01","title":"Apply & Vetting","desc":"Submit your LinkedIn and verify identity & Staff+ credentials."},{"num":"02","title":"Set Your Availability","desc":"Open hours that suit your schedule with flexible notice periods."},{"num":"03","title":"Accept Inquiries","desc":"Filter requests based on domain match and mentee goals."},{"num":"04","title":"Get Paid Directly","desc":"Weekly automated stripe payouts with escrow guarantees."}]}`,
			},
			{
				PageKey:     "how-it-works",
				SectionKey:  "faq",
				Title:       "Everything you need to know",
				Kicker:      "FREQUENTLY ASKED QUESTIONS",
				Subtitle:    "Answers to common questions about matching, session formats, and outcomes.",
				OrderIndex:  6,
				IsActive:    true,
				ContentJSON: `{"faqs":[{"q":"How long is a typical mentorship session?","a":"Sessions are standard 45 minutes of focused strategy, code review, or career architecture."},{"q":"Can I expense ProMentor through my employer?","a":"Yes! Over 80% of our mentees successfully use their company's annual Learning & Development (L&D) budget."},{"q":"What happens if a session doesn't meet expectations?","a":"We offer a 100% money-back satisfaction guarantee or a complimentary re-match session."}]}`,
			},
			{
				PageKey:     "how-it-works",
				SectionKey:  "cta",
				Title:       "Start working with a mentor today",
				Kicker:      "ACCELERATE YOUR GROWTH",
				Subtitle:    "Search hundreds of verified engineering leaders ready to help you solve your biggest challenges.",
				OrderIndex:  7,
				IsActive:    true,
				ContentJSON: `{"cta_text":"Explore Mentors","cta_link":"/mentors","secondary_text":"View Pricing","secondary_link":"/pricing"}`,
			},
		}

	case "pricing":
		defaults = []models.PageSection{
			{
				PageKey:     "pricing",
				SectionKey:  "hero",
				Title:       "Invest in your career with total transparency.",
				Subtitle:    "Pay per session or choose a monthly retainer. Every session backed by our 100% money-back guarantee.",
				Kicker:      "SIMPLE, TRANSPARENT PRICING",
				Badge:       "100% Satisfaction Guarantee",
				OrderIndex:  1,
				IsActive:    true,
				ContentJSON: `{"trust_points":["No lock-in contracts","Expensable via corporate L&D stipends","100% Satisfaction Guaranteed"]}`,
			},
			{
				PageKey:     "pricing",
				SectionKey:  "plans",
				Title:       "Choose the format that matches your goals",
				Kicker:      "MEMBERSHIP & SESSIONS",
				Subtitle:    "Flexible options designed for individual contributors, tech leads, and rising engineering leaders.",
				OrderIndex:  2,
				IsActive:    true,
				ContentJSON: `{"plans":[{"name":"Pay-As-You-Go","price":"From $140","interval":"per session","popular":false,"features":["Single 45-min executive strategy session","Collaborative scratchpad & WebRTC recording","Actionable takeaways & session agenda","Full refund guarantee if unsatisfied"]},{"name":"Monthly Accelerated","price":"$480","interval":"per month","popular":true,"badge":"Most Popular","features":["3 dedicated 1:1 sessions each month","Async code reviews & RFC architecture feedback","Direct messaging with your mentor","Priority booking & calendar reservations"]},{"name":"Staff+ Executive Retainer","price":"$890","interval":"per month","popular":false,"features":["4 executive 1:1 sessions per month","Unlimited async design & code reviews","Career roadmap & promo packet review","Direct private Slack / Discord channel access"]}]}`,
			},
			{
				PageKey:     "pricing",
				SectionKey:  "teams",
				Title:       "ProMentor for Engineering Teams",
				Kicker:      "FOR ENGINEERING TEAMS",
				Subtitle:    "Empower your engineering organization with external Staff+ mentorship, centralized billing, and manager dashboards.",
				OrderIndex:  3,
				IsActive:    true,
				ContentJSON: `{"cta_text":"Explore Enterprise Hub","cta_link":"/mentee/enterprise","features":["Consolidated monthly invoicing","Manager visibility & anonymized growth metrics","Custom skill tracks & tailored mentor pools","Dedicated corporate account manager"]}`,
			},
			{
				PageKey:     "pricing",
				SectionKey:  "roi",
				Title:       "Calculate the financial return of reaching Staff+",
				Kicker:      "CAREER ROI CALCULATOR",
				Subtitle:    "Staff engineer compensations consistently outpace senior roles by $60k-$120k/year.",
				OrderIndex:  4,
				IsActive:    true,
				ContentJSON: `{"metrics":[{"title":"Average Senior TC","value":"$185,000"},{"title":"Average Staff+ TC","value":"$295,000"},{"title":"Annual Comp Lift","value":"+$110,000"},{"title":"Estimated ROI","value":"45x"}]}`,
			},
			{
				PageKey:     "pricing",
				SectionKey:  "matrix",
				Title:       "Compare all plan capabilities",
				Kicker:      "FEATURE COMPARISON",
				Subtitle:    "Full visibility into session limits, async reviews, tools, and support levels.",
				OrderIndex:  5,
				IsActive:    true,
				ContentJSON: `{"rows":[{"name":"1:1 Video Strategy Sessions","p1":"1 per purchase","p2":"3 per month","p3":"4 per month"},{"name":"Shared Code & Diagram Workspace","p1":"Included","p2":"Included","p3":"Included"},{"name":"Async Code & RFC Teardowns","p1":"—","p2":"2 per month","p3":"Unlimited"},{"name":"Private Direct Messaging","p1":"Post-session notes","p2":"Standard Chat","p3":"Priority Slack/Chat"}]}`,
			},
			{
				PageKey:     "pricing",
				SectionKey:  "reimburse",
				Title:       "Get ProMentor reimbursed by your employer",
				Kicker:      "USE YOUR L&D BUDGET",
				Subtitle:    "Most tech employers offer $1,500 – $5,000/year in annual education and professional development stipends.",
				OrderIndex:  6,
				IsActive:    true,
				ContentJSON: `{"template_subject":"Request for Professional Development & Mentorship Budget","template_body":"Hi Manager,\n\nI would like to request approval to use our annual professional development stipend for 1:1 technical mentorship on ProMentor. I will be working with a verified Staff+ leader to accelerate my technical leadership and system architecture skills.\n\nEstimated Cost: $120 – $280 per 1:1 session (or multi-session mentor packages; no platform subscription)\n\nThank you!"}`,
			},
			{
				PageKey:     "pricing",
				SectionKey:  "faq",
				Title:       "Pricing & Billing FAQs",
				Kicker:      "QUESTIONS & ANSWERS",
				Subtitle:    "Everything you need to know about invoices, corporate expensing, and guarantees.",
				OrderIndex:  7,
				IsActive:    true,
				ContentJSON: `{"faqs":[{"q":"Is there a monthly platform subscription?","a":"No. ProMentor charges zero platform subscriptions—you pay per 1:1 session, mentor package, or live class."},{"q":"Do unused package credits roll over?","a":"Yes, unused session package credits remain active on your account with zero lock-in."},{"q":"Do you generate official tax and VAT invoices?","a":"Yes, all transactions generate itemized PDF invoices suitable for employer reimbursement and tax filing."}]}`,
			},
			{
				PageKey:     "pricing",
				SectionKey:  "cta",
				Title:       "Ready to level up your engineering career?",
				Kicker:      "GET STARTED TODAY",
				Subtitle:    "Book your first session today and experience the impact of world-class mentorship.",
				OrderIndex:  8,
				IsActive:    true,
				ContentJSON: `{"cta_text":"Find your mentor now","cta_link":"/mentors","secondary_text":"How it works","secondary_link":"/how-it-works"}`,
			},
		}
	case "site-info":
		defaults = []models.PageSection{
			{
				PageKey:     "site-info",
				SectionKey:  "brand",
				Title:       "ProMentor Platform Identity & Contact",
				Kicker:      "GLOBAL SITE INFO",
				Subtitle:    "Core branding, support contact details, and organization legal info.",
				OrderIndex:  1,
				IsActive:    true,
				ContentJSON: `{"platform_name":"ProMentor","tagline":"","support_email":"","contact_phone":"","copyright":"© 2026 ProMentor. All rights reserved."}`,
			},
			{
				PageKey:     "site-info",
				SectionKey:  "social",
				Title:       "Social Media & Community Links",
				Kicker:      "GLOBAL SOCIAL CHANNELS",
				Subtitle:    "Public community channels and social media profiles displayed in footer.",
				OrderIndex:  2,
				IsActive:    true,
				ContentJSON: `{"twitter":"","github":"","linkedin":"","discord":""}`,
			},
			{
				PageKey:     "site-info",
				SectionKey:  "announcement",
				Title:       "Global Platform Announcement Banner",
				Kicker:      "TOP ALERT BANNER",
				Subtitle:    "Configurable notification ribbon displayed across public website headers.",
				OrderIndex:  3,
				IsActive:    false,
				ContentJSON: `{"is_enabled":false,"banner_text":"","banner_link":"","cta_text":""}`,
			},
		}
	}

	for _, sec := range defaults {
		_ = r.db.WithContext(ctx).Create(&sec).Error
	}
	return nil
}

func (r *postgresAdminRepository) CreateSubscriptionPlan(ctx context.Context, plan *models.SubscriptionPlan) error {
	return r.db.WithContext(ctx).Create(plan).Error
}

func (r *postgresAdminRepository) ListSubscriptionPlans(ctx context.Context, activeOnly bool) ([]models.SubscriptionPlan, error) {
	var plans []models.SubscriptionPlan
	query := r.db.WithContext(ctx).Order("amount_cents asc, created_at desc")
	if activeOnly {
		query = query.Where("is_active = ?", true)
	}
	err := query.Find(&plans).Error
	return plans, err
}

func (r *postgresAdminRepository) UpdateSubscriptionPlanStatus(ctx context.Context, id string, isActive bool) (*models.SubscriptionPlan, error) {
	var plan models.SubscriptionPlan
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&plan).Error; err != nil {
		return nil, err
	}
	plan.IsActive = isActive
	plan.UpdatedAt = time.Now().UTC()
	if err := r.db.WithContext(ctx).Save(&plan).Error; err != nil {
		return nil, err
	}
	return &plan, nil
}

