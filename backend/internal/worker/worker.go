package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"promentor/pkg/cache"
	"promentor/pkg/email"
	"promentor/pkg/logger"
	"promentor/pkg/models"
	"promentor/pkg/stripe"

	"go.uber.org/zap"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// BackgroundWorker runs periodic background tasks.
type BackgroundWorker struct {
	db     *gorm.DB
	mailer email.Mailer
}

func NewBackgroundWorker(db *gorm.DB, mailer email.Mailer) *BackgroundWorker {
	// Worker queries run periodically in the background. Use Warn log level
	// so routine empty polling (e.g. outbox, reminders) doesn't flood server logs.
	workerDB := db.Session(&gorm.Session{
		Logger: db.Logger.LogMode(gormlogger.Warn),
	})
	return &BackgroundWorker{
		db:     workerDB,
		mailer: mailer,
	}
}

// Start begins the background worker loop until the context is cancelled.
// Each task runs on its own independent ticker to avoid unnecessary load.
func (w *BackgroundWorker) Start(ctx context.Context) {
	logger.Log.Info("Starting ProMentor background worker...")

	// Fix #7: per-task tickers instead of a single 1-minute ticker for all.
	escrowTicker      := time.NewTicker(5 * time.Minute)
	reminderTicker    := time.NewTicker(5 * time.Minute)
	transcriptTicker  := time.NewTicker(5 * time.Minute)
	abandonmentTicker := time.NewTicker(15 * time.Minute)
	milestoneTicker   := time.NewTicker(30 * time.Minute)
	tokenTicker       := time.NewTicker(60 * time.Minute)
	outboxTicker      := time.NewTicker(15 * time.Second)
	retentionTicker   := time.NewTicker(24 * time.Hour)
	streakTicker      := time.NewTicker(6 * time.Hour)
	stipendTicker     := time.NewTicker(12 * time.Hour)
	cacheWarmTicker   := time.NewTicker(2 * time.Minute)

	defer escrowTicker.Stop()
	defer reminderTicker.Stop()
	defer transcriptTicker.Stop()
	defer abandonmentTicker.Stop()
	defer milestoneTicker.Stop()
	defer tokenTicker.Stop()
	defer outboxTicker.Stop()
	defer retentionTicker.Stop()
	defer streakTicker.Stop()
	defer stipendTicker.Stop()
	defer cacheWarmTicker.Stop()

const (
	LockKeyOutboxEvents       int64 = 70001
	LockKeyRetentionCleanup   int64 = 70002
	LockKeyUserStreaks        int64 = 70003
	LockKeyMonthlyStipends    int64 = 70004
	LockKeyAutoReleaseEscrows int64 = 70005
	LockKeySessionReminders   int64 = 70006
	LockKeyTranscripts        int64 = 70007
	LockKeyAbandonment        int64 = 70008
	LockKeyMilestones         int64 = 70009
	LockKeyExpiredTokens      int64 = 70010
	LockKeyCacheWarming       int64 = 70011
)

	for {
		select {
		case <-ctx.Done():
			logger.Log.Info("Background worker stopped")
			return
		case <-outboxTicker.C:
			w.withAdvisoryLock(ctx, LockKeyOutboxEvents, func() {
				ProcessOutboxEvents(ctx, w.db)
			})
		case <-retentionTicker.C:
			w.withAdvisoryLock(ctx, LockKeyRetentionCleanup, func() {
				w.cleanupExpiredRetention(ctx)
				w.purgeGDPRDeletedAccounts(ctx)
			})
		case <-streakTicker.C:
			w.withAdvisoryLock(ctx, LockKeyUserStreaks, func() {
				w.evaluateUserStreaks(ctx)
			})
		case <-stipendTicker.C:
			w.withAdvisoryLock(ctx, LockKeyMonthlyStipends, func() {
				w.refreshMonthlyStipends(ctx)
			})
		case <-escrowTicker.C:
			w.withAdvisoryLock(ctx, LockKeyAutoReleaseEscrows, func() {
				w.autoReleaseEscrows(ctx)
			})
		case <-reminderTicker.C:
			w.withAdvisoryLock(ctx, LockKeySessionReminders, func() {
				w.dispatchSessionReminders(ctx)
			})
		case <-transcriptTicker.C:
			w.withAdvisoryLock(ctx, LockKeyTranscripts, func() {
				w.processSessionTranscripts(ctx)
			})
		case <-abandonmentTicker.C:
			w.withAdvisoryLock(ctx, LockKeyAbandonment, func() {
				w.detectCheckoutAbandonment(ctx)
			})
		case <-milestoneTicker.C:
			w.withAdvisoryLock(ctx, LockKeyMilestones, func() {
				w.triggerMilestoneCelebrations(ctx)
			})
		case <-tokenTicker.C:
			w.withAdvisoryLock(ctx, LockKeyExpiredTokens, func() {
				w.cleanupExpiredTokens(ctx)
				w.expirePurpleBadges(ctx)
			})
		case <-cacheWarmTicker.C:
			w.withAdvisoryLock(ctx, LockKeyCacheWarming, func() {
				w.warmFeaturedMentorCache(ctx)
			})
		}
	}
}

// withAdvisoryLock executes fn only if a PostgreSQL session advisory lock could be acquired.
// A dedicated connection is acquired from the pool to guarantee that the unlock statement
// executes on the exact same session as the lock, preventing lock leaks across pooled connections.
func (w *BackgroundWorker) withAdvisoryLock(ctx context.Context, lockID int64, fn func()) {
	if w.db.Dialector.Name() != "postgres" {
		fn()
		return
	}

	sqlDB, err := w.db.DB()
	if err != nil {
		return
	}

	conn, err := sqlDB.Conn(ctx)
	if err != nil {
		return
	}
	defer conn.Close()

	var acquired bool
	err = conn.QueryRowContext(ctx, "SELECT pg_try_advisory_lock($1)", lockID).Scan(&acquired)
	if err != nil || !acquired {
		return
	}
	defer func() {
		_, _ = conn.ExecContext(context.Background(), "SELECT pg_advisory_unlock($1)", lockID)
	}()

	fn()
}

// evaluateUserStreaks resets broken streaks (>48h inactive) and alerts users at risk (>24h).
func (w *BackgroundWorker) evaluateUserStreaks(ctx context.Context) {
	now := time.Now().UTC()
	fortyEightHoursAgo := now.Add(-48 * time.Hour)
	twentyFourHoursAgo := now.Add(-24 * time.Hour)

	// 1. Reset broken streaks
	_ = w.db.WithContext(ctx).Model(&models.UserStreak{}).
		Where("current_streak_days > 0 AND last_active_date < ?", fortyEightHoursAgo).
		Update("current_streak_days", 0).Error

	// 2. Alert users nearing streak break
	var atRiskStreaks []models.UserStreak
	err := w.db.WithContext(ctx).
		Where("current_streak_days > 0 AND last_active_date < ? AND last_active_date >= ?", twentyFourHoursAgo, fortyEightHoursAgo).
		Limit(50).
		Find(&atRiskStreaks).Error
	if err == nil {
		for _, s := range atRiskStreaks {
			var user models.User
			if err := w.db.WithContext(ctx).First(&user, "id = ?", s.UserID).Error; err == nil {
				_ = w.mailer.SendNotificationEmail(user.Email, "Keep your ProMentor streak alive!",
					fmt.Sprintf("Your %d-day learning streak is at risk! Log in today and complete a quick check-in.", s.CurrentStreakDays))
			}
		}
	}
}

// refreshMonthlyStipends replenishes corporate learning allowances on 30-day billing cycles.
func (w *BackgroundWorker) refreshMonthlyStipends(ctx context.Context) {
	now := time.Now().UTC()
	thirtyDaysAgo := now.Add(-30 * 24 * time.Hour)

	var stipends []models.CorporateStipend
	err := w.db.WithContext(ctx).
		Where("refreshed_at <= ?", thirtyDaysAgo).
		Limit(100).
		Find(&stipends).Error
	if err != nil {
		return
	}

	for _, s := range stipends {
		_ = w.db.WithContext(ctx).Model(&models.CorporateStipend{}).Where("id = ?", s.ID).Updates(map[string]interface{}{
			"balance_cents": s.MonthlyAllowanceCents,
			"refreshed_at":  now,
			"updated_at":    now,
		}).Error
	}
}

// purgeGDPRDeletedAccounts permanently erases anonymized accounts past the 30-day compliance window.
func (w *BackgroundWorker) purgeGDPRDeletedAccounts(ctx context.Context) {
	thirtyDaysAgo := time.Now().UTC().AddDate(0, 0, -30)
	_ = w.db.WithContext(ctx).
		Where("deleted_at IS NOT NULL AND deleted_at < ?", thirtyDaysAgo).
		Unscoped().
		Delete(&models.User{}).Error
}

// cleanupExpiredRetention purges old telemetry and audit records older than 90 days.
func (w *BackgroundWorker) cleanupExpiredRetention(ctx context.Context) {
	cutoff := time.Now().UTC().AddDate(0, 0, -90)
	_ = w.db.WithContext(ctx).Where("created_at < ?", cutoff).Delete(&models.AuditLog{}).Error
	_ = w.db.WithContext(ctx).Where("created_at < ?", cutoff).Delete(&models.FunnelEvent{}).Error
}



// autoReleaseEscrows releases escrow payments that have passed their 48-hour hold window.
// Fix #1: sessions are batch-loaded with WHERE id IN (...) to eliminate N+1 queries.
func (w *BackgroundWorker) autoReleaseEscrows(ctx context.Context) {
	now := time.Now().UTC()
	var pendingEscrows []models.Payment

	err := w.db.WithContext(ctx).
		Where("status = 'held_in_escrow' AND escrow_until IS NOT NULL AND escrow_until <= ?", now).
		Limit(50).
		Find(&pendingEscrows).Error

	if err != nil {
		logger.Log.Error("worker failed to query escrows", zap.Error(err))
		return
	}
	if len(pendingEscrows) == 0 {
		return
	}

	// Batch-load all related sessions in a single query (Fix #1).
	sessionIDs := make([]string, 0, len(pendingEscrows))
	for _, p := range pendingEscrows {
		if p.SessionID != "" {
			sessionIDs = append(sessionIDs, p.SessionID)
		}
	}
	sessionMap := make(map[string]models.Session, len(sessionIDs))
	if len(sessionIDs) > 0 {
		var sessions []models.Session
		if err := w.db.WithContext(ctx).Where("id IN ?", sessionIDs).Find(&sessions).Error; err == nil {
			for _, s := range sessions {
				sessionMap[s.ID] = s
			}
		}
	}

	for _, p := range pendingEscrows {
		session, ok := sessionMap[p.SessionID]
		if ok && session.Status == "cancelled" {
			if strings.HasPrefix(p.PaymentIntentID, "pi_") && !strings.Contains(p.PaymentIntentID, "mock") {
				if err := stripe.IssueRefund(ctx, p.PaymentIntentID, p.AmountCents); err != nil {
					logger.Log.Warn("worker stripe IssueRefund error", zap.String("pi", p.PaymentIntentID), zap.Error(err))
				}
			}
			_ = w.db.WithContext(ctx).Model(&models.Payment{}).Where("id = ?", p.ID).Update("status", "refunded").Error
			continue
		}

		err = w.db.WithContext(ctx).
			Model(&models.Payment{}).
			Where("id = ?", p.ID).
			Update("status", "released").Error
		if err != nil {
			logger.Log.Error("worker failed to release escrow", zap.String("paymentID", p.ID), zap.Error(err))
		} else {
			logger.Log.Info("worker auto-released escrow payment", zap.String("paymentID", p.ID))
		}
	}
}

// dispatchSessionReminders sends reminders for sessions scheduled within the next 24h.
// Fix #1: all mentee and mentor users are loaded in a single batch query per run.
func (w *BackgroundWorker) dispatchSessionReminders(ctx context.Context) {
	now := time.Now().UTC()
	tomorrowDate := now.Add(24 * time.Hour).Format("2006-01-02")

	var sessions []models.Session
	err := w.db.WithContext(ctx).
		Where("session_date = ? AND status = 'scheduled' AND is_reminded = false", tomorrowDate).
		Limit(50).
		Find(&sessions).Error

	if err != nil || len(sessions) == 0 {
		return
	}

	// Collect all unique user IDs (mentees + mentors) for a single batch load.
	userIDSet := make(map[string]struct{}, len(sessions)*2)
	for _, s := range sessions {
		userIDSet[s.MenteeID] = struct{}{}
		userIDSet[s.MentorID] = struct{}{}
	}
	allUserIDs := make([]string, 0, len(userIDSet))
	for uid := range userIDSet {
		allUserIDs = append(allUserIDs, uid)
	}

	var users []models.User
	if err := w.db.WithContext(ctx).Where("id IN ?", allUserIDs).Find(&users).Error; err != nil {
		return
	}
	userMap := make(map[string]models.User, len(users))
	for _, u := range users {
		userMap[u.ID] = u
	}

	for _, s := range sessions {
		details := fmt.Sprintf("Date: %s, Time: %s, Meeting Link: %s", s.SessionDate, s.StartTime, s.MeetingLink)

		if mentee, ok := userMap[s.MenteeID]; ok {
			_ = w.mailer.SendSessionReminder(mentee.Email, details)
		}
		if mentor, ok := userMap[s.MentorID]; ok {
			_ = w.mailer.SendSessionReminder(mentor.Email, details)
		}

		_ = w.db.WithContext(ctx).Model(&models.Session{}).Where("id = ?", s.ID).Updates(map[string]interface{}{
			"is_reminded":      true,
			"reminder_sent_at": &now,
		}).Error
	}
}

// detectCheckoutAbandonment detects pending payments older than 30 min and sends follow-ups.
// Fix #1: batch-loads users for all abandoned payments in one query.
func (w *BackgroundWorker) detectCheckoutAbandonment(ctx context.Context) {
	thirtyMinsAgo := time.Now().UTC().Add(-30 * time.Minute)
	var abandonedPayments []models.Payment

	err := w.db.WithContext(ctx).
		Where("status = 'pending' AND created_at <= ?", thirtyMinsAgo).
		Limit(20).
		Find(&abandonedPayments).Error
	if err != nil || len(abandonedPayments) == 0 {
		return
	}

	// Batch-load users for all abandoned payments.
	menteeIDs := make([]string, 0, len(abandonedPayments))
	for _, p := range abandonedPayments {
		menteeIDs = append(menteeIDs, p.MenteeID)
	}
	var users []models.User
	if err := w.db.WithContext(ctx).Where("id IN ?", menteeIDs).Find(&users).Error; err != nil {
		return
	}
	userMap := make(map[string]models.User, len(users))
	for _, u := range users {
		userMap[u.ID] = u
	}

	for _, p := range abandonedPayments {
		if user, ok := userMap[p.MenteeID]; ok {
			_ = w.mailer.SendNotificationEmail(user.Email, "Complete your mentorship booking",
				"You left a session booking pending. Return to ProMentor to complete your checkout.")
		}
		// Mark as expired to avoid re-emailing.
		_ = w.db.WithContext(ctx).Model(&models.Payment{}).Where("id = ?", p.ID).Update("status", "expired").Error
	}
}

// triggerMilestoneCelebrations celebrates users who hit 1st, 5th, or 10th completed session.
// Fix #1: uses a single aggregate SQL query to find milestone users instead of per-mentee COUNT queries.
func (w *BackgroundWorker) triggerMilestoneCelebrations(ctx context.Context) {
	// Single aggregation query: find mentees whose total completed session count is a milestone.
	type milestoneRow struct {
		MenteeID string
		Count    int64
	}
	var rows []milestoneRow
	err := w.db.WithContext(ctx).
		Raw(`
			SELECT mentee_id, COUNT(*) AS count
			FROM sessions
			WHERE status = 'completed'
			GROUP BY mentee_id
			HAVING COUNT(*) IN (1, 5, 10)
		`).
		Scan(&rows).Error
	if err != nil || len(rows) == 0 {
		return
	}

	// Batch-load users for all milestone mentees.
	menteeIDs := make([]string, 0, len(rows))
	for _, r := range rows {
		menteeIDs = append(menteeIDs, r.MenteeID)
	}
	var users []models.User
	if err := w.db.WithContext(ctx).Where("id IN ?", menteeIDs).Find(&users).Error; err != nil {
		return
	}
	userMap := make(map[string]models.User, len(users))
	for _, u := range users {
		userMap[u.ID] = u
	}

	for _, r := range rows {
		if user, ok := userMap[r.MenteeID]; ok {
			subject := fmt.Sprintf("Congratulations on completing %d mentorship session(s)!", r.Count)
			_ = w.mailer.SendNotificationEmail(user.Email, subject, "Keep growing your career with ProMentor!")
		}
	}
}

// processSessionTranscripts compiles pending session transcripts from captured
// session notes, agenda items, and goals when external ASR audio is not configured.
func (w *BackgroundWorker) processSessionTranscripts(ctx context.Context) {
	var pending []models.SessionTranscript
	err := w.db.WithContext(ctx).Where("status = 'pending'").Limit(10).Find(&pending).Error
	if err != nil {
		return
	}

	for _, tr := range pending {
		now := time.Now().UTC()
		var sections []string

		var agenda []models.SessionAgendaItem
		if err := w.db.WithContext(ctx).Where("session_id = ?", tr.SessionID).Order("position ASC").Find(&agenda).Error; err == nil && len(agenda) > 0 {
			sections = append(sections, "## Agenda")
			for _, a := range agenda {
				status := "[ ]"
				if a.IsCompleted {
					status = "[x]"
				}
				sections = append(sections, fmt.Sprintf("- %s %s", status, a.Title))
			}
		}

		var notes []models.SessionNote
		if err := w.db.WithContext(ctx).Where("session_id = ?", tr.SessionID).Order("created_at ASC").Find(&notes).Error; err == nil && len(notes) > 0 {
			sections = append(sections, "## Session Notes")
			for _, n := range notes {
				if strings.TrimSpace(n.Content) != "" {
					sections = append(sections, n.Content)
				}
			}
		}

		var goals []models.SessionGoal
		if err := w.db.WithContext(ctx).Where("session_id = ?", tr.SessionID).Find(&goals).Error; err == nil && len(goals) > 0 {
			sections = append(sections, "## Goals")
			for _, g := range goals {
				sections = append(sections, fmt.Sprintf("- %s", g.GoalText))
			}
		}

		compiled := strings.Join(sections, "\n")
		if compiled == "" {
			compiled = fmt.Sprintf("Session %s completed at %s (no textual notes or audio transcript captured).", tr.SessionID, now.Format(time.RFC3339))
		}

		_ = w.db.WithContext(ctx).Model(&models.SessionTranscript{}).Where("id = ?", tr.ID).Updates(map[string]interface{}{
			"status":          "completed",
			"transcript_text": compiled,
			"completed_at":    &now,
		}).Error
	}
}

// cleanupExpiredTokens removes expired password reset, email verification, and refresh tokens.
func (w *BackgroundWorker) cleanupExpiredTokens(ctx context.Context) {
	now := time.Now().UTC()
	_ = w.db.WithContext(ctx).Where("expires_at <= ?", now).Delete(&models.PasswordResetToken{})
	_ = w.db.WithContext(ctx).Where("expires_at <= ?", now).Delete(&models.EmailVerificationToken{})
	_ = w.db.WithContext(ctx).Where("expires_at <= ?", now).Delete(&models.RefreshToken{})
}

// warmFeaturedMentorCache pre-populates Redis availability cache for featured & active mentors.
func (w *BackgroundWorker) warmFeaturedMentorCache(ctx context.Context) {
	c := cache.Default()
	if c == nil {
		return
	}

	var mentorIDs []string
	// Select mentors from featured_mentors or top active mentors
	_ = w.db.WithContext(ctx).Model(&models.FeaturedMentor{}).Pluck("mentor_id", &mentorIDs).Error
	if len(mentorIDs) == 0 {
		_ = w.db.WithContext(ctx).Model(&models.User{}).Where("role = 'mentor' AND is_active = true").Limit(10).Pluck("id", &mentorIDs).Error
	}

	for _, mid := range mentorIDs {
		var rows []models.Availability
		if err := w.db.WithContext(ctx).Where("mentor_id = ?", mid).Find(&rows).Error; err == nil && len(rows) > 0 {
			if data, err := json.Marshal(rows); err == nil {
				_ = c.Set(ctx, "mentor:avail:"+mid, string(data), 120*time.Second)
			}
		}
	}
}

func (w *BackgroundWorker) expirePurpleBadges(ctx context.Context) {
	now := time.Now().UTC()
	res := w.db.WithContext(ctx).Model(&models.Profile{}).
		Where("purple_badge_status = ? AND purple_badge_expires_at IS NOT NULL AND purple_badge_expires_at <= ?", "active", now).
		Update("purple_badge_status", "approved_unpaid")
	if res.Error != nil {
		logger.Log.Warn("failed to expire purple verification badges", zap.Error(res.Error))
	} else if res.RowsAffected > 0 {
		logger.Log.Info("expired unpaid purple verification badges", zap.Int64("count", res.RowsAffected))
	}

	if w.mailer == nil {
		return
	}
	type expiringRow struct {
		UserID    string
		Email     string
		ExpiresAt time.Time
	}
	var expiring []expiringRow
	windowStart := now.Add(23 * time.Hour)
	windowEnd := now.Add(7 * 24 * time.Hour)
	_ = w.db.WithContext(ctx).
		Table("profiles").
		Select("profiles.user_id, users.email, profiles.purple_badge_expires_at AS expires_at").
		Joins("JOIN users ON users.id = profiles.user_id").
		Where("profiles.purple_badge_status = ? AND profiles.purple_badge_expires_at BETWEEN ? AND ? AND profiles.purple_badge_reminded_at IS NULL", "active", windowStart, windowEnd).
		Scan(&expiring).Error
	for _, row := range expiring {
		subject := "Action required: Renew your ProMentor Purple Verification Badge"
		body := fmt.Sprintf("Your Purple Verification Badge expires on %s. Renew it in your Mentor Profile Setup to keep your verification tick active.", row.ExpiresAt.Format("2 Jan 2006"))
		if err := w.mailer.SendNotificationEmail(row.Email, subject, body); err == nil {
			_ = w.db.WithContext(ctx).Model(&models.Profile{}).
				Where("user_id = ?", row.UserID).
				Update("purple_badge_reminded_at", now).Error
		}
	}
}
