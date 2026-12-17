package usecase

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"promentor/internal/admin/domain"
	"promentor/pkg/auth"
	"promentor/pkg/middleware"
	"promentor/pkg/models"
	"promentor/pkg/stripe"
)

type adminUsecase struct {
	repo domain.AdminRepository
}

func NewAdminUsecase(r domain.AdminRepository) domain.AdminUsecase {
	return &adminUsecase{
		repo: r,
	}
}

func (u *adminUsecase) GetPlatformStats(ctx context.Context) (*domain.PlatformStats, error) {
	return u.repo.GetPlatformStats(ctx)
}

func (u *adminUsecase) ListUsers(ctx context.Context, query, role string, limit, offset int) ([]domain.AdminUserItem, int64, error) {
	return u.repo.ListUsers(ctx, query, role, limit, offset)
}

func (u *adminUsecase) SetUserActive(ctx context.Context, adminID, userID string, isActive bool, ip string) error {
	if err := u.repo.SetUserActive(ctx, userID, isActive); err != nil {
		return err
	}

	action := "user_activated"
	if !isActive {
		action = "user_suspended"
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     action,
		TargetType: "user",
		TargetID:   userID,
		Details:    fmt.Sprintf("Admin set is_active = %t", isActive),
		IPAddress:  ip,
	})

	return nil
}

func (u *adminUsecase) GetUserDetail(ctx context.Context, userID string) (*domain.AdminUserDetail, error) {
	return u.repo.GetUserDetail(ctx, userID)
}

// VerifyUserEmail lets an administrator manually mark a user's email as verified, with an audit trail.
func (u *adminUsecase) VerifyUserEmail(ctx context.Context, adminID, userID, ip string) (*time.Time, error) {
	verifiedAt, err := u.repo.SetUserEmailVerified(ctx, userID)
	if err != nil {
		return nil, err
	}
	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_email_verified_manually",
		TargetType: "user",
		TargetID:   userID,
		Details:    "Admin manually verified the user's email address",
		IPAddress:  ip,
	})
	return verifiedAt, nil
}

func (u *adminUsecase) VerifyMentor(ctx context.Context, adminID, mentorID string, isApproved bool, ip string) error {
	if err := u.repo.VerifyMentor(ctx, mentorID, isApproved); err != nil {
		return err
	}

	action := "mentor_verified"
	if !isApproved {
		action = "mentor_rejected"
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     action,
		TargetType: "mentor_profile",
		TargetID:   mentorID,
		Details:    fmt.Sprintf("Admin set is_mentor_approved = %t", isApproved),
		IPAddress:  ip,
	})

	return nil
}

func (u *adminUsecase) GetAuditLogs(ctx context.Context, limit, offset int) ([]domain.AuditLogItem, int64, error) {
	return u.repo.GetAuditLogs(ctx, limit, offset)
}

// ── Governance & Security ─────────────────────────────────────────────────────

func (u *adminUsecase) ImpersonateUser(ctx context.Context, adminID, targetUserID, ip string) (string, error) {
	token, err := auth.GenerateToken(targetUserID, "mentee")
	if err != nil {
		return "", err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_impersonation_started",
		TargetType: "user",
		TargetID:   targetUserID,
		Details:    "Admin generated impersonation token",
		IPAddress:  ip,
	})

	return token, nil
}

func (u *adminUsecase) RevokeAllUserSessions(ctx context.Context, adminID, targetUserID, ip string) error {
	if err := u.repo.RevokeAllUserSessions(ctx, targetUserID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_sessions_revoked",
		TargetType: "user",
		TargetID:   targetUserID,
		Details:    "Admin forcibly revoked all user refresh tokens and sessions",
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) ForcePasswordReset(ctx context.Context, adminID, targetUserID, ip string) error {
	if err := u.repo.ForcePasswordReset(ctx, targetUserID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_forced_password_reset",
		TargetType: "user",
		TargetID:   targetUserID,
		Details:    "Admin forced user password reset and locked existing session",
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) GDPRDataErasure(ctx context.Context, adminID, targetUserID, ip string) error {
	if err := u.repo.GDPRDataErasure(ctx, targetUserID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "gdpr_data_erasure_completed",
		TargetType: "user",
		TargetID:   targetUserID,
		Details:    "Admin executed complete GDPR/CCPA PII erasure and anonymization",
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) ShadowbanUser(ctx context.Context, adminID, targetUserID string, shadowban bool, ip string) error {
	if err := u.repo.ShadowbanUser(ctx, targetUserID, shadowban); err != nil {
		return err
	}

	action := "user_shadowbanned"
	if !shadowban {
		action = "user_unshadowbanned"
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     action,
		TargetType: "user",
		TargetID:   targetUserID,
		Details:    fmt.Sprintf("Admin set shadowban = %t", shadowban),
		IPAddress:  ip,
	})
	return nil
}

// ── Mentor QA & Commission ────────────────────────────────────────────────────

func (u *adminUsecase) UpdateMentorCommissionRate(ctx context.Context, adminID, mentorID string, rate float64, ip string) error {
	if rate < 0 || rate > 1.0 {
		return fmt.Errorf("invalid commission rate: must be between 0.00 and 1.00 (e.g. 0.10 for 10%%)")
	}

	if err := u.repo.UpdateMentorCommissionRate(ctx, mentorID, rate); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "mentor_commission_override_set",
		TargetType: "mentor_profile",
		TargetID:   mentorID,
		Details:    fmt.Sprintf("Admin updated commission rate override to %.2f%%", rate*100),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) GetMentorQualityMetrics(ctx context.Context, mentorID string) (*domain.MentorQualityMetrics, error) {
	return u.repo.GetMentorQualityMetrics(ctx, mentorID)
}

func (u *adminUsecase) AwardMentorBadge(ctx context.Context, adminID, mentorID, badgeID, ip string) error {
	if err := u.repo.AwardMentorBadge(ctx, mentorID, badgeID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "mentor_badge_awarded",
		TargetType: "mentor_profile",
		TargetID:   mentorID,
		Details:    fmt.Sprintf("Admin awarded badge ID: %s", badgeID),
		IPAddress:  ip,
	})
	return nil
}

// ── Financial & Escrow Operations ─────────────────────────────────────────────

func (u *adminUsecase) ForceReleaseEscrow(ctx context.Context, adminID, sessionID, reason, ip string) error {
	if err := u.repo.ForceReleaseEscrow(ctx, sessionID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "escrow_force_released",
		TargetType: "session",
		TargetID:   sessionID,
		Details:    "Admin force-released escrow funds. Reason: " + reason,
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) ForceRefundEscrow(ctx context.Context, adminID, sessionID, reason, ip string) error {
	if err := u.repo.ForceRefundEscrow(ctx, sessionID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "escrow_force_refunded",
		TargetType: "session",
		TargetID:   sessionID,
		Details:    "Admin force-refunded escrow funds to mentee. Reason: " + reason,
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) AdjustUserWallet(ctx context.Context, adminID, userID string, amountCents int64, reason, ip string) error {
	if reason == "" {
		return fmt.Errorf("mandatory reason required for wallet balance adjustments")
	}

	if err := u.repo.AdjustUserWallet(ctx, userID, amountCents, reason); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_wallet_adjusted",
		TargetType: "user",
		TargetID:   userID,
		Details:    fmt.Sprintf("Admin adjusted wallet balance by %d cents. Reason: %s", amountCents, reason),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) GetFinancialOverview(ctx context.Context) (*domain.FinancialOverview, error) {
	return u.repo.GetFinancialOverview(ctx)
}

func (u *adminUsecase) BatchProcessPayouts(ctx context.Context, adminID string, payoutIDs []string, ip string) (int, error) {
	count, err := u.repo.BatchProcessPayouts(ctx, payoutIDs)
	if err != nil {
		return 0, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "payouts_batch_processed",
		TargetType: "payout",
		TargetID:   fmt.Sprintf("count:%d", count),
		Details:    fmt.Sprintf("Admin batch approved and completed %d mentor payouts", count),
		IPAddress:  ip,
	})
	return count, nil
}

// ── Dispute Arbitration ───────────────────────────────────────────────────────

func (u *adminUsecase) ArbitrateDispute(ctx context.Context, adminID, disputeID, resolution, adminNotes string, refundPercent int, ip string) error {
	if resolution != "refund_mentee" && resolution != "payout_mentor" && resolution != "split" {
		return fmt.Errorf("invalid resolution: must be 'refund_mentee', 'payout_mentor', or 'split'")
	}

	if err := u.repo.ArbitrateDispute(ctx, disputeID, resolution, adminNotes, refundPercent); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "dispute_arbitrated",
		TargetType: "dispute",
		TargetID:   disputeID,
		Details:    fmt.Sprintf("Admin resolved dispute with decision %s (%d%% refund). Notes: %s", resolution, refundPercent, adminNotes),
		IPAddress:  ip,
	})
	return nil
}

// ── Broadcast Announcements ───────────────────────────────────────────────────

func (u *adminUsecase) BroadcastAnnouncement(ctx context.Context, adminID, targetRole, title, message string, sendEmail bool, ip string) (int, error) {
	if title == "" || message == "" {
		return 0, fmt.Errorf("announcement title and message are required")
	}

	count, err := u.repo.BroadcastAnnouncement(ctx, targetRole, title, message, sendEmail)
	if err != nil {
		return 0, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "announcement_broadcasted",
		TargetType: "notification",
		TargetID:   targetRole,
		Details:    fmt.Sprintf("Broadcast sent to %d users (role: %s, email: %t)", count, targetRole, sendEmail),
		IPAddress:  ip,
	})
	return count, nil
}

// ── Feature Flags & Security Policies ─────────────────────────────────────────

func (u *adminUsecase) ListFeatureFlags(ctx context.Context) ([]domain.FeatureFlagItem, error) {
	return u.repo.ListFeatureFlags(ctx)
}

func (u *adminUsecase) SetFeatureFlag(ctx context.Context, adminID, key, value string, enabled bool, desc, ip string) error {
	if key == "" {
		return fmt.Errorf("feature flag key is required")
	}

	if err := u.repo.SetFeatureFlag(ctx, key, value, enabled, desc); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "feature_flag_updated",
		TargetType: "system_setting",
		TargetID:   key,
		Details:    fmt.Sprintf("Admin updated feature flag %s: enabled=%t, val=%s", key, enabled, value),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) GetSecurityPolicy(ctx context.Context) (*domain.SecurityPolicyConfig, error) {
	return u.repo.GetSecurityPolicy(ctx)
}

func (u *adminUsecase) UpdateSecurityPolicy(ctx context.Context, adminID string, cfg *domain.SecurityPolicyConfig, ip string) error {
	if cfg == nil {
		return fmt.Errorf("security policy config cannot be nil")
	}

	if err := u.repo.UpdateSecurityPolicy(ctx, cfg); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "security_policy_updated",
		TargetType: "system_setting",
		TargetID:   "security_policy",
		Details:    fmt.Sprintf("Admin updated security policy: enforce_mfa=%t, max_attempts=%d", cfg.EnforceMFAForMentors, cfg.MaxLoginAttempts),
		IPAddress:  ip,
	})
	return nil
}

// ── Pricing Rules ─────────────────────────────────────────────────────────────

func (u *adminUsecase) ListCategoryPricingRules(ctx context.Context) ([]domain.CategoryPricingRuleItem, error) {
	return u.repo.ListCategoryPricingRules(ctx)
}

func (u *adminUsecase) SaveCategoryPricingRule(ctx context.Context, adminID string, req *domain.SaveCategoryPricingRuleRequest, ip string) error {
	if req.Category == "" {
		return fmt.Errorf("category name is required")
	}

	rule := &domain.CategoryPricingRuleItem{
		Category:           req.Category,
		PlatformFeePercent: req.PlatformFeePercent,
		MinHourlyRateCents: req.MinHourlyRateCents,
		MaxHourlyRateCents: req.MaxHourlyRateCents,
		IsActive:           req.IsActive,
	}

	if err := u.repo.SaveCategoryPricingRule(ctx, rule); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "category_pricing_rule_saved",
		TargetType: "pricing_rule",
		TargetID:   req.Category,
		Details:    fmt.Sprintf("Admin configured fee rule for %s (fee: %.1f%%, min: %d, max: %d)", req.Category, req.PlatformFeePercent, req.MinHourlyRateCents, req.MaxHourlyRateCents),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) DeleteCategoryPricingRule(ctx context.Context, adminID, id, ip string) error {
	if err := u.repo.DeleteCategoryPricingRule(ctx, id); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "category_pricing_rule_deleted",
		TargetType: "pricing_rule",
		TargetID:   id,
		Details:    fmt.Sprintf("Admin deleted pricing rule %s", id),
		IPAddress:  ip,
	})
	return nil
}

// ── Marketing Campaigns ───────────────────────────────────────────────────────

func (u *adminUsecase) CreateMarketingCampaign(ctx context.Context, adminID string, req *domain.CreateMarketingCampaignRequest, ip string) error {
	if req.Name == "" || req.Subject == "" || req.Body == "" {
		return fmt.Errorf("campaign name, subject, and body are required")
	}

	camp := &domain.MarketingCampaignItem{
		Name:           req.Name,
		TargetAudience: req.TargetAudience,
		Subject:        req.Subject,
		Body:           req.Body,
		Channel:        req.Channel,
		ScheduledAt:    req.ScheduledAt,
		CreatedBy:      adminID,
	}

	if err := u.repo.CreateMarketingCampaign(ctx, camp); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "marketing_campaign_created",
		TargetType: "campaign",
		TargetID:   req.Name,
		Details:    fmt.Sprintf("Admin created campaign %s (channel: %s, target: %s)", req.Name, req.Channel, req.TargetAudience),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) ListMarketingCampaigns(ctx context.Context, limit, offset int) ([]domain.MarketingCampaignItem, int64, error) {
	return u.repo.ListMarketingCampaigns(ctx, limit, offset)
}

// ── Fraud & Risk Alerts ───────────────────────────────────────────────────────

func (u *adminUsecase) ListFraudAlerts(ctx context.Context, limit, offset int) ([]domain.FraudAlertItem, int64, error) {
	return u.repo.ListFraudAlerts(ctx, limit, offset)
}

func (u *adminUsecase) DismissFraudAlert(ctx context.Context, adminID, alertID, ip string) error {
	if err := u.repo.DismissFraudAlert(ctx, alertID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "fraud_alert_dismissed",
		TargetType: "fraud_alert",
		TargetID:   alertID,
		Details:    "Admin reviewed and dismissed risk alert",
		IPAddress:  ip,
	})
	return nil
}

// ── Marketplace Spotlights ────────────────────────────────────────────────────

func (u *adminUsecase) ScheduleSpotlightMentor(ctx context.Context, adminID string, req *domain.ScheduleSpotlightRequest, ip string) error {
	if req.MentorID == "" || req.Category == "" {
		return fmt.Errorf("mentor id and category are required")
	}

	spot := &domain.ScheduledSpotlightItem{
		MentorID:  req.MentorID,
		Category:  req.Category,
		Rank:      req.Rank,
		ExpiresAt: req.ExpiresAt,
		CreatedBy: adminID,
	}

	if err := u.repo.ScheduleSpotlightMentor(ctx, spot); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "marketplace_spotlight_scheduled",
		TargetType: "featured_mentor",
		TargetID:   req.MentorID,
		Details:    fmt.Sprintf("Admin scheduled mentor spotlight in %s (rank: %d)", req.Category, req.Rank),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) ListScheduledSpotlights(ctx context.Context) ([]domain.ScheduledSpotlightItem, error) {
	return u.repo.ListScheduledSpotlights(ctx)
}

// ── System Cache & Backups ────────────────────────────────────────────────────

func (u *adminUsecase) PurgeCacheKey(ctx context.Context, adminID, cacheKey, ip string) error {
	if cacheKey == "" {
		cacheKey = "all"
	}

	if err := u.repo.PurgeCacheKey(ctx, cacheKey); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "system_cache_purged",
		TargetType: "cache",
		TargetID:   cacheKey,
		Details:    fmt.Sprintf("Admin triggered live cache purge for %s", cacheKey),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) TriggerSystemBackup(ctx context.Context, adminID, snapshotType, ip string) (*domain.SystemBackupItem, error) {
	item, err := u.repo.TriggerSystemBackup(ctx, adminID, snapshotType)
	if err != nil {
		return nil, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "system_backup_created",
		TargetType: "backup_record",
		TargetID:   item.ID,
		Details:    fmt.Sprintf("Admin initiated snapshot backup (type: %s, size: %.2fMB)", snapshotType, item.SizeMB),
		IPAddress:  ip,
	})
	return item, nil
}

func (u *adminUsecase) ListSystemBackups(ctx context.Context, limit, offset int) ([]domain.SystemBackupItem, int64, error) {
	return u.repo.ListSystemBackups(ctx, limit, offset)
}

// ── Data Export ───────────────────────────────────────────────────────────────

func (u *adminUsecase) ExportDataset(ctx context.Context, adminID, datasetType string, start, end *time.Time, ip string) ([]byte, string, error) {
	data, filename, err := u.repo.ExportDataset(ctx, datasetType, start, end)
	if err != nil {
		return nil, "", err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "data_export_downloaded",
		TargetType: "dataset",
		TargetID:   datasetType,
		Details:    fmt.Sprintf("Admin exported %s dataset (%d bytes)", datasetType, len(data)),
		IPAddress:  ip,
	})
	return data, filename, nil
}

// ── System Ops & Diagnostics ──────────────────────────────────────────────────

func (u *adminUsecase) GetSystemHealth(ctx context.Context) (*domain.SystemHealthReport, error) {
	return u.repo.GetSystemHealth(ctx)
}

func (u *adminUsecase) SetMaintenanceMode(ctx context.Context, adminID string, enabled bool, banner, ip string) error {
	if err := u.repo.SetMaintenanceMode(ctx, enabled, banner); err != nil {
		return err
	}

	action := "maintenance_mode_enabled"
	if !enabled {
		action = "maintenance_mode_disabled"
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     action,
		TargetType: "system",
		TargetID:   "maintenance_mode",
		Details:    fmt.Sprintf("Admin set maintenance mode = %t, banner: %s", enabled, banner),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) RetryDeadLetterEvent(ctx context.Context, adminID, eventID, ip string) error {
	if err := u.repo.RetryDeadLetterEvent(ctx, eventID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "outbox_dlq_retried",
		TargetType: "outbox_event",
		TargetID:   eventID,
		Details:    "Admin reset DLQ event to pending for re-execution",
		IPAddress:  ip,
	})
	return nil
}

// ── Moderation Queue ──────────────────────────────────────────────────────────

func (u *adminUsecase) ListFlaggedContent(ctx context.Context, limit, offset int) ([]domain.FlaggedContentItem, int64, error) {
	return u.repo.ListFlaggedContent(ctx, limit, offset)
}

func (u *adminUsecase) ResolveFlaggedContent(ctx context.Context, adminID, contentID, action, ip string) error {
	if action != "clear" && action != "delete" {
		return fmt.Errorf("invalid action %q: must be 'clear' or 'delete'", action)
	}
	if err := u.repo.ResolveFlaggedContent(ctx, contentID, action); err != nil {
		return err
	}
	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "moderation_content_" + action,
		TargetType: "content",
		TargetID:   contentID,
		Details:    fmt.Sprintf("Admin resolved flagged content with action: %s", action),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) ListFlaggedReviews(ctx context.Context, limit, offset int) ([]domain.FlaggedReviewItem, int64, error) {
	return u.repo.ListFlaggedReviews(ctx, limit, offset)
}

func (u *adminUsecase) ResolveFlaggedReview(ctx context.Context, adminID, reviewID, action, ip string) error {
	if action != "clear" && action != "delete" {
		return fmt.Errorf("invalid action %q: must be 'clear' or 'delete'", action)
	}
	if err := u.repo.ResolveFlaggedReview(ctx, reviewID, action); err != nil {
		return err
	}
	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "moderation_review_" + action,
		TargetType: "review",
		TargetID:   reviewID,
		Details:    fmt.Sprintf("Admin resolved flagged review with action: %s", action),
		IPAddress:  ip,
	})
	return nil
}

// ── Dynamic RBAC & Permissions ────────────────────────────────────────────────

func (u *adminUsecase) ListRoles(ctx context.Context) ([]domain.RoleItem, error) {
	return u.repo.ListRoles(ctx)
}

func (u *adminUsecase) CreateRole(ctx context.Context, adminID string, req *domain.CreateRoleRequest, ip string) (*domain.RoleItem, error) {
	if req.Name == "" || req.Slug == "" {
		return nil, fmt.Errorf("role name and slug are required")
	}

	role := &domain.RoleItem{
		Name:        req.Name,
		Slug:        req.Slug,
		Description: req.Description,
		IsSystem:    false,
		Permissions: req.Permissions,
	}

	if err := u.repo.CreateRole(ctx, role); err != nil {
		return nil, err
	}

	// Register in dynamic permission matrix
	perms := make([]middleware.Permission, len(req.Permissions))
	for i, p := range req.Permissions {
		perms[i] = middleware.Permission(p)
	}
	middleware.RegisterDynamicRole(role.Slug, perms)

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "role_created",
		TargetType: "role",
		TargetID:   role.ID,
		Details:    fmt.Sprintf("Admin created custom role '%s' (%s) with %d permissions", req.Name, req.Slug, len(req.Permissions)),
		IPAddress:  ip,
	})
	return role, nil
}

func (u *adminUsecase) GetRole(ctx context.Context, roleID string) (*domain.RoleItem, error) {
	return u.repo.GetRole(ctx, roleID)
}

func (u *adminUsecase) UpdateRole(ctx context.Context, adminID, roleID string, req *domain.UpdateRoleRequest, ip string) (*domain.RoleItem, error) {
	role, err := u.repo.UpdateRole(ctx, roleID, req)
	if err != nil {
		return nil, err
	}

	// Update dynamic matrix
	if req.Permissions != nil {
		perms := make([]middleware.Permission, len(role.Permissions))
		for i, p := range role.Permissions {
			perms[i] = middleware.Permission(p)
		}
		middleware.RegisterDynamicRole(role.Slug, perms)
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "role_updated",
		TargetType: "role",
		TargetID:   role.ID,
		Details:    fmt.Sprintf("Admin updated role '%s' (%s)", role.Name, role.Slug),
		IPAddress:  ip,
	})
	return role, nil
}

func (u *adminUsecase) DeleteRole(ctx context.Context, adminID, roleID, ip string) error {
	role, err := u.repo.GetRole(ctx, roleID)
	if err != nil {
		return err
	}

	if err := u.repo.DeleteRole(ctx, roleID); err != nil {
		return err
	}

	middleware.RemoveDynamicRole(role.Slug)

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "role_deleted",
		TargetType: "role",
		TargetID:   roleID,
		Details:    fmt.Sprintf("Admin deleted custom role '%s' (%s)", role.Name, role.Slug),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) ListAllPermissions(ctx context.Context) ([]domain.PermissionItem, error) {
	return u.repo.ListAllPermissions(ctx)
}

func (u *adminUsecase) AssignRoleToUser(ctx context.Context, adminID, targetUserID string, req *domain.AssignUserRoleRequest, ip string) (*domain.UserRoleItem, error) {
	if req.RoleID == "" {
		return nil, fmt.Errorf("role_id is required")
	}

	item := &domain.UserRoleItem{
		UserID:     targetUserID,
		RoleID:     req.RoleID,
		AssignedBy: adminID,
		ExpiresAt:  req.ExpiresAt,
	}

	if err := u.repo.AssignRoleToUser(ctx, item); err != nil {
		return nil, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_role_assigned",
		TargetType: "user_role",
		TargetID:   targetUserID,
		Details:    fmt.Sprintf("Admin assigned role %s to user %s (expires: %v)", req.RoleID, targetUserID, req.ExpiresAt),
		IPAddress:  ip,
	})
	return item, nil
}

func (u *adminUsecase) RevokeRoleFromUser(ctx context.Context, adminID, targetUserID, roleID, ip string) error {
	if err := u.repo.RevokeRoleFromUser(ctx, targetUserID, roleID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_role_revoked",
		TargetType: "user_role",
		TargetID:   targetUserID,
		Details:    fmt.Sprintf("Admin revoked role %s from user %s", roleID, targetUserID),
		IPAddress:  ip,
	})
	return nil
}

func (u *adminUsecase) GetUserRoles(ctx context.Context, userID string) ([]domain.UserRoleItem, error) {
	return u.repo.GetUserRoles(ctx, userID)
}

// ── User 360° Timeline Implementation ──────────────────────────────────────────

func (u *adminUsecase) GetUserTimeline(ctx context.Context, userID string) (*domain.UserTimelineDTO, error) {
	if userID == "" {
		return nil, fmt.Errorf("user_id is required")
	}
	return u.repo.GetUserTimeline(ctx, userID)
}

// ── Disciplinary Strikes Implementation ──────────────────────────────────────

func (u *adminUsecase) IssueUserStrike(ctx context.Context, adminID, targetUserID string, req *domain.IssueStrikeRequest, ip string) (*domain.UserStrikeItem, error) {
	if req.StrikeLevel < 1 || req.StrikeLevel > 4 {
		return nil, fmt.Errorf("strike_level must be between 1 and 4")
	}
	if req.Reason == "" {
		return nil, fmt.Errorf("reason is required")
	}

	actionTaken := "formal_warning"
	var expiresAt *time.Time
	if req.ExpiresDays > 0 {
		exp := time.Now().UTC().Add(time.Duration(req.ExpiresDays) * 24 * time.Hour)
		expiresAt = &exp
	}

	switch req.StrikeLevel {
	case 1:
		actionTaken = "formal_warning"
	case 2:
		actionTaken = "search_shadowban"
		_ = u.repo.ShadowbanUser(ctx, targetUserID, true)
	case 3:
		actionTaken = "account_suspension"
		_ = u.repo.SetUserActive(ctx, targetUserID, false)
		_ = u.repo.RevokeAllUserSessions(ctx, targetUserID)
	case 4:
		actionTaken = "permanent_ban"
		_ = u.repo.SetUserActive(ctx, targetUserID, false)
		_ = u.repo.ShadowbanUser(ctx, targetUserID, true)
		_ = u.repo.RevokeAllUserSessions(ctx, targetUserID)
	}

	strike := &domain.UserStrikeItem{
		UserID:      targetUserID,
		IssuedBy:    adminID,
		StrikeLevel: req.StrikeLevel,
		Reason:      req.Reason,
		ActionTaken: actionTaken,
		ExpiresAt:   expiresAt,
	}

	if err := u.repo.CreateUserStrike(ctx, strike); err != nil {
		return nil, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_strike_issued",
		TargetType: "user",
		TargetID:   targetUserID,
		Details:    fmt.Sprintf("Issued Level %d strike to user %s (%s): %s", req.StrikeLevel, targetUserID, actionTaken, req.Reason),
		IPAddress:  ip,
	})

	return strike, nil
}

func (u *adminUsecase) ListUserStrikes(ctx context.Context, targetUserID string) ([]domain.UserStrikeItem, error) {
	return u.repo.ListUserStrikes(ctx, targetUserID)
}

func (u *adminUsecase) RevokeUserStrike(ctx context.Context, adminID, strikeID, ip string) error {
	if err := u.repo.RevokeUserStrike(ctx, strikeID); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "user_strike_revoked",
		TargetType: "user_strike",
		TargetID:   strikeID,
		Details:    fmt.Sprintf("Admin revoked/pardoned strike %s", strikeID),
		IPAddress:  ip,
	})
	return nil
}

// ── Promotional Coupons Implementation ───────────────────────────────────────

func (u *adminUsecase) ListCoupons(ctx context.Context, limit, offset int) ([]domain.AdminCouponItem, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	return u.repo.ListCoupons(ctx, limit, offset)
}

func (u *adminUsecase) CreateCoupon(ctx context.Context, adminID string, req *domain.CreateAdminCouponRequest, ip string) (*domain.AdminCouponItem, error) {
	if strings.TrimSpace(req.Code) == "" {
		return nil, fmt.Errorf("coupon code is required")
	}
	if req.DiscountValue <= 0 {
		return nil, fmt.Errorf("discount_value must be positive")
	}

	coupon := &domain.AdminCouponItem{
		Code:          strings.ToUpper(strings.TrimSpace(req.Code)),
		DiscountType:  req.DiscountType,
		DiscountValue: req.DiscountValue,
		MaxUses:       req.MaxUses,
		ExpiresAt:     req.ExpiresAt,
	}
	if coupon.DiscountType == "" {
		coupon.DiscountType = "percentage"
	}

	if err := u.repo.CreateCoupon(ctx, coupon); err != nil {
		return nil, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "coupon_created",
		TargetType: "coupon",
		TargetID:   coupon.ID,
		Details:    fmt.Sprintf("Created coupon %s (%s: %d, max uses: %d)", coupon.Code, coupon.DiscountType, coupon.DiscountValue, coupon.MaxUses),
		IPAddress:  ip,
	})

	return coupon, nil
}

func (u *adminUsecase) UpdateCoupon(ctx context.Context, adminID, id string, req *domain.UpdateAdminCouponRequest, ip string) (*domain.AdminCouponItem, error) {
	coupon, err := u.repo.UpdateCoupon(ctx, id, req)
	if err != nil {
		return nil, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "coupon_updated",
		TargetType: "coupon",
		TargetID:   id,
		Details:    fmt.Sprintf("Updated coupon %s (active: %v)", id, req.IsActive),
		IPAddress:  ip,
	})

	return coupon, nil
}

func (u *adminUsecase) DeleteCoupon(ctx context.Context, adminID, id string, ip string) error {
	if err := u.repo.DeleteCoupon(ctx, id); err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "coupon_deleted",
		TargetType: "coupon",
		TargetID:   id,
		Details:    fmt.Sprintf("Deleted coupon %s", id),
		IPAddress:  ip,
	})
	return nil
}

// ── Outbox & DLQ Management ──────────────────────────────────────────────────

func (u *adminUsecase) ListOutboxEvents(ctx context.Context, status string, limit, offset int) ([]domain.OutboxEventItem, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	return u.repo.ListOutboxEvents(ctx, status, limit, offset)
}

func (u *adminUsecase) PurgeDeadLetterEvents(ctx context.Context, adminID, ip string) (int64, error) {
	count, err := u.repo.PurgeDeadLetterEvents(ctx)
	if err != nil {
		return 0, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "outbox_dlq_purged",
		TargetType: "outbox",
		TargetID:   "dead_letter_queue",
		Details:    fmt.Sprintf("Purged %d poison dead-letter outbox events", count),
		IPAddress:  ip,
	})
	return count, nil
}

// ── Tax Report Generation ────────────────────────────────────────────────────

func (u *adminUsecase) GenerateTaxReport(ctx context.Context, adminID string, year int, ip string) (*domain.TaxReportSummary, error) {
	if year < 2020 || year > 2100 {
		year = time.Now().Year()
	}

	report, err := u.repo.GenerateTaxReport(ctx, year)
	if err != nil {
		return nil, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "tax_report_generated",
		TargetType: "tax_report",
		TargetID:   fmt.Sprintf("%d", year),
		Details:    fmt.Sprintf("Generated annual tax report for %d (%d mentors, gross $%.2f)", year, report.MentorsCount, float64(report.TotalGrossCents)/100.0),
		IPAddress:  ip,
	})

	return report, nil
}

// ── CMS & Dynamic Page Sections ──────────────────────────────────────────────

func (u *adminUsecase) ListPublicPageSections(ctx context.Context, pageKey string) ([]domain.PageSection, error) {
	return u.repo.ListPublicPageSections(ctx, pageKey)
}

func (u *adminUsecase) ListAdminPageSections(ctx context.Context, pageKey string) ([]domain.PageSection, error) {
	return u.repo.ListAdminPageSections(ctx, pageKey)
}

func (u *adminUsecase) UpdatePageSection(ctx context.Context, adminID, pageKey, sectionKey string, req *domain.UpdatePageSectionRequest, ip string) (*domain.PageSection, error) {
	section, err := u.repo.UpdatePageSection(ctx, pageKey, sectionKey, req)
	if err != nil {
		return nil, err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "page_section_updated",
		TargetType: "page_section",
		TargetID:   fmt.Sprintf("%s:%s", pageKey, sectionKey),
		Details:    fmt.Sprintf("Updated CMS section '%s' on page '%s'", sectionKey, pageKey),
		IPAddress:  ip,
	})

	return section, nil
}

func (u *adminUsecase) ResetPageSections(ctx context.Context, adminID, pageKey string, ip string) error {
	err := u.repo.ResetPageSections(ctx, pageKey)
	if err != nil {
		return err
	}

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "page_sections_reset",
		TargetType: "page_section",
		TargetID:   pageKey,
		Details:    fmt.Sprintf("Reset CMS sections for page '%s' to defaults", pageKey),
		IPAddress:  ip,
	})

	return nil
}

func (u *adminUsecase) CreateSubscriptionPlan(ctx context.Context, adminID string, req *domain.CreateSubscriptionPlanRequest, ip string) (*domain.SubscriptionPlanDTO, error) {
	if strings.TrimSpace(req.Name) == "" {
		return nil, errors.New("plan name is required")
	}
	if strings.TrimSpace(req.Slug) == "" {
		return nil, errors.New("plan slug is required")
	}
	if req.AmountCents <= 0 {
		return nil, errors.New("amount must be greater than zero")
	}
	if req.Currency == "" {
		req.Currency = "usd"
	}
	req.Currency = strings.ToLower(req.Currency)

	if req.Interval == "" {
		req.Interval = "month"
	}
	req.Interval = strings.ToLower(req.Interval)
	if req.Interval != "month" && req.Interval != "year" {
		return nil, errors.New("interval must be 'month' or 'year'")
	}
	if req.IntervalCount <= 0 {
		req.IntervalCount = 1
	}

	// 1. Sync with Stripe Product and recurring Price
	stripeRes, err := stripe.CreateSubscriptionProductAndPrice(
		ctx,
		req.Name,
		req.Description,
		req.AmountCents,
		req.Currency,
		req.Interval,
		map[string]string{
			"slug":       req.Slug,
			"created_by": adminID,
			"platform":   "promentor",
		},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to sync with Stripe: %w", err)
	}

	// 2. Persist in database
	m := &models.SubscriptionPlan{
		Name:            req.Name,
		Slug:            req.Slug,
		Description:     req.Description,
		AmountCents:     req.AmountCents,
		Currency:        req.Currency,
		Interval:        req.Interval,
		IntervalCount:   req.IntervalCount,
		StripeProductID: stripeRes.ProductID,
		StripePriceID:   stripeRes.PriceID,
		IsActive:        true,
		Features:        req.Features,
	}

	if err := u.repo.CreateSubscriptionPlan(ctx, m); err != nil {
		return nil, fmt.Errorf("failed to save subscription plan: %w", err)
	}

	// 3. Log audit action
	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "subscription_plan_created",
		TargetType: "subscription_plan",
		TargetID:   m.ID,
		Details:    fmt.Sprintf("Created plan %q (%s) synced to Stripe Product %s / Price %s", m.Name, m.Slug, m.StripeProductID, m.StripePriceID),
		IPAddress:  ip,
	})

	return toSubscriptionPlanDTO(m), nil
}

func (u *adminUsecase) ListSubscriptionPlans(ctx context.Context, activeOnly bool) ([]domain.SubscriptionPlanDTO, error) {
	rows, err := u.repo.ListSubscriptionPlans(ctx, activeOnly)
	if err != nil {
		return nil, err
	}
	dtos := make([]domain.SubscriptionPlanDTO, len(rows))
	for i, r := range rows {
		dtos[i] = *toSubscriptionPlanDTO(&r)
	}
	return dtos, nil
}

func (u *adminUsecase) ToggleSubscriptionPlanStatus(ctx context.Context, adminID, id string, isActive bool, ip string) (*domain.SubscriptionPlanDTO, error) {
	plan, err := u.repo.UpdateSubscriptionPlanStatus(ctx, id, isActive)
	if err != nil {
		return nil, err
	}

	// Sync active state to Stripe
	_ = stripe.UpdateSubscriptionPriceStatus(ctx, plan.StripeProductID, plan.StripePriceID, isActive)

	_ = u.repo.LogAction(ctx, &domain.AuditLogItem{
		ActorID:    adminID,
		Action:     "subscription_plan_status_toggled",
		TargetType: "subscription_plan",
		TargetID:   plan.ID,
		Details:    fmt.Sprintf("Plan %q active state set to %v", plan.Name, isActive),
		IPAddress:  ip,
	})

	return toSubscriptionPlanDTO(plan), nil
}

func toSubscriptionPlanDTO(m *models.SubscriptionPlan) *domain.SubscriptionPlanDTO {
	features := []string(m.Features)
	if features == nil {
		features = []string{}
	}
	return &domain.SubscriptionPlanDTO{
		ID:              m.ID,
		Name:            m.Name,
		Slug:            m.Slug,
		Description:     m.Description,
		AmountCents:     m.AmountCents,
		Currency:        m.Currency,
		Interval:        m.Interval,
		IntervalCount:   m.IntervalCount,
		StripeProductID: m.StripeProductID,
		StripePriceID:   m.StripePriceID,
		IsActive:        m.IsActive,
		Features:        features,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}
