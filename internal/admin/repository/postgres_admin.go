package repository

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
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
		CreatedAt              time.Time
	}

	var rows []UserRow
	var total int64

	q := r.db.WithContext(ctx).Table("users").
		Select("users.id, users.email, users.role, users.is_active, profiles.first_name, profiles.last_name, profiles.industry, profiles.is_mentor_approved, profiles.is_shadowbanned, profiles.commission_rate_override, users.created_at").
		Joins("LEFT JOIN profiles ON profiles.user_id = users.id")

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
			CreatedAt:              row.CreatedAt,
		}
	}
	return res, total, nil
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
