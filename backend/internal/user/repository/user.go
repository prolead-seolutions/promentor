package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"promentor/internal/user/domain"
	"promentor/pkg/models"

	"gorm.io/gorm"
)

type postgresUserRepository struct {
	db *gorm.DB
}

func NewPostgresUserRepository(db *gorm.DB) domain.UserRepository {
	return &postgresUserRepository{db: db}
}

func (r *postgresUserRepository) CreateUser(ctx context.Context, u *domain.User) error {
	m := &models.User{
		Email:           u.Email,
		PasswordHash:    u.PasswordHash,
		Role:            u.Role,
		IsActive:        true,
		TermsVersion:    u.TermsVersion,
		TermsAcceptedAt: u.TermsAcceptedAt,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	u.ID = m.ID
	u.IsActive = m.IsActive
	u.CreatedAt = m.CreatedAt
	u.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresUserRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	var m models.User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return modelToUser(&m), nil
}

func (r *postgresUserRepository) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	var m models.User
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return modelToUser(&m), nil
}

func (r *postgresUserRepository) GetUserByOAuth(ctx context.Context, provider, oauthID string) (*domain.User, error) {
	var m models.User
	err := r.db.WithContext(ctx).Where("oauth_provider = ? AND oauth_id = ?", provider, oauthID).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}
	return modelToUser(&m), nil
}

func (r *postgresUserRepository) CreateOAuthUser(ctx context.Context, u *domain.User, p *domain.Profile) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		userModel := &models.User{
			Email:           u.Email,
			OAuthProvider:   u.OAuthProvider,
			OAuthID:         u.OAuthID,
			Role:            u.Role,
			IsActive:        true,
			EmailVerifiedAt: &now,
		}
		if err := tx.Create(userModel).Error; err != nil {
			return err
		}
		u.ID = userModel.ID
		u.CreatedAt = userModel.CreatedAt

		profileModel := &models.Profile{
			UserID:              u.ID,
			FirstName:           p.FirstName,
			LastName:            p.LastName,
			Industry:            p.Industry,
			ExperienceLevel:     p.ExperienceLevel,
			NotificationEmail:   true,
			NotificationInApp:   true,
			IsAcceptingMentees:  true,
			ProfileCompleteness: calculateCompleteness(p.FirstName, p.LastName, p.Bio, p.Skills, p.AvatarURL),
		}
		if err := tx.Create(profileModel).Error; err != nil {
			return err
		}
		p.ID = profileModel.ID
		p.UserID = u.ID
		return nil
	})
}

func (r *postgresUserRepository) CreateProfile(ctx context.Context, p *domain.Profile) error {
	m := &models.Profile{
		UserID:              p.UserID,
		FirstName:           p.FirstName,
		LastName:            p.LastName,
		Bio:                 p.Bio,
		AvatarURL:           p.AvatarURL,
		Industry:            p.Industry,
		ExperienceLevel:     p.ExperienceLevel,
		Skills:              p.Skills,
		HourlyRateCents:     p.HourlyRateCents,
		Timezone:            p.Timezone,
		Languages:           p.Languages,
		LinkedInURL:         p.LinkedInURL,
		GitHubURL:           p.GitHubURL,
		NotificationEmail:   true,
		NotificationInApp:   true,
		IsAcceptingMentees:  true,
		ProfileCompleteness: calculateCompleteness(p.FirstName, p.LastName, p.Bio, p.Skills, p.AvatarURL),
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	p.ID = m.ID
	p.ProfileCompleteness = m.ProfileCompleteness
	p.CreatedAt = m.CreatedAt
	p.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresUserRepository) GetProfileByUserID(ctx context.Context, userID string) (*domain.Profile, error) {
	var m models.Profile
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrProfileNotFound
		}
		return nil, err
	}
	prof := modelToProfile(&m)

	// Fetch endorsements
	endorsements, _ := r.GetEndorsements(ctx, userID)
	prof.Endorsements = endorsements

	return prof, nil
}

func (r *postgresUserRepository) UpdateProfile(ctx context.Context, userID string, req *domain.UpdateProfileRequest) error {
	var p models.Profile
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&p).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			p = models.Profile{
				UserID:             userID,
				FirstName:          req.FirstName,
				LastName:           req.LastName,
				Bio:                req.Bio,
				Industry:           req.Industry,
				ExperienceLevel:    req.ExperienceLevel,
				Skills:             req.Skills,
				HourlyRateCents:    req.HourlyRateCents,
				Timezone:           req.Timezone,
				Languages:          req.Languages,
				LinkedInURL:        req.LinkedInURL,
				GitHubURL:          req.GitHubURL,
				IsAcceptingMentees: true,
			}
			if req.IsAcceptingMentees != nil {
				p.IsAcceptingMentees = *req.IsAcceptingMentees
			}
			p.ProfileCompleteness = calculateCompleteness(req.FirstName, req.LastName, req.Bio, req.Skills, "")
			return r.db.WithContext(ctx).Create(&p).Error
		}
		return err
	}

	updates := map[string]interface{}{
		"updated_at": time.Now().UTC(),
	}

	if req.FirstName != "" {
		updates["first_name"] = req.FirstName
		p.FirstName = req.FirstName
	}
	if req.LastName != "" {
		updates["last_name"] = req.LastName
		p.LastName = req.LastName
	}
	if req.Bio != "" {
		updates["bio"] = req.Bio
		p.Bio = req.Bio
	}
	if req.Industry != "" {
		updates["industry"] = req.Industry
	}
	if req.ExperienceLevel != "" {
		updates["experience_level"] = req.ExperienceLevel
	}
	if req.Skills != "" {
		updates["skills"] = req.Skills
		p.Skills = req.Skills
	}
	if req.HourlyRateCents > 0 {
		updates["hourly_rate_cents"] = req.HourlyRateCents
	}
	if req.Timezone != "" {
		updates["timezone"] = req.Timezone
	}
	if req.Languages != "" {
		updates["languages"] = req.Languages
	}
	if req.LinkedInURL != "" {
		updates["linkedin_url"] = req.LinkedInURL
	}
	if req.GitHubURL != "" {
		updates["github_url"] = req.GitHubURL
	}
	if req.IsAcceptingMentees != nil {
		updates["is_accepting_mentees"] = *req.IsAcceptingMentees
	}

	completeness := calculateCompleteness(p.FirstName, p.LastName, p.Bio, p.Skills, p.AvatarURL)
	updates["profile_completeness"] = completeness

	return r.db.WithContext(ctx).Model(&models.Profile{}).Where("user_id = ?", userID).Updates(updates).Error
}

func (r *postgresUserRepository) UpdateAvatar(ctx context.Context, userID, avatarURL string) error {
	return r.db.WithContext(ctx).Model(&models.Profile{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"avatar_url": avatarURL,
			"updated_at": time.Now().UTC(),
		}).Error
}

func (r *postgresUserRepository) UpdateSettings(ctx context.Context, userID string, req *domain.UpdateSettingsRequest) error {
	updates := map[string]interface{}{
		"updated_at": time.Now().UTC(),
	}
	if req.NotificationEmail != nil {
		updates["notification_email"] = *req.NotificationEmail
	}
	if req.NotificationInApp != nil {
		updates["notification_in_app"] = *req.NotificationInApp
	}
	if req.NotificationReminders != nil {
		updates["notification_reminders"] = *req.NotificationReminders
	}
	if req.NotificationMessages != nil {
		updates["notification_messages"] = *req.NotificationMessages
	}
	if req.NotificationAnnouncements != nil {
		updates["notification_announcements"] = *req.NotificationAnnouncements
	}
	if req.Timezone != nil {
		updates["timezone"] = *req.Timezone
	}
	if req.Languages != nil {
		updates["languages"] = *req.Languages
	}
	if req.IsAcceptingMentees != nil {
		updates["is_accepting_mentees"] = *req.IsAcceptingMentees
	}

	return r.db.WithContext(ctx).Model(&models.Profile{}).Where("user_id = ?", userID).Updates(updates).Error
}

func (r *postgresUserRepository) CreatePasswordResetToken(ctx context.Context, token *domain.PasswordResetToken) error {
	m := &models.PasswordResetToken{
		UserID:    token.UserID,
		TokenHash: token.TokenHash,
		ExpiresAt: token.ExpiresAt,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	token.ID = m.ID
	token.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresUserRepository) GetPasswordResetToken(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error) {
	var m models.PasswordResetToken
	err := r.db.WithContext(ctx).Where("token_hash = ? AND used_at IS NULL AND expires_at > ?", tokenHash, time.Now().UTC()).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrInvalidResetToken
		}
		return nil, err
	}
	return &domain.PasswordResetToken{
		ID:        m.ID,
		UserID:    m.UserID,
		TokenHash: m.TokenHash,
		ExpiresAt: m.ExpiresAt,
		UsedAt:    m.UsedAt,
		CreatedAt: m.CreatedAt,
	}, nil
}

func (r *postgresUserRepository) MarkPasswordResetTokenUsed(ctx context.Context, id string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Model(&models.PasswordResetToken{}).
		Where("id = ?", id).
		Update("used_at", &now).Error
}

func (r *postgresUserRepository) UpdatePassword(ctx context.Context, userID, newPasswordHash string) error {
	return r.db.WithContext(ctx).Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"password_hash": newPasswordHash,
			"updated_at":    time.Now().UTC(),
		}).Error
}

func (r *postgresUserRepository) CreateEmailVerificationToken(ctx context.Context, token *domain.EmailVerificationToken) error {
	m := &models.EmailVerificationToken{
		UserID:    token.UserID,
		TokenHash: token.TokenHash,
		ExpiresAt: token.ExpiresAt,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	token.ID = m.ID
	token.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresUserRepository) VerifyEmailByToken(ctx context.Context, tokenHash string) error {
	var m models.EmailVerificationToken
	err := r.db.WithContext(ctx).Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now().UTC()).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domain.ErrInvalidVerifyToken
		}
		return err
	}

	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now().UTC()
		if err := tx.Model(&models.User{}).Where("id = ?", m.UserID).Update("email_verified_at", &now).Error; err != nil {
			return err
		}
		return tx.Delete(&m).Error
	})
}

func (r *postgresUserRepository) SetMFA(ctx context.Context, userID, secret string, enabled bool) error {
	return r.db.WithContext(ctx).Model(&models.User{}).
		Where("id = ?", userID).
		Updates(map[string]interface{}{
			"mfa_secret":     secret,
			"is_mfa_enabled": enabled,
			"updated_at":     time.Now().UTC(),
		}).Error
}

func (r *postgresUserRepository) DeleteUser(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		_ = tx.Where("user_id = ?", userID).Delete(&models.Profile{}).Error
		_ = tx.Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error
		_ = tx.Where("user_id = ?", userID).Delete(&models.PasswordResetToken{}).Error
		_ = tx.Where("user_id = ?", userID).Delete(&models.EmailVerificationToken{}).Error

		anonymizedEmail := fmt.Sprintf("anonymized_%s@deleted.local", userID)
		if err := tx.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
			"email":      anonymizedEmail,
			"is_active":  false,
			"updated_at": time.Now().UTC(),
		}).Error; err != nil {
			return err
		}

		return tx.Where("id = ?", userID).Delete(&models.User{}).Error
	})
}

func (r *postgresUserRepository) CreateRefreshToken(ctx context.Context, token *domain.RefreshToken) error {
	m := &models.RefreshToken{
		UserID:    token.UserID,
		TokenHash: token.TokenHash,
		ExpiresAt: token.ExpiresAt,
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	token.ID = m.ID
	token.CreatedAt = m.CreatedAt
	return nil
}

func (r *postgresUserRepository) GetRefreshToken(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	var m models.RefreshToken
	err := r.db.WithContext(ctx).Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now().UTC()).First(&m).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrInvalidRefreshToken
		}
		return nil, err
	}
	return &domain.RefreshToken{
		ID:        m.ID,
		UserID:    m.UserID,
		TokenHash: m.TokenHash,
		ExpiresAt: m.ExpiresAt,
		CreatedAt: m.CreatedAt,
	}, nil
}

func (r *postgresUserRepository) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	return r.db.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&models.RefreshToken{}).Error
}

func (r *postgresUserRepository) RevokeAllRefreshTokens(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Where("user_id = ?", userID).Delete(&models.RefreshToken{}).Error
}

// Endorsements
func (r *postgresUserRepository) EndorseSkill(ctx context.Context, mentorID, menteeID, skill string) error {
	se := &models.SkillEndorsement{
		MentorID:  mentorID,
		MenteeID:  menteeID,
		Skill:     skill,
		CreatedAt: time.Now().UTC(),
	}
	return r.db.WithContext(ctx).
		Where(models.SkillEndorsement{MentorID: mentorID, MenteeID: menteeID, Skill: skill}).
		FirstOrCreate(se).Error
}

func (r *postgresUserRepository) GetEndorsements(ctx context.Context, mentorID string) ([]domain.SkillEndorsement, error) {
	var rows []models.SkillEndorsement
	if err := r.db.WithContext(ctx).Where("mentor_id = ?", mentorID).Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.SkillEndorsement, len(rows))
	for i, r := range rows {
		res[i] = domain.SkillEndorsement{
			ID:        r.ID,
			MentorID:  r.MentorID,
			MenteeID:  r.MenteeID,
			Skill:     r.Skill,
			CreatedAt: r.CreatedAt,
		}
	}
	return res, nil
}

// Mentor Applications
func (r *postgresUserRepository) CreateApplication(ctx context.Context, app *domain.MentorApplication) error {
	m := &models.MentorApplication{
		UserID:            app.UserID,
		Motivation:        app.Motivation,
		ExperienceSummary: app.ExperienceSummary,
		LinkedInURL:       app.LinkedInURL,
		ResumeURL:         app.ResumeURL,
		CurrentRole:       app.CurrentRole,
		Company:           app.Company,
		ReferenceContact:  app.ReferenceContact,
		HourlyRateCents:   app.HourlyRateCents,
		MinNotice:         app.MinNotice,
		WeeklyCommitment:  app.WeeklyCommitment,
		PayoutAccount:     app.PayoutAccount,
		MentoringAreas:    app.MentoringAreas,
		MentoringStyle:    app.MentoringStyle,
		KYCDocumentID:     app.KYCDocumentID,
		Status:            "pending",
	}
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return err
	}
	app.ID = m.ID
	app.Status = m.Status
	app.CreatedAt = m.CreatedAt
	app.UpdatedAt = m.UpdatedAt
	return nil
}

func (r *postgresUserRepository) GetApplicationByUserID(ctx context.Context, userID string) (*domain.MentorApplication, error) {
	var m models.MentorApplication
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("created_at DESC").First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrApplicationNotFound
		}
		return nil, err
	}
	return modelToApp(&m), nil
}

func (r *postgresUserRepository) GetApplicationByID(ctx context.Context, id string) (*domain.MentorApplication, error) {
	var m models.MentorApplication
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&m).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrApplicationNotFound
		}
		return nil, err
	}
	return modelToApp(&m), nil
}

func (r *postgresUserRepository) UpdateApplication(ctx context.Context, id, status, reviewNote, reviewedBy string) error {
	now := time.Now().UTC()
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var app models.MentorApplication
		if err := tx.Where("id = ?", id).First(&app).Error; err != nil {
			return err
		}
		app.Status = status
		app.ReviewNote = reviewNote
		if reviewedBy != "" {
			rb := reviewedBy
			app.ReviewedBy = &rb
		} else {
			app.ReviewedBy = nil
		}
		app.ReviewedAt = &now
		app.UpdatedAt = now
		if err := tx.Save(&app).Error; err != nil {
			return err
		}

		if status == "approved" {
			// Update user role to mentor and profile is_mentor_approved = true
			_ = tx.Model(&models.User{}).Where("id = ?", app.UserID).Update("role", "mentor")
			_ = tx.Model(&models.Profile{}).Where("user_id = ?", app.UserID).Update("is_mentor_approved", true)
		}
		return nil
	})
}

func (r *postgresUserRepository) ListApplications(ctx context.Context, status string) ([]domain.MentorApplication, error) {
	var rows []models.MentorApplication
	q := r.db.WithContext(ctx).Order("created_at DESC")
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.MentorApplication, len(rows))
	for i, m := range rows {
		app := modelToApp(&m)
		var u models.User
		if err := r.db.WithContext(ctx).Select("email").Where("id = ?", m.UserID).First(&u).Error; err == nil {
			app.ApplicantEmail = u.Email
		}
		var p models.Profile
		if err := r.db.WithContext(ctx).Select("first_name, last_name").Where("user_id = ?", m.UserID).First(&p).Error; err == nil {
			app.ApplicantName = strings.TrimSpace(p.FirstName + " " + p.LastName)
		}
		res[i] = *app
	}
	return res, nil
}

// User Activity (Audit Logs)
func (r *postgresUserRepository) GetUserActivity(ctx context.Context, userID string, limit int) ([]domain.UserActivity, error) {
	if limit <= 0 {
		limit = 30
	}
	var rows []models.AuditLog
	err := r.db.WithContext(ctx).
		Where("actor_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&rows).Error
	if err != nil {
		return nil, err
	}
	res := make([]domain.UserActivity, len(rows))
	for i, a := range rows {
		res[i] = domain.UserActivity{
			ID:         a.ID,
			Action:     a.Action,
			TargetType: a.TargetType,
			TargetID:   a.TargetID,
			Details:    a.Details,
			IPAddress:  a.IPAddress,
			CreatedAt:  a.CreatedAt,
		}
	}
	return res, nil
}

func calculateCompleteness(firstName, lastName, bio, skills, avatar string) int {
	score := 0
	if firstName != "" {
		score += 20
	}
	if lastName != "" {
		score += 20
	}
	if bio != "" {
		score += 20
	}
	if skills != "" {
		score += 20
	}
	if avatar != "" {
		score += 20
	}
	return score
}

func modelToUser(m *models.User) *domain.User {
	return &domain.User{
		ID:              m.ID,
		Email:           m.Email,
		PasswordHash:    m.PasswordHash,
		Role:            m.Role,
		IsActive:        m.IsActive,
		OAuthProvider:   m.OAuthProvider,
		OAuthID:         m.OAuthID,
		MFASecret:       m.MFASecret,
		IsMFAEnabled:    m.IsMFAEnabled,
		EmailVerifiedAt: m.EmailVerifiedAt,
		CreatedAt:       m.CreatedAt,
		UpdatedAt:       m.UpdatedAt,
	}
}

func (r *postgresUserRepository) UpdateUIPreferences(ctx context.Context, userID string, req *domain.UIPreferencesRequest) error {
	updates := make(map[string]interface{})
	if req.UITheme != nil {
		updates["ui_theme"] = *req.UITheme
	}
	if req.Locale != nil {
		updates["locale"] = *req.Locale
	}
	if req.IsRTL != nil {
		updates["is_rtl"] = *req.IsRTL
	}
	if len(updates) == 0 {
		return nil
	}
	updates["updated_at"] = time.Now()
	return r.db.WithContext(ctx).Model(&models.Profile{}).Where("user_id = ?", userID).Updates(updates).Error
}

func (r *postgresUserRepository) GetCompletedOnboardingSteps(ctx context.Context, userID string) ([]string, error) {
	var steps []models.OnboardingStep
	err := r.db.WithContext(ctx).Where("user_id = ? AND completed_at IS NOT NULL", userID).Find(&steps).Error
	if err != nil {
		return nil, err
	}
	result := make([]string, 0, len(steps))
	for _, s := range steps {
		result = append(result, s.StepKey)
	}
	return result, nil
}

func (r *postgresUserRepository) CompleteOnboardingStep(ctx context.Context, userID, stepKey string) error {
	now := time.Now()
	step := &models.OnboardingStep{
		UserID:      userID,
		StepKey:     stepKey,
		CompletedAt: &now,
	}
	return r.db.WithContext(ctx).Where("user_id = ? AND step_key = ?", userID, stepKey).
		Assign(models.OnboardingStep{CompletedAt: &now}).
		FirstOrCreate(step).Error
}

func modelToProfile(m *models.Profile) *domain.Profile {
	return &domain.Profile{
		ID:                          m.ID,
		UserID:                      m.UserID,
		FirstName:                   m.FirstName,
		LastName:                    m.LastName,
		Bio:                         m.Bio,
		AvatarURL:                   m.AvatarURL,
		Industry:                    m.Industry,
		ExperienceLevel:             m.ExperienceLevel,
		Skills:                      m.Skills,
		HourlyRateCents:             m.HourlyRateCents,
		Timezone:                    m.Timezone,
		Languages:                   m.Languages,
		LinkedInURL:                 m.LinkedInURL,
		GitHubURL:                   m.GitHubURL,
		AverageRating:               m.AverageRating,
		ReviewCount:                 m.ReviewCount,
		NotificationEmail:           m.NotificationEmail,
		NotificationInApp:           m.NotificationInApp,
		NotificationReminders:       m.NotificationReminders,
		NotificationMessages:        m.NotificationMessages,
		NotificationAnnouncements:   m.NotificationAnnouncements,
		IsMentorApproved:            m.IsMentorApproved,
		IsAcceptingMentees:          m.IsAcceptingMentees,
		PurpleBadgeStatus:           m.PurpleBadgeStatus,
		PurpleBadgeActive:           m.PurpleBadgeStatus == "active" && (m.PurpleBadgeExpiresAt == nil || m.PurpleBadgeExpiresAt.After(time.Now().UTC())),
		PurpleBadgeCertURL:          m.PurpleBadgeCertURL,
		PurpleBadgeNotes:            m.PurpleBadgeNotes,
		PurpleBadgePaidAt:           m.PurpleBadgePaidAt,
		PurpleBadgeExpiresAt:        m.PurpleBadgeExpiresAt,
		ProfileCompleteness:         m.ProfileCompleteness,
		UITheme:                     m.UITheme,
		Locale:                      m.Locale,
		IsRTL:                       m.IsRTL,
		CategoryRatingCommunication: m.CategoryRatingCommunication,
		CategoryRatingExpertise:     m.CategoryRatingExpertise,
		CategoryRatingPreparedness:  m.CategoryRatingPreparedness,
		CategoryRatingValue:         m.CategoryRatingValue,
		CreatedAt:                   m.CreatedAt,
		UpdatedAt:                   m.UpdatedAt,
	}
}

func modelToApp(m *models.MentorApplication) *domain.MentorApplication {
	reviewedBy := ""
	if m.ReviewedBy != nil {
		reviewedBy = *m.ReviewedBy
	}
	return &domain.MentorApplication{
		ID:                m.ID,
		UserID:            m.UserID,
		Status:            m.Status,
		Motivation:        m.Motivation,
		ExperienceSummary: m.ExperienceSummary,
		LinkedInURL:       m.LinkedInURL,
		ResumeURL:         m.ResumeURL,
		CurrentRole:       m.CurrentRole,
		Company:           m.Company,
		ReferenceContact:  m.ReferenceContact,
		HourlyRateCents:   m.HourlyRateCents,
		MinNotice:         m.MinNotice,
		WeeklyCommitment:  m.WeeklyCommitment,
		PayoutAccount:     m.PayoutAccount,
		MentoringAreas:    m.MentoringAreas,
		MentoringStyle:    m.MentoringStyle,
		KYCDocumentID:     m.KYCDocumentID,
		ReviewNote:        m.ReviewNote,
		ReviewedBy:        reviewedBy,
		ReviewedAt:        m.ReviewedAt,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}

// ── Streaks, Achievements & GDPR Archive ──────────────────────────────────────

func (r *postgresUserRepository) GetOrCreateStreak(ctx context.Context, userID string) (*domain.StreakDTO, error) {
	var s models.UserStreak
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).First(&s).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s = models.UserStreak{
				UserID:            userID,
				CurrentStreakDays: 0,
				LongestStreakDays: 0,
				TotalSessions:     0,
				UpdatedAt:         time.Now().UTC(),
			}
			if err := r.db.WithContext(ctx).Create(&s).Error; err != nil {
				return nil, err
			}
		} else {
			return nil, err
		}
	}
	return &domain.StreakDTO{
		UserID:            s.UserID,
		CurrentStreakDays: s.CurrentStreakDays,
		LongestStreakDays: s.LongestStreakDays,
		LastActiveDate:    s.LastActiveDate,
		TotalSessions:     s.TotalSessions,
	}, nil
}

func (r *postgresUserRepository) RecordDailyCheckIn(ctx context.Context, userID string) (*domain.StreakDTO, error) {
	streak, err := r.GetOrCreateStreak(ctx, userID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	currentStreak := streak.CurrentStreakDays
	longestStreak := streak.LongestStreakDays

	if streak.LastActiveDate == nil {
		currentStreak = 1
	} else {
		last := time.Date(streak.LastActiveDate.Year(), streak.LastActiveDate.Month(), streak.LastActiveDate.Day(), 0, 0, 0, 0, time.UTC)
		diffDays := int(today.Sub(last).Hours() / 24)
		if diffDays == 1 {
			currentStreak++
		} else if diffDays > 1 {
			currentStreak = 1
		}
	}

	if currentStreak > longestStreak {
		longestStreak = currentStreak
	}

	err = r.db.WithContext(ctx).Model(&models.UserStreak{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"current_streak_days": currentStreak,
			"longest_streak_days": longestStreak,
			"last_active_date":    now,
			"total_sessions":      streak.TotalSessions + 1,
			"updated_at":          now,
		}).Error
	if err != nil {
		return nil, err
	}

	// Auto-unlock achievements if milestones reached
	if currentStreak >= 7 {
		_ = r.UnlockAchievement(ctx, userID, "streak_7_days", "Weekly Warrior", "Maintained a 7-day learning streak", "🔥")
	}
	if currentStreak >= 30 {
		_ = r.UnlockAchievement(ctx, userID, "streak_30_days", "Consistency Legend", "Maintained a 30-day learning streak", "⚡")
	}

	return &domain.StreakDTO{
		UserID:            userID,
		CurrentStreakDays: currentStreak,
		LongestStreakDays: longestStreak,
		LastActiveDate:    &now,
		TotalSessions:     streak.TotalSessions + 1,
	}, nil
}

func (r *postgresUserRepository) GetAchievements(ctx context.Context, userID string) ([]domain.AchievementDTO, error) {
	var rows []models.UserAchievement
	if err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("unlocked_at DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	res := make([]domain.AchievementDTO, len(rows))
	for i, a := range rows {
		res[i] = domain.AchievementDTO{
			ID:          a.ID,
			Slug:        a.Slug,
			Title:       a.Title,
			Description: a.Description,
			IconEmoji:   a.IconEmoji,
			UnlockedAt:  a.UnlockedAt,
		}
	}
	return res, nil
}

func (r *postgresUserRepository) UnlockAchievement(ctx context.Context, userID, slug, title, desc, emoji string) error {
	var existing models.UserAchievement
	err := r.db.WithContext(ctx).Where("user_id = ? AND slug = ?", userID, slug).First(&existing).Error
	if err == nil {
		return nil // already unlocked
	}
	a := models.UserAchievement{
		UserID:      userID,
		Slug:        slug,
		Title:       title,
		Description: desc,
		IconEmoji:   emoji,
		UnlockedAt:  time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Create(&a).Error
}

func (r *postgresUserRepository) ExportUserArchive(ctx context.Context, userID string) (*domain.UserArchiveExport, error) {
	u, err := r.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	p, _ := r.GetProfileByUserID(ctx, userID)
	streak, _ := r.GetOrCreateStreak(ctx, userID)
	achievements, _ := r.GetAchievements(ctx, userID)
	activity, _ := r.GetUserActivity(ctx, userID, 50)

	return &domain.UserArchiveExport{
		ExportedAt:   time.Now().UTC(),
		User:         *u,
		Profile:      p,
		Streak:       streak,
		Achievements: achievements,
		Activities:   activity,
	}, nil
}

const purpleBadgeFeeSettingKey = "purple_badge_fee_cents"

func (r *postgresUserRepository) GetPurpleBadgeFeeCents(ctx context.Context) (int64, error) {
	var setting models.SystemSetting
	if err := r.db.WithContext(ctx).Where("key = ?", purpleBadgeFeeSettingKey).First(&setting).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 4900, nil
		}
		return 0, err
	}
	v, err := strconv.ParseInt(strings.TrimSpace(setting.Value), 10, 64)
	if err != nil || v < 0 {
		return 4900, nil
	}
	return v, nil
}

func (r *postgresUserRepository) SetPurpleBadgeFeeCents(ctx context.Context, feeCents int64) error {
	if feeCents < 0 {
		return errors.New("fee_cents cannot be negative")
	}
	setting := models.SystemSetting{
		Key:         purpleBadgeFeeSettingKey,
		Value:       fmt.Sprintf("%d", feeCents),
		Description: "Fee in cents required from approved mentors to activate/keep their purple verification badge",
		UpdatedAt:   time.Now().UTC(),
	}
	return r.db.WithContext(ctx).Save(&setting).Error
}

func (r *postgresUserRepository) SubmitPurpleBadge(ctx context.Context, userID, certURL, notes string) error {
	return r.db.WithContext(ctx).Model(&models.Profile{}).
		Where("user_id = ?", userID).
		Updates(map[string]interface{}{
			"purple_badge_status":   "pending_review",
			"purple_badge_cert_url": certURL,
			"purple_badge_notes":    notes,
		}).Error
}

func (r *postgresUserRepository) WithdrawPurpleBadge(ctx context.Context, userID string) error {
	return r.db.WithContext(ctx).Model(&models.Profile{}).
		Where("user_id = ? AND purple_badge_status = ?", userID, "pending_review").
		Updates(map[string]interface{}{
			"purple_badge_status":   "none",
			"purple_badge_cert_url": "",
			"purple_badge_notes":    "",
		}).Error
}

func (r *postgresUserRepository) PayPurpleBadge(ctx context.Context, userID string, feeCents int64) error {
	now := time.Now().UTC()
	expires := now.Add(30 * 24 * time.Hour)
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&models.Profile{}).
			Where("user_id = ? AND (purple_badge_status = ? OR (purple_badge_status = ? AND purple_badge_expires_at <= ?))", userID, "approved_unpaid", "active", now).
			Updates(map[string]interface{}{
				"purple_badge_status":         "active",
				"purple_badge_paid_at":        &now,
				"purple_badge_expires_at":     &expires,
				"purple_badge_reminded_at":    nil,
				"purple_badge_fee_paid_cents": feeCents,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("purple badge is not eligible for payment or already active")
		}
		if feeCents > 0 {
			entry := models.LedgerEntry{
				TransactionID: userID,
				AccountID:     userID,
				AccountType:   "platform_commission",
				EntryType:     "credit",
				Amount:        feeCents,
				Currency:      "USD",
				Description:   "Purple Verification Badge (30-day cycle)",
				CreatedAt:     now,
			}
			if err := tx.Create(&entry).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *postgresUserRepository) ListPurpleBadgeRequests(ctx context.Context, status string) ([]domain.PurpleBadgeRequestItem, error) {
	feeCents, _ := r.GetPurpleBadgeFeeCents(ctx)
	type row struct {
		UserID     string
		Email      string
		FirstName  string
		LastName   string
		Status     string
		CertURL    string
		Notes      string
		PaidCents  int64
		PaidAt     *time.Time
		ExpiresAt  *time.Time
		ReviewedAt *time.Time
	}
	q := r.db.WithContext(ctx).
		Table("profiles").
		Select("profiles.user_id, users.email, profiles.first_name, profiles.last_name, profiles.purple_badge_status AS status, profiles.purple_badge_cert_url AS cert_url, profiles.purple_badge_notes AS notes, profiles.purple_badge_fee_paid_cents AS paid_cents, profiles.purple_badge_paid_at AS paid_at, profiles.purple_badge_expires_at AS expires_at, profiles.purple_badge_reviewed_at AS reviewed_at").
		Joins("JOIN users ON users.id = profiles.user_id")
	if status != "" && status != "all" {
		q = q.Where("profiles.purple_badge_status = ?", status)
	} else {
		q = q.Where("profiles.purple_badge_status <> ?", "none")
	}
	var rows []row
	if err := q.Order("profiles.updated_at DESC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	items := make([]domain.PurpleBadgeRequestItem, len(rows))
	for i, rw := range rows {
		items[i] = domain.PurpleBadgeRequestItem{
			UserID:     rw.UserID,
			Email:      rw.Email,
			FirstName:  rw.FirstName,
			LastName:   rw.LastName,
			Status:     rw.Status,
			CertURL:    rw.CertURL,
			Notes:      rw.Notes,
			FeeCents:   feeCents,
			PaidCents:  rw.PaidCents,
			PaidAt:     rw.PaidAt,
			ExpiresAt:  rw.ExpiresAt,
			ReviewedAt: rw.ReviewedAt,
		}
	}
	return items, nil
}

func (r *postgresUserRepository) ReviewPurpleBadge(ctx context.Context, adminID, mentorID, status, notes string) error {
	now := time.Now().UTC()
	updates := map[string]interface{}{
		"purple_badge_status":      status,
		"purple_badge_reviewed_by": adminID,
		"purple_badge_reviewed_at": &now,
	}
	if notes != "" {
		updates["purple_badge_notes"] = notes
	}
	return r.db.WithContext(ctx).Model(&models.Profile{}).
		Where("user_id = ?", mentorID).
		Updates(updates).Error
}
