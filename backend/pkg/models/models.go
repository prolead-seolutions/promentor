// Package models contains the shared GORM model definitions for ProMentor.
// Domain models are organized across domain-grouped files; AutoMigrate registers the full schema.
package models

import "gorm.io/gorm"

// AutoMigrate migrates all models to the database schema.
func AutoMigrate(db *gorm.DB) error {
	err := db.AutoMigrate(
		&PageSection{},
		&SkillAssessment{},
		&AssessmentQuestion{},
		&UserAssessmentAttempt{},
		&GoalTask{},
		&AsyncTeardown{},
		&CoMentorSplit{},
		&MentorshipRetainer{},
		&UserStrike{},
		&User{},
		&EmailVerificationToken{},
		&Profile{},
		&PasswordResetToken{},
		&FavoriteMentor{},
		&Availability{},
		&AvailabilitySetting{},
		&AvailabilityOverride{},
		&Session{},
		&SessionParticipant{},
		&RecurringSession{},
		&SessionGoal{},
		&SessionPrework{},
		&SessionNote{},
		&SessionVector{},
		&CancellationPolicy{},
		&Badge{},
		&MentorBadge{},
		&MentorRelationship{},
		&Message{},
		&MessageReaction{},
		&Payment{},
		&Coupon{},
		&CouponRedemption{},
		&SessionGift{},
		&ReferralCode{},
		&Referral{},
		&Payout{},
		&Subscription{},
		&NewsletterSubscriber{},
		&SubscriptionPlan{},
		&Review{},
		&ResponseTemplate{},
		&Content{},
		&ContentSeries{},
		&SeriesItem{},
		&ContentBookmark{},
		&ContentLike{},
		&Comment{},
		&Question{},
		&Answer{},
		&Notification{},
		&PushSubscription{},
		&SkillEndorsement{},
		&MentorApplication{},
		&AuditLog{},
		&RefreshToken{},
		// Round-2 models
		&FeaturedMentor{},
		&SessionPackage{},
		&SessionCredit{},
		&MentorWaitlist{},
		&ContentVector{},
		&QuickFeedback{},
		&OnboardingStep{},
		&Dispute{},
		&IdentityVerification{},
		&RecordingConsent{},
		&Report{},
		&Organisation{},
		&OrgMember{},
		&LearningPath{},
		&LearningPathStep{},
		&LearningPathEnrolment{},
		&Webhook{},
		&WebhookDelivery{},
		&APIKey{},
		&Experiment{},
		&FunnelEvent{},
		&ContentView{},
		&SessionFitScore{},
		&ExchangeRate{},
		&SessionTranscript{},
		&ProcessedWebhookEvent{},
		&LedgerEntry{},
		&OutboxEvent{},
		&DisputeEvidence{},
		&EscrowHold{},
		&SystemSetting{},
		&CategoryPricingRule{},
		&MarketingCampaign{},
		&FraudAlert{},
		&SystemBackupRecord{},
		// RBAC models
		&Role{},
		&Permission{},
		&RolePermission{},
		&UserRole{},
		// Collaboration & Next-Gen Native Features
		&SessionAgenda{},
		&SessionAgendaItem{},
		&SessionWorkspace{},
		&SkillTree{},
		&SkillNode{},
		&UserSkillProgress{},
		&UserStreak{},
		&UserAchievement{},
		&StudyCircle{},
		&CircleMember{},
		&CorporateStipend{},
		&MentorMembershipTier{},
		&TierSubscription{},
		&SurgePricingRule{},
		&MilestoneContract{},
		&ContractMilestone{},
		// 15 Strategy Pillars & Extensions
		&CalendarSyncSettings{},
		&SessionAttendance{},
		&CohortProgram{},
		&CohortEnrollment{},
		&NotificationPreference{},
		&VerifiedCredential{},
		&EcosystemConnector{},
	)
	if err != nil {
		return err
	}
	_ = db.Exec("ALTER TABLE availability ALTER COLUMN start_time TYPE time without time zone USING start_time::time; ALTER TABLE availability ALTER COLUMN end_time TYPE time without time zone USING end_time::time;").Error
	_ = db.Exec("DO $$ BEGIN BEGIN ALTER TABLE sessions ALTER COLUMN start_time TYPE time without time zone USING start_time::time; EXCEPTION WHEN OTHERS THEN NULL; END; BEGIN ALTER TABLE sessions ALTER COLUMN end_time TYPE time without time zone USING end_time::time; EXCEPTION WHEN OTHERS THEN NULL; END; END $$;").Error
	_ = db.Exec("DO $$ BEGIN BEGIN ALTER TABLE sessions ALTER COLUMN status SET DEFAULT 'pending'; EXCEPTION WHEN OTHERS THEN NULL; END; BEGIN ALTER TABLE sessions ALTER COLUMN booking_status SET DEFAULT 'pending_approval'; EXCEPTION WHEN OTHERS THEN NULL; END; END $$;").Error
	_ = db.Exec("DO $$ BEGIN BEGIN ALTER TABLE sessions ADD COLUMN IF NOT EXISTS topic varchar(255) DEFAULT ''; EXCEPTION WHEN OTHERS THEN NULL; END; BEGIN ALTER TABLE sessions ADD COLUMN IF NOT EXISTS notes text DEFAULT ''; EXCEPTION WHEN OTHERS THEN NULL; END; END $$;").Error
	_ = db.Exec("UPDATE sessions SET topic = '1:1 Mentorship Strategy Session' WHERE topic IS NULL OR topic = '';").Error
	_ = db.Exec("UPDATE sessions SET notes = 'Focus on career progression, architectural review, and leadership roadmap.' WHERE notes IS NULL OR notes = '';").Error
	_ = db.Exec("UPDATE sessions SET status = 'pending', booking_status = 'pending_approval' WHERE mentor_id = 'ff494506-f452-4a0a-af58-a4bccc982d3e' AND status = 'scheduled' AND booking_status = 'confirmed' AND session_date >= CURRENT_DATE;").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_sessions_mentor_date_time ON sessions(mentor_id, session_date, start_time);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_sessions_mentee_status ON sessions(mentee_id, status);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_sessions_mentor_status ON sessions(mentor_id, status);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_audit_logs_created_at ON audit_logs(created_at);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_notifications_user_read ON notifications(user_id, is_read, created_at);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_reviews_reviewee_rating ON reviews(reviewee_id, rating);").Error
	_ = db.Exec("CREATE INDEX IF NOT EXISTS idx_messages_conversation ON messages(sender_id, receiver_id, created_at);").Error
	return nil
}
