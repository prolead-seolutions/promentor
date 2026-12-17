package usecase

import (
	"context"
	"strings"
	"testing"
	"time"

	"promentor/internal/admin/domain"
	"promentor/pkg/models"
)

type mockAdminRepo struct {
	logs           []domain.AuditLogItem
	users          []domain.AdminUserItem
	stats          domain.PlatformStats
	activeMap      map[string]bool
	approvedMap    map[string]bool
	shadowMap      map[string]bool
	commissionMap  map[string]float64
	badgesMap      map[string][]string
	walletAdjusts  map[string]int64
	maintEnabled   bool
	maintBanner    string
	retriedEvents  []string
	featureFlags   map[string]domain.FeatureFlagItem
	securityPolicy *domain.SecurityPolicyConfig
	arbitratedDisputes map[string]string
	batchPayoutCount int
	broadcastCount   int
	pricingRules     map[string]domain.CategoryPricingRuleItem
	campaigns        []domain.MarketingCampaignItem
	fraudAlerts      map[string]domain.FraudAlertItem
	spotlights       []domain.ScheduledSpotlightItem
	purgedKeys       []string
	backups          []domain.SystemBackupItem
	roles            map[string]domain.RoleItem
	userRoles        map[string][]domain.UserRoleItem
	permissions      []domain.PermissionItem
	strikes          map[string][]domain.UserStrikeItem
	coupons          map[string]domain.AdminCouponItem
	outboxEvents     []domain.OutboxEventItem
}

func newMockAdminRepo() *mockAdminRepo {
	return &mockAdminRepo{
		logs:               make([]domain.AuditLogItem, 0),
		activeMap:          make(map[string]bool),
		approvedMap:        make(map[string]bool),
		shadowMap:          make(map[string]bool),
		commissionMap:      make(map[string]float64),
		badgesMap:          make(map[string][]string),
		walletAdjusts:      make(map[string]int64),
		retriedEvents:      make([]string, 0),
		featureFlags:       make(map[string]domain.FeatureFlagItem),
		arbitratedDisputes: make(map[string]string),
		pricingRules:       make(map[string]domain.CategoryPricingRuleItem),
		campaigns:          make([]domain.MarketingCampaignItem, 0),
		fraudAlerts:        make(map[string]domain.FraudAlertItem),
		spotlights:         make([]domain.ScheduledSpotlightItem, 0),
		purgedKeys:         make([]string, 0),
		backups:            make([]domain.SystemBackupItem, 0),
		roles:              make(map[string]domain.RoleItem),
		userRoles:          make(map[string][]domain.UserRoleItem),
		permissions:        make([]domain.PermissionItem, 0),
		strikes:            make(map[string][]domain.UserStrikeItem),
		coupons:            make(map[string]domain.AdminCouponItem),
		outboxEvents:       make([]domain.OutboxEventItem, 0),
	}
}

func (m *mockAdminRepo) GetPlatformStats(ctx context.Context) (*domain.PlatformStats, error) {
	return &m.stats, nil
}

func (m *mockAdminRepo) ListUsers(ctx context.Context, query, role string, limit, offset int) ([]domain.AdminUserItem, int64, error) {
	return m.users, int64(len(m.users)), nil
}

func (m *mockAdminRepo) SetUserActive(ctx context.Context, userID string, isActive bool) error {
	m.activeMap[userID] = isActive
	return nil
}

func (m *mockAdminRepo) GetUserDetail(ctx context.Context, userID string) (*domain.AdminUserDetail, error) {
	return &domain.AdminUserDetail{ID: userID}, nil
}

func (m *mockAdminRepo) SetUserEmailVerified(ctx context.Context, userID string) (*time.Time, error) {
	now := time.Now().UTC()
	return &now, nil
}

func (m *mockAdminRepo) VerifyMentor(ctx context.Context, mentorID string, isApproved bool) error {
	m.approvedMap[mentorID] = isApproved
	return nil
}

func (m *mockAdminRepo) GetAuditLogs(ctx context.Context, limit, offset int) ([]domain.AuditLogItem, int64, error) {
	return m.logs, int64(len(m.logs)), nil
}

func (m *mockAdminRepo) LogAction(ctx context.Context, log *domain.AuditLogItem) error {
	m.logs = append(m.logs, *log)
	return nil
}

func (m *mockAdminRepo) RevokeAllUserSessions(ctx context.Context, userID string) error {
	return nil
}

func (m *mockAdminRepo) ForcePasswordReset(ctx context.Context, userID string) error {
	return nil
}

func (m *mockAdminRepo) GDPRDataErasure(ctx context.Context, userID string) error {
	m.activeMap[userID] = false
	return nil
}

func (m *mockAdminRepo) ShadowbanUser(ctx context.Context, userID string, shadowban bool) error {
	m.shadowMap[userID] = shadowban
	return nil
}

func (m *mockAdminRepo) UpdateMentorCommissionRate(ctx context.Context, mentorID string, rate float64) error {
	m.commissionMap[mentorID] = rate
	return nil
}

func (m *mockAdminRepo) GetMentorQualityMetrics(ctx context.Context, mentorID string) (*domain.MentorQualityMetrics, error) {
	return &domain.MentorQualityMetrics{
		MentorID:          mentorID,
		AverageRating:     4.8,
		TotalReviews:      25,
		CompletedSessions: 40,
		CancelledSessions: 2,
		CancellationRate:  0.05,
		QualityScore:      95,
	}, nil
}

func (m *mockAdminRepo) AwardMentorBadge(ctx context.Context, mentorID, badgeID string) error {
	m.badgesMap[mentorID] = append(m.badgesMap[mentorID], badgeID)
	return nil
}

func (m *mockAdminRepo) ForceReleaseEscrow(ctx context.Context, sessionID string) error {
	return nil
}

func (m *mockAdminRepo) ForceRefundEscrow(ctx context.Context, sessionID string) error {
	return nil
}

func (m *mockAdminRepo) AdjustUserWallet(ctx context.Context, userID string, amountCents int64, reason string) error {
	m.walletAdjusts[userID] += amountCents
	return nil
}

func (m *mockAdminRepo) GetFinancialOverview(ctx context.Context) (*domain.FinancialOverview, error) {
	return &domain.FinancialOverview{
		TotalGMVCents:          500000,
		TotalPlatformFeesCents: 75000,
		TotalEscrowHeldCents:   25000,
		ActiveSubscriptions:    12,
	}, nil
}

func (m *mockAdminRepo) BatchProcessPayouts(ctx context.Context, payoutIDs []string) (int, error) {
	m.batchPayoutCount = len(payoutIDs)
	return len(payoutIDs), nil
}

func (m *mockAdminRepo) ArbitrateDispute(ctx context.Context, disputeID, resolution, adminNotes string, refundPercent int) error {
	m.arbitratedDisputes[disputeID] = resolution
	return nil
}

func (m *mockAdminRepo) BroadcastAnnouncement(ctx context.Context, targetRole, title, message string, sendEmail bool) (int, error) {
	m.broadcastCount = 42
	return 42, nil
}

func (m *mockAdminRepo) ListFeatureFlags(ctx context.Context) ([]domain.FeatureFlagItem, error) {
	items := make([]domain.FeatureFlagItem, 0, len(m.featureFlags))
	for _, v := range m.featureFlags {
		items = append(items, v)
	}
	return items, nil
}

func (m *mockAdminRepo) SetFeatureFlag(ctx context.Context, key, value string, enabled bool, desc string) error {
	m.featureFlags[key] = domain.FeatureFlagItem{
		Key:         key,
		Value:       value,
		Enabled:     enabled,
		Description: desc,
		UpdatedAt:   time.Now(),
	}
	return nil
}

func (m *mockAdminRepo) GetSecurityPolicy(ctx context.Context) (*domain.SecurityPolicyConfig, error) {
	if m.securityPolicy == nil {
		return &domain.SecurityPolicyConfig{
			EnforceMFAForMentors: false,
			MaxLoginAttempts:     5,
		}, nil
	}
	return m.securityPolicy, nil
}

func (m *mockAdminRepo) UpdateSecurityPolicy(ctx context.Context, cfg *domain.SecurityPolicyConfig) error {
	m.securityPolicy = cfg
	return nil
}

func (m *mockAdminRepo) ExportDataset(ctx context.Context, datasetType string, start, end *time.Time) ([]byte, string, error) {
	return []byte("ID,Email\n1,test@promentor.io\n"), "export_users.csv", nil
}

func (m *mockAdminRepo) GetSystemHealth(ctx context.Context) (*domain.SystemHealthReport, error) {
	return &domain.SystemHealthReport{
		Status:          "healthy",
		DatabasePingMs:  2,
		MaintenanceMode: m.maintEnabled,
		CheckedAt:       time.Now(),
	}, nil
}

func (m *mockAdminRepo) SetMaintenanceMode(ctx context.Context, enabled bool, banner string) error {
	m.maintEnabled = enabled
	m.maintBanner = banner
	return nil
}

func (m *mockAdminRepo) RetryDeadLetterEvent(ctx context.Context, eventID string) error {
	m.retriedEvents = append(m.retriedEvents, eventID)
	return nil
}

func (m *mockAdminRepo) ListFlaggedContent(ctx context.Context, limit, offset int) ([]domain.FlaggedContentItem, int64, error) {
	return nil, 0, nil
}

func (m *mockAdminRepo) ResolveFlaggedContent(ctx context.Context, contentID, action string) error {
	return nil
}

func (m *mockAdminRepo) ListFlaggedReviews(ctx context.Context, limit, offset int) ([]domain.FlaggedReviewItem, int64, error) {
	return nil, 0, nil
}

func (m *mockAdminRepo) ResolveFlaggedReview(ctx context.Context, reviewID, action string) error {
	return nil
}

func (m *mockAdminRepo) ListCategoryPricingRules(ctx context.Context) ([]domain.CategoryPricingRuleItem, error) {
	rules := make([]domain.CategoryPricingRuleItem, 0, len(m.pricingRules))
	for _, r := range m.pricingRules {
		rules = append(rules, r)
	}
	return rules, nil
}

func (m *mockAdminRepo) SaveCategoryPricingRule(ctx context.Context, rule *domain.CategoryPricingRuleItem) error {
	m.pricingRules[rule.Category] = *rule
	return nil
}

func (m *mockAdminRepo) DeleteCategoryPricingRule(ctx context.Context, id string) error {
	delete(m.pricingRules, id)
	return nil
}

func (m *mockAdminRepo) CreateMarketingCampaign(ctx context.Context, camp *domain.MarketingCampaignItem) error {
	m.campaigns = append(m.campaigns, *camp)
	return nil
}

func (m *mockAdminRepo) ListMarketingCampaigns(ctx context.Context, limit, offset int) ([]domain.MarketingCampaignItem, int64, error) {
	return m.campaigns, int64(len(m.campaigns)), nil
}

func (m *mockAdminRepo) ListFraudAlerts(ctx context.Context, limit, offset int) ([]domain.FraudAlertItem, int64, error) {
	items := make([]domain.FraudAlertItem, 0, len(m.fraudAlerts))
	for _, a := range m.fraudAlerts {
		items = append(items, a)
	}
	return items, int64(len(items)), nil
}

func (m *mockAdminRepo) DismissFraudAlert(ctx context.Context, alertID string) error {
	delete(m.fraudAlerts, alertID)
	return nil
}

func (m *mockAdminRepo) ListPublicPageSections(ctx context.Context, pageKey string) ([]domain.PageSection, error) {
	return []domain.PageSection{{PageKey: pageKey, SectionKey: "hero", Title: "Test Title"}}, nil
}

func (m *mockAdminRepo) ListAdminPageSections(ctx context.Context, pageKey string) ([]domain.PageSection, error) {
	return []domain.PageSection{{PageKey: pageKey, SectionKey: "hero", Title: "Test Title"}}, nil
}

func (m *mockAdminRepo) UpdatePageSection(ctx context.Context, pageKey, sectionKey string, req *domain.UpdatePageSectionRequest) (*domain.PageSection, error) {
	title := "Updated"
	if req.Title != nil {
		title = *req.Title
	}
	return &domain.PageSection{PageKey: pageKey, SectionKey: sectionKey, Title: title}, nil
}

func (m *mockAdminRepo) ResetPageSections(ctx context.Context, pageKey string) error {
	return nil
}

func (m *mockAdminRepo) ScheduleSpotlightMentor(ctx context.Context, spot *domain.ScheduledSpotlightItem) error {
	m.spotlights = append(m.spotlights, *spot)
	return nil
}

func (m *mockAdminRepo) ListScheduledSpotlights(ctx context.Context) ([]domain.ScheduledSpotlightItem, error) {
	return m.spotlights, nil
}

func (m *mockAdminRepo) PurgeCacheKey(ctx context.Context, cacheKey string) error {
	m.purgedKeys = append(m.purgedKeys, cacheKey)
	return nil
}

func (m *mockAdminRepo) TriggerSystemBackup(ctx context.Context, adminID, snapshotType string) (*domain.SystemBackupItem, error) {
	b := domain.SystemBackupItem{
		ID:           "backup-1",
		SnapshotType: snapshotType,
		SizeMB:       128.5,
		Status:       "completed",
		Location:     "s3://backups/snapshot.tar.gz",
		CreatedBy:    adminID,
		CreatedAt:    time.Now(),
	}
	m.backups = append(m.backups, b)
	return &b, nil
}

func (m *mockAdminRepo) ListSystemBackups(ctx context.Context, limit, offset int) ([]domain.SystemBackupItem, int64, error) {
	return m.backups, int64(len(m.backups)), nil
}

func (m *mockAdminRepo) GetUserTimeline(ctx context.Context, userID string) (*domain.UserTimelineDTO, error) {
	return &domain.UserTimelineDTO{
		User: domain.AdminUserItem{
			ID:    userID,
			Email: "target@promentor.io",
			Role:  "mentee",
		},
		Strikes:       m.strikes[userID],
		Events:        []domain.TimelineEventItem{{Type: "account_created", Title: "Registered", Timestamp: time.Now()}},
		TotalSessions: 5,
		TotalPayments: 15000,
	}, nil
}

func (m *mockAdminRepo) CreateUserStrike(ctx context.Context, strike *domain.UserStrikeItem) error {
	strike.ID = "strike-1"
	strike.CreatedAt = time.Now()
	m.strikes[strike.UserID] = append(m.strikes[strike.UserID], *strike)
	return nil
}

func (m *mockAdminRepo) ListUserStrikes(ctx context.Context, userID string) ([]domain.UserStrikeItem, error) {
	return m.strikes[userID], nil
}

func (m *mockAdminRepo) RevokeUserStrike(ctx context.Context, strikeID string) error {
	for u, list := range m.strikes {
		for i, s := range list {
			if s.ID == strikeID {
				m.strikes[u][i].IsActive = false
			}
		}
	}
	return nil
}

func (m *mockAdminRepo) ListCoupons(ctx context.Context, limit, offset int) ([]domain.AdminCouponItem, int64, error) {
	list := make([]domain.AdminCouponItem, 0, len(m.coupons))
	for _, c := range m.coupons {
		list = append(list, c)
	}
	return list, int64(len(list)), nil
}

func (m *mockAdminRepo) CreateCoupon(ctx context.Context, coupon *domain.AdminCouponItem) error {
	coupon.ID = "coupon-" + coupon.Code
	coupon.CreatedAt = time.Now()
	m.coupons[coupon.ID] = *coupon
	return nil
}

func (m *mockAdminRepo) GetCouponByID(ctx context.Context, id string) (*domain.AdminCouponItem, error) {
	c, ok := m.coupons[id]
	if !ok {
		return nil, nil
	}
	return &c, nil
}

func (m *mockAdminRepo) UpdateCoupon(ctx context.Context, id string, req *domain.UpdateAdminCouponRequest) (*domain.AdminCouponItem, error) {
	c := m.coupons[id]
	c.DiscountType = req.DiscountType
	c.DiscountValue = req.DiscountValue
	c.MaxUses = req.MaxUses
	c.IsActive = req.IsActive
	m.coupons[id] = c
	return &c, nil
}

func (m *mockAdminRepo) DeleteCoupon(ctx context.Context, id string) error {
	delete(m.coupons, id)
	return nil
}

func (m *mockAdminRepo) ListOutboxEvents(ctx context.Context, status string, limit, offset int) ([]domain.OutboxEventItem, int64, error) {
	return m.outboxEvents, int64(len(m.outboxEvents)), nil
}

func (m *mockAdminRepo) PurgeDeadLetterEvents(ctx context.Context) (int64, error) {
	count := int64(len(m.outboxEvents))
	m.outboxEvents = make([]domain.OutboxEventItem, 0)
	return count, nil
}

func (m *mockAdminRepo) GenerateTaxReport(ctx context.Context, year int) (*domain.TaxReportSummary, error) {
	return &domain.TaxReportSummary{
		TaxYear:           year,
		TotalGrossCents:   500000,
		TotalNetPayouts:   425000,
		TotalPlatformFees: 75000,
		MentorsCount:      12,
		Mentors: []domain.MentorTaxSummaryItem{
			{
				MentorID:         "mentor-tax-1",
				MentorEmail:      "top@promentor.io",
				MentorName:       "Top Mentor",
				Country:          "US",
				GrossVolumeCents: 150000,
				NetPayoutCents:   127500,
				Form1099Required: true,
			},
		},
		GeneratedAt: time.Now(),
	}, nil
}

func TestAdminUsecase_Governance(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "admin-1"
	targetUser := "user-123"

	// Impersonate
	token, err := uc.ImpersonateUser(ctx, adminID, targetUser, "127.0.0.1")
	if err != nil || token == "" {
		t.Fatalf("expected valid token, got err=%v", err)
	}

	// Revoke sessions
	if err := uc.RevokeAllUserSessions(ctx, adminID, targetUser, "127.0.0.1"); err != nil {
		t.Fatalf("RevokeAllUserSessions failed: %v", err)
	}

	// Force password reset
	if err := uc.ForcePasswordReset(ctx, adminID, targetUser, "127.0.0.1"); err != nil {
		t.Fatalf("ForcePasswordReset failed: %v", err)
	}

	// Shadowban
	if err := uc.ShadowbanUser(ctx, adminID, targetUser, true, "127.0.0.1"); err != nil {
		t.Fatalf("ShadowbanUser failed: %v", err)
	}
	if !repo.shadowMap[targetUser] {
		t.Fatalf("expected user to be shadowbanned")
	}

	// GDPR Erasure
	if err := uc.GDPRDataErasure(ctx, adminID, targetUser, "127.0.0.1"); err != nil {
		t.Fatalf("GDPRDataErasure failed: %v", err)
	}

	// Check audit log count
	if len(repo.logs) != 5 {
		t.Fatalf("expected 5 audit log entries, got %d", len(repo.logs))
	}
}

func TestAdminUsecase_MentorQAAndFinance(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "admin-1"
	mentorID := "mentor-456"

	// Commission rate override: invalid rate
	err := uc.UpdateMentorCommissionRate(ctx, adminID, mentorID, 1.50, "127.0.0.1")
	if err == nil {
		t.Fatalf("expected error for commission rate > 1.0")
	}

	// Commission rate override: valid rate
	err = uc.UpdateMentorCommissionRate(ctx, adminID, mentorID, 0.08, "127.0.0.1")
	if err != nil {
		t.Fatalf("UpdateMentorCommissionRate failed: %v", err)
	}
	if repo.commissionMap[mentorID] != 0.08 {
		t.Fatalf("expected 0.08, got %f", repo.commissionMap[mentorID])
	}

	// Quality metrics
	metrics, err := uc.GetMentorQualityMetrics(ctx, mentorID)
	if err != nil || metrics.QualityScore != 95 {
		t.Fatalf("expected quality score 95, got %v (err: %v)", metrics, err)
	}

	// Award badge
	if err := uc.AwardMentorBadge(ctx, adminID, mentorID, "top-mentor-2026", "127.0.0.1"); err != nil {
		t.Fatalf("AwardMentorBadge failed: %v", err)
	}

	// Escrow force release & refund
	if err := uc.ForceReleaseEscrow(ctx, adminID, "sess-1", "session verified complete", "127.0.0.1"); err != nil {
		t.Fatalf("ForceReleaseEscrow failed: %v", err)
	}
	if err := uc.ForceRefundEscrow(ctx, adminID, "sess-2", "mentor no-show", "127.0.0.1"); err != nil {
		t.Fatalf("ForceRefundEscrow failed: %v", err)
	}

	// Wallet adjustments: missing reason should fail
	err = uc.AdjustUserWallet(ctx, adminID, mentorID, 5000, "", "127.0.0.1")
	if err == nil {
		t.Fatalf("expected error on empty adjustment reason")
	}

	// Wallet adjustments: valid
	err = uc.AdjustUserWallet(ctx, adminID, mentorID, 5000, "Goodwill promo credit", "127.0.0.1")
	if err != nil {
		t.Fatalf("AdjustUserWallet failed: %v", err)
	}
	if repo.walletAdjusts[mentorID] != 5000 {
		t.Fatalf("expected wallet adjustment 5000, got %d", repo.walletAdjusts[mentorID])
	}

	// Maintenance mode
	if err := uc.SetMaintenanceMode(ctx, adminID, true, "Upgrading database", "127.0.0.1"); err != nil {
		t.Fatalf("SetMaintenanceMode failed: %v", err)
	}
	if !repo.maintEnabled {
		t.Fatalf("expected maintenance mode enabled")
	}

	// Retry DLQ event
	if err := uc.RetryDeadLetterEvent(ctx, adminID, "event-99", "127.0.0.1"); err != nil {
		t.Fatalf("RetryDeadLetterEvent failed: %v", err)
	}
	if len(repo.retriedEvents) != 1 || repo.retriedEvents[0] != "event-99" {
		t.Fatalf("expected event-99 to be retried")
	}
}

func TestAdminUsecase_EnterpriseOperations(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "admin-1"

	// 1. Batch payouts
	payoutIDs := []string{"pay-1", "pay-2", "pay-3"}
	count, err := uc.BatchProcessPayouts(ctx, adminID, payoutIDs, "127.0.0.1")
	if err != nil || count != 3 {
		t.Fatalf("expected 3 batch payouts processed, got %d (err: %v)", count, err)
	}

	// 2. Dispute arbitration
	err = uc.ArbitrateDispute(ctx, adminID, "disp-1", "refund_mentee", "mentor cancelled last minute", 100, "127.0.0.1")
	if err != nil || repo.arbitratedDisputes["disp-1"] != "refund_mentee" {
		t.Fatalf("expected dispute arbitrated as refund_mentee, got %v (err: %v)", repo.arbitratedDisputes["disp-1"], err)
	}

	// Invalid dispute resolution
	err = uc.ArbitrateDispute(ctx, adminID, "disp-2", "invalid_choice", "", 0, "127.0.0.1")
	if err == nil {
		t.Fatalf("expected error on invalid dispute resolution")
	}

	// 3. Broadcast announcement
	notified, err := uc.BroadcastAnnouncement(ctx, adminID, "all", "Platform Maintenance", "Scheduled maintenance tonight", true, "127.0.0.1")
	if err != nil || notified != 42 {
		t.Fatalf("expected 42 users notified, got %d (err: %v)", notified, err)
	}

	// Empty title or message
	_, err = uc.BroadcastAnnouncement(ctx, adminID, "all", "", "", false, "127.0.0.1")
	if err == nil {
		t.Fatalf("expected error on empty broadcast title/message")
	}

	// 4. Feature flags
	err = uc.SetFeatureFlag(ctx, adminID, "ai_search", "true", true, "Enable local vector search", "127.0.0.1")
	if err != nil {
		t.Fatalf("SetFeatureFlag failed: %v", err)
	}
	flags, err := uc.ListFeatureFlags(ctx)
	if err != nil || len(flags) != 1 || !flags[0].Enabled {
		t.Fatalf("expected 1 enabled feature flag, got %v", flags)
	}

	// 5. Security policy
	secCfg := &domain.SecurityPolicyConfig{
		EnforceMFAForMentors: true,
		AllowedAdminCIDRs:    []string{"10.0.0.0/8"},
		MaxLoginAttempts:     3,
		SessionTimeoutMins:   60,
	}
	err = uc.UpdateSecurityPolicy(ctx, adminID, secCfg, "127.0.0.1")
	if err != nil {
		t.Fatalf("UpdateSecurityPolicy failed: %v", err)
	}
	gotPolicy, err := uc.GetSecurityPolicy(ctx)
	if err != nil || !gotPolicy.EnforceMFAForMentors || gotPolicy.MaxLoginAttempts != 3 {
		t.Fatalf("expected updated security policy, got %v", gotPolicy)
	}

	// 6. Dataset export
	data, filename, err := uc.ExportDataset(ctx, adminID, "users", nil, nil, "127.0.0.1")
	if err != nil || !strings.Contains(filename, "users") || len(data) == 0 {
		t.Fatalf("expected valid exported users dataset, got data=%s filename=%s err=%v", string(data), filename, err)
	}
}

func TestAdminUsecase_NextGenFeatures(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "admin-1"
	ip := "127.0.0.1"

	// 1. Pricing Rules
	err := uc.SaveCategoryPricingRule(ctx, adminID, &domain.SaveCategoryPricingRuleRequest{
		Category:           "Engineering",
		PlatformFeePercent: 12.5,
		MinHourlyRateCents: 5000,
		MaxHourlyRateCents: 50000,
		IsActive:           true,
	}, ip)
	if err != nil {
		t.Fatalf("SaveCategoryPricingRule failed: %v", err)
	}

	rules, err := uc.ListCategoryPricingRules(ctx)
	if err != nil || len(rules) != 1 || rules[0].PlatformFeePercent != 12.5 {
		t.Fatalf("expected 1 pricing rule with 12.5%% fee, got %v", rules)
	}

	err = uc.DeleteCategoryPricingRule(ctx, adminID, "Engineering", ip)
	if err != nil {
		t.Fatalf("DeleteCategoryPricingRule failed: %v", err)
	}

	// 2. Marketing Campaigns
	err = uc.CreateMarketingCampaign(ctx, adminID, &domain.CreateMarketingCampaignRequest{
		Name:           "Spring Mentorship Sprint",
		TargetAudience: "mentees",
		Subject:        "Boost your career this spring",
		Body:           "Book a session today and get 15% off!",
		Channel:        "email",
	}, ip)
	if err != nil {
		t.Fatalf("CreateMarketingCampaign failed: %v", err)
	}

	campaigns, totalC, err := uc.ListMarketingCampaigns(ctx, 10, 0)
	if err != nil || totalC != 1 || len(campaigns) != 1 {
		t.Fatalf("expected 1 marketing campaign, got total=%d len=%d", totalC, len(campaigns))
	}

	// 3. Fraud Alerts
	repo.fraudAlerts["alert-99"] = domain.FraudAlertItem{
		ID:        "alert-99",
		UserID:    "user-suspect",
		RiskScore: 88,
		Reason:    "high velocity failed payments",
		Status:    "open",
	}

	alerts, totalA, err := uc.ListFraudAlerts(ctx, 10, 0)
	if err != nil || totalA != 1 || len(alerts) != 1 {
		t.Fatalf("expected 1 fraud alert, got total=%d len=%d", totalA, len(alerts))
	}

	err = uc.DismissFraudAlert(ctx, adminID, "alert-99", ip)
	if err != nil {
		t.Fatalf("DismissFraudAlert failed: %v", err)
	}

	// 4. Spotlight Mentor
	err = uc.ScheduleSpotlightMentor(ctx, adminID, &domain.ScheduleSpotlightRequest{
		MentorID: "mentor-star-1",
		Category: "Engineering",
		Rank:     1,
	}, ip)
	if err != nil {
		t.Fatalf("ScheduleSpotlightMentor failed: %v", err)
	}

	spots, err := uc.ListScheduledSpotlights(ctx)
	if err != nil || len(spots) != 1 || spots[0].MentorID != "mentor-star-1" {
		t.Fatalf("expected 1 spotlight item, got %v", spots)
	}

	// 5. System Cache Purge & Backups
	err = uc.PurgeCacheKey(ctx, adminID, "mentor_search", ip)
	if err != nil {
		t.Fatalf("PurgeCacheKey failed: %v", err)
	}
	if len(repo.purgedKeys) != 1 || repo.purgedKeys[0] != "mentor_search" {
		t.Fatalf("expected purged key 'mentor_search', got %v", repo.purgedKeys)
	}

	backup, err := uc.TriggerSystemBackup(ctx, adminID, "database", ip)
	if err != nil || backup == nil || backup.Status != "completed" {
		t.Fatalf("expected successful backup item, got %v (err: %v)", backup, err)
	}

	backups, totalB, err := uc.ListSystemBackups(ctx, 10, 0)
	if err != nil || totalB != 1 || len(backups) != 1 {
		t.Fatalf("expected 1 backup record, got total=%d len=%d", totalB, len(backups))
	}
}

// ── Mock RBAC methods ─────────────────────────────────────────────────────────

func (m *mockAdminRepo) ListRoles(ctx context.Context) ([]domain.RoleItem, error) {
	items := make([]domain.RoleItem, 0, len(m.roles))
	for _, r := range m.roles {
		items = append(items, r)
	}
	return items, nil
}

func (m *mockAdminRepo) CreateRole(ctx context.Context, role *domain.RoleItem) error {
	role.ID = "role-" + role.Slug
	m.roles[role.ID] = *role
	return nil
}

func (m *mockAdminRepo) GetRole(ctx context.Context, roleID string) (*domain.RoleItem, error) {
	for _, r := range m.roles {
		if r.ID == roleID || r.Slug == roleID {
			return &r, nil
		}
	}
	return nil, nil
}

func (m *mockAdminRepo) UpdateRole(ctx context.Context, roleID string, req *domain.UpdateRoleRequest) (*domain.RoleItem, error) {
	for k, r := range m.roles {
		if r.ID == roleID || r.Slug == roleID {
			if req.Name != "" {
				r.Name = req.Name
			}
			if req.Description != "" {
				r.Description = req.Description
			}
			if req.Permissions != nil {
				r.Permissions = req.Permissions
			}
			m.roles[k] = r
			return &r, nil
		}
	}
	return nil, nil
}

func (m *mockAdminRepo) DeleteRole(ctx context.Context, roleID string) error {
	delete(m.roles, roleID)
	return nil
}

func (m *mockAdminRepo) ListAllPermissions(ctx context.Context) ([]domain.PermissionItem, error) {
	return m.permissions, nil
}

func (m *mockAdminRepo) AssignRoleToUser(ctx context.Context, userRole *domain.UserRoleItem) error {
	userRole.ID = "ur-1"
	m.userRoles[userRole.UserID] = append(m.userRoles[userRole.UserID], *userRole)
	return nil
}

func (m *mockAdminRepo) RevokeRoleFromUser(ctx context.Context, userID, roleID string) error {
	list := m.userRoles[userID]
	updated := make([]domain.UserRoleItem, 0)
	for _, ur := range list {
		if ur.RoleID != roleID {
			updated = append(updated, ur)
		}
	}
	m.userRoles[userID] = updated
	return nil
}

func (m *mockAdminRepo) GetUserRoles(ctx context.Context, userID string) ([]domain.UserRoleItem, error) {
	return m.userRoles[userID], nil
}

func (m *mockAdminRepo) CreateSubscriptionPlan(ctx context.Context, plan *models.SubscriptionPlan) error {
	return nil
}

func (m *mockAdminRepo) ListSubscriptionPlans(ctx context.Context, activeOnly bool) ([]models.SubscriptionPlan, error) {
	return []models.SubscriptionPlan{
		{
			ID:              "plan_1",
			Name:            "Pro Monthly",
			Slug:            "pro-monthly",
			AmountCents:     4900,
			Currency:        "usd",
			Interval:        "month",
			IntervalCount:   1,
			StripeProductID: "prod_sim_123",
			StripePriceID:   "price_sim_456",
			IsActive:        true,
			Features:        []string{"Feature 1", "Feature 2"},
		},
	}, nil
}

func (m *mockAdminRepo) UpdateSubscriptionPlanStatus(ctx context.Context, id string, isActive bool) (*models.SubscriptionPlan, error) {
	return &models.SubscriptionPlan{
		ID:              id,
		Name:            "Pro Monthly",
		Slug:            "pro-monthly",
		AmountCents:     4900,
		Currency:        "usd",
		Interval:        "month",
		IntervalCount:   1,
		StripeProductID: "prod_sim_123",
		StripePriceID:   "price_sim_456",
		IsActive:        isActive,
	}, nil
}

func TestAdminUsecase_RBAC(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "superadmin-1"
	ip := "127.0.0.1"

	// 1. Create custom role
	role, err := uc.CreateRole(ctx, adminID, &domain.CreateRoleRequest{
		Name:        "Billing Specialist",
		Slug:        "billing_specialist",
		Description: "Handles payouts and invoices",
		Permissions: []string{"payments:view_earnings", "payments:request_payout"},
	}, ip)
	if err != nil || role == nil || role.Slug != "billing_specialist" {
		t.Fatalf("CreateRole failed: %v", err)
	}

	// 2. List roles
	roles, err := uc.ListRoles(ctx)
	if err != nil || len(roles) != 1 {
		t.Fatalf("expected 1 role, got %d (err: %v)", len(roles), err)
	}

	// 3. Update role
	updated, err := uc.UpdateRole(ctx, adminID, role.ID, &domain.UpdateRoleRequest{
		Name: "Senior Billing Specialist",
	}, ip)
	if err != nil || updated.Name != "Senior Billing Specialist" {
		t.Fatalf("UpdateRole failed: %v", err)
	}

	// 4. Assign role to user
	ur, err := uc.AssignRoleToUser(ctx, adminID, "user-finance-1", &domain.AssignUserRoleRequest{
		RoleID: role.ID,
	}, ip)
	if err != nil || ur == nil || ur.UserID != "user-finance-1" {
		t.Fatalf("AssignRoleToUser failed: %v", err)
	}

	// 5. Get user roles
	userRoles, err := uc.GetUserRoles(ctx, "user-finance-1")
	if err != nil || len(userRoles) != 1 {
		t.Fatalf("expected 1 user role, got %d", len(userRoles))
	}

	// 6. Revoke role
	err = uc.RevokeRoleFromUser(ctx, adminID, "user-finance-1", role.ID, ip)
	if err != nil {
		t.Fatalf("RevokeRoleFromUser failed: %v", err)
	}

	// 7. Delete role
	err = uc.DeleteRole(ctx, adminID, role.ID, ip)
	if err != nil {
		t.Fatalf("DeleteRole failed: %v", err)
	}
}

func TestAdminUsecase_TimelineAndStrikes(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "admin-master"
	targetUserID := "user-bad-actor"
	ip := "192.168.1.100"

	// 1. Issue Level 1 Strike
	strike1, err := uc.IssueUserStrike(ctx, adminID, targetUserID, &domain.IssueStrikeRequest{
		StrikeLevel: 1,
		Reason:      "First unexcused session no-show",
		ExpiresDays: 30,
	}, ip)
	if err != nil || strike1.ActionTaken != "formal_warning" {
		t.Fatalf("IssueUserStrike level 1 failed: %v", err)
	}

	// 2. Issue Level 2 Strike (Escalates to shadowban)
	strike2, err := uc.IssueUserStrike(ctx, adminID, targetUserID, &domain.IssueStrikeRequest{
		StrikeLevel: 2,
		Reason:      "Second no-show and inappropriate review comment",
		ExpiresDays: 14,
	}, ip)
	if err != nil || strike2.ActionTaken != "search_shadowban" {
		t.Fatalf("IssueUserStrike level 2 failed: %v", err)
	}
	if !repo.shadowMap[targetUserID] {
		t.Fatal("expected user to be shadowbanned after level 2 strike")
	}

	// 3. Issue Level 3 Strike (Escalates to account suspension)
	strike3, err := uc.IssueUserStrike(ctx, adminID, targetUserID, &domain.IssueStrikeRequest{
		StrikeLevel: 3,
		Reason:      "Severe violation of code of conduct",
		ExpiresDays: 14,
	}, ip)
	if err != nil || strike3.ActionTaken != "account_suspension" {
		t.Fatalf("IssueUserStrike level 3 failed: %v", err)
	}
	if repo.activeMap[targetUserID] {
		t.Fatal("expected user to be suspended/inactive after level 3 strike")
	}

	// 4. List strikes
	strikes, err := uc.ListUserStrikes(ctx, targetUserID)
	if err != nil || len(strikes) != 3 {
		t.Fatalf("expected 3 strikes, got %d", len(strikes))
	}

	// 5. Revoke strike
	err = uc.RevokeUserStrike(ctx, adminID, "strike-1", ip)
	if err != nil {
		t.Fatalf("RevokeUserStrike failed: %v", err)
	}

	// 6. Get User 360 Timeline
	timeline, err := uc.GetUserTimeline(ctx, targetUserID)
	if err != nil || timeline == nil || timeline.User.ID != targetUserID {
		t.Fatalf("GetUserTimeline failed: %v", err)
	}
	if len(timeline.Events) == 0 {
		t.Fatal("expected events in user timeline")
	}
}

func TestAdminUsecase_CouponsAndOutbox(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "admin-growth"
	ip := "127.0.0.1"

	// 1. Create coupon
	c, err := uc.CreateCoupon(ctx, adminID, &domain.CreateAdminCouponRequest{
		Code:          "SUMMER25",
		DiscountType:  "percentage",
		DiscountValue: 25,
		MaxUses:       100,
	}, ip)
	if err != nil || c.Code != "SUMMER25" {
		t.Fatalf("CreateCoupon failed: %v", err)
	}

	// 2. List coupons
	list, total, err := uc.ListCoupons(ctx, 10, 0)
	if err != nil || total != 1 || len(list) != 1 {
		t.Fatalf("ListCoupons failed: total=%d, count=%d", total, len(list))
	}

	// 3. Update coupon
	updated, err := uc.UpdateCoupon(ctx, adminID, c.ID, &domain.UpdateAdminCouponRequest{
		DiscountType:  "percentage",
		DiscountValue: 30,
		MaxUses:       200,
		IsActive:      true,
	}, ip)
	if err != nil || updated.DiscountValue != 30 {
		t.Fatalf("UpdateCoupon failed: %v", err)
	}

	// 4. Delete coupon
	err = uc.DeleteCoupon(ctx, adminID, c.ID, ip)
	if err != nil {
		t.Fatalf("DeleteCoupon failed: %v", err)
	}

	// 5. Outbox DLQ inspection and purge
	repo.outboxEvents = append(repo.outboxEvents, domain.OutboxEventItem{
		ID:        "evt-1",
		EventType: "webhook_delivery",
		Status:    "dead_letter",
	})
	events, totalEvents, err := uc.ListOutboxEvents(ctx, "dead_letter", 10, 0)
	if err != nil || totalEvents != 1 || len(events) != 1 {
		t.Fatalf("ListOutboxEvents failed: total=%d, count=%d", totalEvents, len(events))
	}

	purged, err := uc.PurgeDeadLetterEvents(ctx, adminID, ip)
	if err != nil || purged != 1 {
		t.Fatalf("PurgeDeadLetterEvents failed: purged=%d (err: %v)", purged, err)
	}
}

func TestAdminUsecase_TaxReport(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "admin-finance"
	ip := "127.0.0.1"

	report, err := uc.GenerateTaxReport(ctx, adminID, 2026, ip)
	if err != nil || report == nil {
		t.Fatalf("GenerateTaxReport failed: %v", err)
	}
	if report.TaxYear != 2026 || report.MentorsCount != 12 {
		t.Fatalf("unexpected tax report summary: year=%d, count=%d", report.TaxYear, report.MentorsCount)
	}
	if len(report.Mentors) == 0 || !report.Mentors[0].Form1099Required {
		t.Fatal("expected 1099 eligible mentor in tax report")
	}
}

func TestAdminUsecase_SubscriptionPlans(t *testing.T) {
	repo := newMockAdminRepo()
	uc := NewAdminUsecase(repo)
	ctx := context.Background()
	adminID := "admin-finance"
	ip := "127.0.0.1"

	// 1. Create plan
	plan, err := uc.CreateSubscriptionPlan(ctx, adminID, &domain.CreateSubscriptionPlanRequest{
		Name:          "Pro Mentor Plus",
		Slug:          "pro-mentor-plus",
		Description:   "Unlimited 1-on-1 sessions & AI analytics",
		AmountCents:   4900,
		Currency:      "usd",
		Interval:      "month",
		IntervalCount: 1,
		Features:      []string{"Unlimited bookings", "AI insights"},
	}, ip)
	if err != nil {
		t.Fatalf("CreateSubscriptionPlan failed: %v", err)
	}
	if plan.StripeProductID == "" || plan.StripePriceID == "" {
		t.Fatalf("expected Stripe product and price ID to be generated: %+v", plan)
	}

	// 2. List plans
	plans, err := uc.ListSubscriptionPlans(ctx, false)
	if err != nil {
		t.Fatalf("ListSubscriptionPlans failed: %v", err)
	}
	if len(plans) == 0 {
		t.Fatalf("expected non-empty subscription plans list")
	}

	// 3. Toggle status
	updated, err := uc.ToggleSubscriptionPlanStatus(ctx, adminID, "plan_1", false, ip)
	if err != nil {
		t.Fatalf("ToggleSubscriptionPlanStatus failed: %v", err)
	}
	if updated.IsActive {
		t.Fatalf("expected plan to be toggled to inactive")
	}
}



