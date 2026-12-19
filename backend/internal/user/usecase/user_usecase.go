package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"promentor/internal/user/domain"
	"promentor/internal/user/repository"
	"promentor/pkg/auth"
	"promentor/pkg/config"
	"promentor/pkg/email"
	"promentor/pkg/encryption"
	"promentor/pkg/logger"
	"promentor/pkg/models"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type userUsecase struct {
	userRepo domain.UserRepository
	mailer   email.Mailer
	db       *gorm.DB
}

func NewUserUsecase(r domain.UserRepository, m email.Mailer, db *gorm.DB) domain.UserUsecase {
	return &userUsecase{
		userRepo: r,
		mailer:   m,
		db:       db,
	}
}

func (u *userUsecase) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
	if req.Email == "" || req.Password == "" {
		return nil, errors.New("email and password are required")
	}

	if err := validatePassword(req.Password); err != nil {
		return nil, err
	}

	role := req.Role
	if role == "" {
		role = "mentee"
	}
	if role != "mentee" && role != "mentor" {
		return nil, errors.New("invalid role: registration only allows 'mentee' or 'mentor'")
	}

	emailAddr := strings.ToLower(strings.TrimSpace(req.Email))

	publishedTermsVersions := map[string]bool{
		"2026.12": true,
	}
	termsVersion := strings.TrimSpace(req.TermsVersion)
	if termsVersion != "" && !publishedTermsVersions[termsVersion] {
		return nil, fmt.Errorf("%w: unsupported terms_version", ErrAppValidation)
	}
	var termsAcceptedAt *time.Time
	if termsVersion != "" {
		now := time.Now().UTC()
		if req.TermsAcceptedAt != "" {
			if parsed, pErr := time.Parse(time.RFC3339, req.TermsAcceptedAt); pErr == nil {
				utc := parsed.UTC()
				now = utc
			}
		}
		termsAcceptedAt = &now
	}

	existing, _ := u.userRepo.GetUserByEmail(ctx, emailAddr)
	if existing != nil {
		_ = u.mailer.SendEmail(
			existing.Email,
			"You already have a ProMentor account",
			"Someone tried to register on ProMentor with this email address. You already have an account—please sign in or reset your password if needed.",
		)
		return existing, nil
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &domain.User{
		Email:           emailAddr,
		PasswordHash:    string(hashedPassword),
		Role:            role,
		TermsVersion:    termsVersion,
		TermsAcceptedAt: termsAcceptedAt,
	}

	profile := &domain.Profile{
		FirstName: strings.TrimSpace(req.FirstName),
		LastName:  strings.TrimSpace(req.LastName),
	}

	err = u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewPostgresUserRepository(tx)
		if err := txRepo.CreateUser(ctx, user); err != nil {
			return err
		}
		profile.UserID = user.ID
		return txRepo.CreateProfile(ctx, profile)
	})
	if err != nil {
		return nil, err
	}

	_ = u.SendEmailVerification(ctx, user.ID)

	return user, nil
}

func (u *userUsecase) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthResponse, error) {
	emailAddr := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := u.userRepo.GetUserByEmail(ctx, emailAddr)
	if err != nil {
		return nil, errors.New("invalid email or password")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, errors.New("invalid email or password")
	}

	appEnv := strings.ToLower(config.Get("APP_ENV", "development"))
	isProdOrStaging := appEnv == "production" || appEnv == "prod" || appEnv == "staging" || appEnv == "stage"
	requireVerification := (config.Get("REQUIRE_EMAIL_VERIFICATION", "false") == "true" || isProdOrStaging) &&
		config.Get("ENABLE_TEST_RESET", "false") != "true"
	if requireVerification && user.EmailVerifiedAt == nil && user.Role != "admin" {
		return nil, errors.New("email address is not verified; please verify your email before logging in")
	}

	// MFA Check
	if user.IsMFAEnabled {
		if req.MFACode == "" {
			return &domain.AuthResponse{
				RequiresMFA: true,
			}, nil
		}
		// Decrypt secret at rest (Gap 3)
		decryptedSecret := user.MFASecret
		if decrypted, err := encryption.Decrypt(user.MFASecret); err == nil && decrypted != "" {
			decryptedSecret = decrypted
		}
		if !verifyTOTP(decryptedSecret, req.MFACode) {
			return nil, domain.ErrInvalidMFACode
		}
	}

	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, err := u.issueRefreshToken(ctx, user.ID)
	if err != nil {
		logger.Log.Warn("failed to issue refresh token", zap.Error(err))
	}

	profile, _ := u.userRepo.GetProfileByUserID(ctx, user.ID)
	u.enrichUserWithProfile(ctx, user, profile)

	return &domain.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         user,
		Profile:      profile,
	}, nil
}

func (u *userUsecase) RefreshToken(ctx context.Context, req *domain.RefreshTokenRequest) (*domain.AuthResponse, error) {
	if req.RefreshToken == "" {
		return nil, domain.ErrInvalidRefreshToken
	}

	tokenHash := hashToken(req.RefreshToken)
	rt, err := u.userRepo.GetRefreshToken(ctx, tokenHash)
	if err != nil || rt.ExpiresAt.Before(time.Now().UTC()) {
		return nil, domain.ErrInvalidRefreshToken
	}

	user, err := u.userRepo.GetUserByID(ctx, rt.UserID)
	if err != nil {
		return nil, err
	}
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Revoke old refresh token (token rotation)
	_ = u.userRepo.RevokeRefreshToken(ctx, tokenHash)

	newToken, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	newRefreshToken, err := u.issueRefreshToken(ctx, user.ID)
	if err != nil {
		return nil, err
	}

	profile, _ := u.userRepo.GetProfileByUserID(ctx, user.ID)
	u.enrichUserWithProfile(ctx, user, profile)

	return &domain.AuthResponse{
		Token:        newToken,
		RefreshToken: newRefreshToken,
		User:         user,
		Profile:      profile,
	}, nil
}

func (u *userUsecase) Logout(ctx context.Context, req *domain.LogoutRequest) error {
	if req.RefreshToken == "" {
		return nil
	}
	tokenHash := hashToken(req.RefreshToken)
	return u.userRepo.RevokeRefreshToken(ctx, tokenHash)
}

func (u *userUsecase) OAuthLogin(ctx context.Context, req *domain.OAuthLoginRequest) (*domain.AuthResponse, error) {
	provider := strings.ToLower(strings.TrimSpace(req.Provider))
	req.Provider = provider

	// Only accept server-verified OAuth assertions; never trust client-supplied OAuthID/Email.
	switch provider {
	case "google":
		var gInfo *googleTokenInfo
		var err error
		if req.IDToken != "" {
			gInfo, err = verifyGoogleIDToken(ctx, req.IDToken)
		} else if req.Code != "" {
			gInfo, err = exchangeGoogleAuthCode(ctx, req.Code)
		} else {
			return nil, errors.New("google id_token or code is required")
		}
		if err != nil || gInfo == nil || gInfo.Sub == "" {
			return nil, errors.New("google authentication failed")
		}
		if strings.EqualFold(gInfo.EmailVerified, "false") || gInfo.Email == "" {
			return nil, errors.New("google account email must be verified")
		}
		req.OAuthID = gInfo.Sub
		req.Email = gInfo.Email
		if gInfo.GivenName != "" {
			req.FirstName = gInfo.GivenName
		}
		if gInfo.FamilyName != "" {
			req.LastName = gInfo.FamilyName
		}
	default:
		return nil, errors.New("unsupported or unconfigured OAuth provider")
	}

	if req.Provider == "" || req.OAuthID == "" {
		return nil, errors.New("provider and oauth_id are required")
	}

	user, err := u.userRepo.GetUserByOAuth(ctx, req.Provider, req.OAuthID)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		return nil, err
	}

	if user == nil {
		emailAddr := strings.ToLower(strings.TrimSpace(req.Email))
		if emailAddr == "" {
			emailAddr = fmt.Sprintf("%s_%s@oauth.promentor.internal", req.Provider, req.OAuthID)
		}

		existing, _ := u.userRepo.GetUserByEmail(ctx, emailAddr)
		if existing != nil {
			// Do not silently hijack an unverified or privileged account; only link verified non-admin accounts
			// when the OAuth provider itself has verified the email.
			if existing.Role == "admin" || existing.Role == "super_admin" {
				return nil, errors.New("admin accounts cannot be linked via OAuth")
			}
			user = existing
			now := time.Now().UTC()
			_ = u.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", user.ID).Updates(map[string]interface{}{
				"oauth_provider":    req.Provider,
				"oauth_id":          req.OAuthID,
				"email_verified_at": &now,
				"updated_at":        now,
			}).Error
		} else {
			role := req.Role
			if role != "mentor" {
				role = "mentee"
			}

			user = &domain.User{
				Email:         emailAddr,
				OAuthProvider: req.Provider,
				OAuthID:       req.OAuthID,
				Role:          role,
				IsActive:      true,
			}

			profile := &domain.Profile{
				FirstName: req.FirstName,
				LastName:  req.LastName,
			}

			if err := u.userRepo.CreateOAuthUser(ctx, user, profile); err != nil {
				return nil, err
			}
		}
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, _ := u.issueRefreshToken(ctx, user.ID)

	profile, _ := u.userRepo.GetProfileByUserID(ctx, user.ID)
	u.enrichUserWithProfile(ctx, user, profile)

	return &domain.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         user,
		Profile:      profile,
	}, nil
}

func (u *userUsecase) PasskeyLogin(ctx context.Context, email string) (*domain.AuthResponse, error) {
	emailAddr := strings.ToLower(strings.TrimSpace(email))
	user, err := u.userRepo.GetUserByEmail(ctx, emailAddr)
	if err != nil {
		return nil, errors.New("user not found")
	}
	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	token, err := auth.GenerateToken(user.ID, user.Role)
	if err != nil {
		return nil, err
	}

	refreshToken, err := u.issueRefreshToken(ctx, user.ID)
	if err != nil {
		logger.Log.Warn("failed to issue refresh token for passkey login", zap.Error(err))
	}

	profile, _ := u.userRepo.GetProfileByUserID(ctx, user.ID)
	u.enrichUserWithProfile(ctx, user, profile)

	return &domain.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         user,
		Profile:      profile,
	}, nil
}

func (u *userUsecase) SwitchRole(ctx context.Context, userID, targetRole string) (*domain.AuthResponse, error) {
	targetRole = strings.ToLower(strings.TrimSpace(targetRole))
	if targetRole != "mentee" && targetRole != "mentor" && targetRole != "admin" {
		return nil, errors.New("invalid target role")
	}

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// Only existing administrators can switch to admin role
	if targetRole == "admin" && user.Role != "admin" && user.Role != "super_admin" {
		return nil, errors.New("unauthorized: cannot elevate to admin role")
	}

	user.Role = targetRole
	if u.db != nil {
		_ = u.db.WithContext(ctx).Model(&models.User{}).Where("id = ?", userID).Update("role", targetRole).Error
	}

	token, err := auth.GenerateToken(user.ID, targetRole)
	if err != nil {
		return nil, err
	}

	refreshToken, err := u.issueRefreshToken(ctx, user.ID)
	if err != nil {
		logger.Log.Warn("failed to issue refresh token for role switch", zap.Error(err))
	}

	profile, _ := u.userRepo.GetProfileByUserID(ctx, user.ID)
	u.enrichUserWithProfile(ctx, user, profile)

	return &domain.AuthResponse{
		Token:        token,
		RefreshToken: refreshToken,
		User:         user,
		Profile:      profile,
	}, nil
}

func (u *userUsecase) enrichUserWithProfile(ctx context.Context, user *domain.User, prof *domain.Profile) {
	if user == nil {
		return
	}
	profile := prof
	if profile == nil {
		profile, _ = u.userRepo.GetProfileByUserID(ctx, user.ID)
	}
	if profile != nil {
		user.FirstName = profile.FirstName
		user.LastName = profile.LastName
		user.AvatarURL = profile.AvatarURL
		user.Industry = profile.Industry
		user.ExperienceLevel = profile.ExperienceLevel
		user.IsMentorApproved = profile.IsMentorApproved
		user.PurpleBadgeActive = profile.PurpleBadgeActive
		user.ProfileComplete = profile.ProfileCompleteness >= 50 || (profile.FirstName != "" && (profile.Bio != "" || profile.Industry != ""))
	}
	if app, err := u.userRepo.GetApplicationByUserID(ctx, user.ID); err == nil && app != nil {
		user.HasMentorApplication = true
		user.ApplicationStatus = app.Status
	}
}

func (u *userUsecase) GetMe(ctx context.Context, userID string) (*domain.User, error) {
	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	u.enrichUserWithProfile(ctx, user, nil)
	return user, nil
}

func (u *userUsecase) GetProfile(ctx context.Context, userID string) (*domain.Profile, error) {
	return u.userRepo.GetProfileByUserID(ctx, userID)
}

func (u *userUsecase) UpdateProfile(ctx context.Context, userID string, req *domain.UpdateProfileRequest) error {
	return u.userRepo.UpdateProfile(ctx, userID, req)
}

func (u *userUsecase) UpdateSettings(ctx context.Context, userID string, req *domain.UpdateSettingsRequest) error {
	return u.userRepo.UpdateSettings(ctx, userID, req)
}

var (
	resetRateMu       sync.Mutex
	resetRateAttempts = make(map[string][]time.Time)
)

func allowResetForEmail(email string) bool {
	resetRateMu.Lock()
	defer resetRateMu.Unlock()
	now := time.Now().UTC()
	cutoff := now.Add(-15 * time.Minute)
	var recent []time.Time
	for _, t := range resetRateAttempts[email] {
		if t.After(cutoff) {
			recent = append(recent, t)
		}
	}
	if len(recent) >= 3 {
		resetRateAttempts[email] = recent
		return false
	}
	resetRateAttempts[email] = append(recent, now)
	return true
}

func (u *userUsecase) ForgotPassword(ctx context.Context, req *domain.ForgotPasswordRequest) (string, error) {
	emailAddr := strings.ToLower(strings.TrimSpace(req.Email))
	if emailAddr == "" || !allowResetForEmail(emailAddr) {
		return "", nil
	}
	user, err := u.userRepo.GetUserByEmail(ctx, emailAddr)
	if err != nil {
		return "", nil
	}

	rawTokenBytes := make([]byte, 32)
	if _, err := rand.Read(rawTokenBytes); err != nil {
		return "", err
	}
	rawToken := hex.EncodeToString(rawTokenBytes)
	tokenHash := hashToken(rawToken)

	resetToken := &domain.PasswordResetToken{
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(30 * time.Minute),
		CreatedAt: time.Now().UTC(),
	}

	if err := u.userRepo.CreatePasswordResetToken(ctx, resetToken); err != nil {
		return "", err
	}

	_ = u.mailer.SendPasswordResetEmail(user.Email, rawToken)
	return rawToken, nil
}

func (u *userUsecase) ResetPassword(ctx context.Context, req *domain.ResetPasswordRequest) error {
	if err := validatePassword(req.NewPassword); err != nil {
		return err
	}

	tokenHash := hashToken(req.Token)
	resetToken, err := u.userRepo.GetPasswordResetToken(ctx, tokenHash)
	if err != nil || resetToken.UsedAt != nil || resetToken.ExpiresAt.Before(time.Now().UTC()) {
		return domain.ErrInvalidResetToken
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	return u.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := repository.NewPostgresUserRepository(tx)
		if err := txRepo.UpdatePassword(ctx, resetToken.UserID, string(hashedPassword)); err != nil {
			return err
		}
		_ = txRepo.RevokeAllRefreshTokens(ctx, resetToken.UserID)
		now := time.Now().UTC()
		_ = tx.Model(&domain.PasswordResetToken{}).Where("user_id = ? AND used_at IS NULL", resetToken.UserID).Update("used_at", now).Error
		return txRepo.MarkPasswordResetTokenUsed(ctx, resetToken.ID)
	})
}

func (u *userUsecase) ChangePassword(ctx context.Context, userID string, req *domain.ChangePasswordRequest) error {
	if err := validatePassword(req.NewPassword); err != nil {
		return err
	}

	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)); err != nil {
		return domain.ErrWrongCurrentPassword
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	if err := u.userRepo.UpdatePassword(ctx, userID, string(hashedPassword)); err != nil {
		return err
	}

	_ = u.userRepo.RevokeAllRefreshTokens(ctx, userID)
	if u.db != nil {
		now := time.Now().UTC()
		_ = u.db.WithContext(ctx).Model(&domain.PasswordResetToken{}).Where("user_id = ? AND used_at IS NULL", userID).Update("used_at", now).Error
	}
	return nil
}

func (u *userUsecase) SetupMFA(ctx context.Context, userID string) (*domain.MFASetupResponse, error) {
	secretBytes := make([]byte, 20)
	if _, err := rand.Read(secretBytes); err != nil {
		return nil, err
	}
	secret := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(secretBytes)

	// Gap 3: Encrypt MFA secret at rest
	encryptedSecret, err := encryption.Encrypt(secret)
	if err != nil {
		encryptedSecret = secret
	}

	if err := u.userRepo.SetMFA(ctx, userID, encryptedSecret, false); err != nil {
		return nil, err
	}

	qrURL := fmt.Sprintf("otpauth://totp/ProMentor:%s?secret=%s&issuer=ProMentor", userID, secret)
	return &domain.MFASetupResponse{
		Secret:    secret,
		QRCodeURL: qrURL,
	}, nil
}

func (u *userUsecase) VerifyMFA(ctx context.Context, userID string, req *domain.MFAVerifyRequest) error {
	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	decryptedSecret := user.MFASecret
	if decrypted, err := encryption.Decrypt(user.MFASecret); err == nil && decrypted != "" {
		decryptedSecret = decrypted
	}

	if !verifyTOTP(decryptedSecret, req.Code) {
		return domain.ErrInvalidMFACode
	}

	return u.userRepo.SetMFA(ctx, userID, user.MFASecret, true)
}

func (u *userUsecase) SendEmailVerification(ctx context.Context, userID string) error {
	user, err := u.userRepo.GetUserByID(ctx, userID)
	if err != nil {
		return err
	}

	rawTokenBytes := make([]byte, 32)
	if _, err := rand.Read(rawTokenBytes); err != nil {
		return err
	}
	rawToken := hex.EncodeToString(rawTokenBytes)
	tokenHash := hashToken(rawToken)

	token := &domain.EmailVerificationToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
		CreatedAt: time.Now().UTC(),
	}

	if err := u.userRepo.CreateEmailVerificationToken(ctx, token); err != nil {
		return err
	}

	return u.mailer.SendVerificationEmail(user.Email, rawToken)
}

func (u *userUsecase) ResendVerificationByEmail(ctx context.Context, email string) error {
	emailAddr := strings.ToLower(strings.TrimSpace(email))
	if emailAddr == "" || !allowResetForEmail("verify:"+emailAddr) {
		return nil
	}
	user, err := u.userRepo.GetUserByEmail(ctx, emailAddr)
	if err != nil || user == nil || user.EmailVerifiedAt != nil {
		return nil // Prevent email enumeration
	}
	return u.SendEmailVerification(ctx, user.ID)
}

func (u *userUsecase) VerifyEmail(ctx context.Context, req *domain.VerifyEmailRequest) error {
	tokenHash := hashToken(req.Token)
	return u.userRepo.VerifyEmailByToken(ctx, tokenHash)
}

func (u *userUsecase) DeleteAccount(ctx context.Context, userID string) error {
	return u.userRepo.DeleteUser(ctx, userID)
}

func (u *userUsecase) issueRefreshToken(ctx context.Context, userID string) (string, error) {
	rawTokenBytes := make([]byte, 32)
	if _, err := rand.Read(rawTokenBytes); err != nil {
		return "", err
	}
	rawToken := hex.EncodeToString(rawTokenBytes)
	tokenHash := hashToken(rawToken)

	rt := &domain.RefreshToken{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().UTC().Add(30 * 24 * time.Hour), // 30 days
		CreatedAt: time.Now().UTC(),
	}
	if err := u.userRepo.CreateRefreshToken(ctx, rt); err != nil {
		return "", err
	}
	return rawToken, nil
}

func (u *userUsecase) UpdateAvatar(ctx context.Context, userID, avatarURL string) error {
	return u.userRepo.UpdateAvatar(ctx, userID, avatarURL)
}

func (u *userUsecase) EndorseSkill(ctx context.Context, mentorID, menteeID, skill string) error {
	if skill == "" {
		return errors.New("skill is required")
	}
	return u.userRepo.EndorseSkill(ctx, mentorID, menteeID, skill)
}

var (
	ErrAppValidation = errors.New("validation_error")
)

func (u *userUsecase) SubmitMentorApplication(ctx context.Context, userID string, req *domain.ApplyMentorRequest) (*domain.MentorApplication, error) {
	if strings.TrimSpace(req.Motivation) == "" {
		return nil, fmt.Errorf("%w: motivation is required", ErrAppValidation)
	}
	if strings.TrimSpace(req.LinkedInURL) == "" {
		return nil, fmt.Errorf("%w: linkedin_url is required", ErrAppValidation)
	}
	if strings.TrimSpace(req.ReferenceContact) == "" {
		return nil, fmt.Errorf("%w: reference_contact is required", ErrAppValidation)
	}
	if strings.TrimSpace(req.PayoutAccount) == "" {
		return nil, fmt.Errorf("%w: payout_account is required", ErrAppValidation)
	}
	app := &domain.MentorApplication{
		UserID:            userID,
		Motivation:        strings.TrimSpace(req.Motivation),
		ExperienceSummary: strings.TrimSpace(req.ExperienceSummary),
		LinkedInURL:       strings.TrimSpace(req.LinkedInURL),
		ResumeURL:         strings.TrimSpace(req.ResumeURL),
		CurrentRole:       strings.TrimSpace(req.CurrentRole),
		Company:           strings.TrimSpace(req.Company),
		ReferenceContact:  strings.TrimSpace(req.ReferenceContact),
		HourlyRateCents:   req.HourlyRateCents,
		MinNotice:         strings.TrimSpace(req.MinNotice),
		WeeklyCommitment:  strings.TrimSpace(req.WeeklyCommitment),
		PayoutAccount:     strings.TrimSpace(req.PayoutAccount),
		MentoringAreas:    strings.TrimSpace(req.MentoringAreas),
		MentoringStyle:    strings.TrimSpace(req.MentoringStyle),
		KYCDocumentID:     strings.TrimSpace(req.KYCDocumentID),
		Status:            "pending",
	}
	if err := u.userRepo.CreateApplication(ctx, app); err != nil {
		return nil, err
	}
	return app, nil
}

func (u *userUsecase) GetMyApplication(ctx context.Context, userID string) (*domain.MentorApplication, error) {
	return u.userRepo.GetApplicationByUserID(ctx, userID)
}

func (u *userUsecase) ReviewMentorApplication(ctx context.Context, adminID, appID string, req *domain.ReviewApplicationRequest) error {
	if req.Status != "approved" && req.Status != "rejected" {
		return errors.New("status must be 'approved' or 'rejected'")
	}
	return u.userRepo.UpdateApplication(ctx, appID, req.Status, req.ReviewNote, adminID)
}

func (u *userUsecase) ListMentorApplications(ctx context.Context, status string) ([]domain.MentorApplication, error) {
	return u.userRepo.ListApplications(ctx, status)
}

func (u *userUsecase) GetUserActivity(ctx context.Context, userID string) ([]domain.UserActivity, error) {
	return u.userRepo.GetUserActivity(ctx, userID, 30)
}

func (u *userUsecase) UpdateUIPreferences(ctx context.Context, userID string, req *domain.UIPreferencesRequest) error {
	return u.userRepo.UpdateUIPreferences(ctx, userID, req)
}

func (u *userUsecase) GetOnboardingChecklist(ctx context.Context, userID string) (*domain.OnboardingChecklist, error) {
	completedList, err := u.userRepo.GetCompletedOnboardingSteps(ctx, userID)
	if err != nil {
		return nil, err
	}
	completedMap := make(map[string]bool)
	for _, k := range completedList {
		completedMap[k] = true
	}

	canonicalSteps := []struct {
		key   string
		title string
	}{
		{"verify_email", "Verify your email address"},
		{"complete_profile", "Complete your profile information"},
		{"browse_mentors", "Browse mentors in your industry"},
		{"book_first_session", "Book your first mentorship session"},
	}

	steps := make([]domain.OnboardingStepDTO, 0, len(canonicalSteps))
	completedCount := 0
	for _, cs := range canonicalSteps {
		done := completedMap[cs.key]
		if done {
			completedCount++
		}
		steps = append(steps, domain.OnboardingStepDTO{
			StepKey:   cs.key,
			Title:     cs.title,
			Completed: done,
		})
	}

	return &domain.OnboardingChecklist{
		UserID:         userID,
		TotalSteps:     len(canonicalSteps),
		CompletedSteps: completedCount,
		Steps:          steps,
	}, nil
}

func (u *userUsecase) CompleteOnboardingStep(ctx context.Context, userID, stepKey string) error {
	return u.userRepo.CompleteOnboardingStep(ctx, userID, stepKey)
}

// RFC 6238 TOTP computation
func verifyTOTP(secretBase32, code string) bool {
	if secretBase32 == "" || len(code) != 6 {
		return false
	}
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.ToUpper(secretBase32))
	if err != nil {
		return false
	}

	now := time.Now().Unix() / 30
	// Allow 1-step clock skew forward/backward
	for step := now - 1; step <= now+1; step++ {
		buf := make([]byte, 8)
		binary.BigEndian.PutUint64(buf, uint64(step))

		mac := hmac.New(sha1.New, key)
		mac.Write(buf)
		sum := mac.Sum(nil)

		offset := sum[len(sum)-1] & 0x0f
		binaryCode := (int(sum[offset])&0x7f)<<24 |
			(int(sum[offset+1])&0xff)<<16 |
			(int(sum[offset+2])&0xff)<<8 |
			(int(sum[offset+3]) & 0xff)

		otp := fmt.Sprintf("%06d", binaryCode%1000000)
		if otp == code {
			return true
		}
	}
	return false
}

func hashToken(token string) string {
	h := sha256.Sum256([]byte(token))
	return hex.EncodeToString(h[:])
}

// Gap 2: NIST/OWASP guidance password validation: ≥10 chars, digit, uppercase, special character.
func validatePassword(pw string) error {
	if len(pw) < 10 {
		return errors.New("password must be at least 10 characters")
	}
	var hasDigit, hasUpper, hasSpecial bool
	for _, c := range pw {
		switch {
		case unicode.IsDigit(c):
			hasDigit = true
		case unicode.IsUpper(c):
			hasUpper = true
		case !unicode.IsLetter(c) && !unicode.IsDigit(c) && !unicode.IsSpace(c):
			hasSpecial = true
		}
	}
	if !hasDigit {
		return errors.New("password must contain at least one digit")
	}
	if !hasUpper {
		return errors.New("password must contain at least one uppercase letter")
	}
	if !hasSpecial {
		return errors.New("password must contain at least one special character (e.g. !@#$%)")
	}
	return nil
}

// ── Streaks, Achievements & GDPR Archive ──────────────────────────────────────

func (u *userUsecase) GetStreak(ctx context.Context, userID string) (*domain.StreakDTO, error) {
	return u.userRepo.GetOrCreateStreak(ctx, userID)
}

func (u *userUsecase) RecordDailyCheckIn(ctx context.Context, userID string) (*domain.StreakDTO, error) {
	return u.userRepo.RecordDailyCheckIn(ctx, userID)
}

func (u *userUsecase) GetAchievements(ctx context.Context, userID string) ([]domain.AchievementDTO, error) {
	return u.userRepo.GetAchievements(ctx, userID)
}

func (u *userUsecase) ExportUserArchive(ctx context.Context, userID string) (*domain.UserArchiveExport, error) {
	return u.userRepo.ExportUserArchive(ctx, userID)
}

// ── Google OAuth Helpers ──────────────────────────────────────────────────────

type googleTokenInfo struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified string `json:"email_verified"`
	Name          string `json:"name"`
	GivenName     string `json:"given_name"`
	FamilyName    string `json:"family_name"`
	Picture       string `json:"picture"`
	Aud           string `json:"aud"`
}

func verifyGoogleIDToken(ctx context.Context, idToken string) (*googleTokenInfo, error) {
	client := &http.Client{Timeout: 5 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://oauth2.googleapis.com/tokeninfo?id_token="+url.QueryEscape(idToken), nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google tokeninfo returned status: %d", resp.StatusCode)
	}

	var info googleTokenInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}
	if info.Sub == "" {
		return nil, errors.New("invalid google token: missing sub")
	}
	return &info, nil
}

func exchangeGoogleAuthCode(ctx context.Context, code string) (*googleTokenInfo, error) {
	clientID := config.Get("GOOGLE_CLIENT_ID", "")
	clientSecret := config.Get("GOOGLE_CLIENT_SECRET", "")
	redirectURI := config.GoogleCallbackURI()

	if clientID == "" || clientSecret == "" {
		log.Printf("[OAuth Warning] Google OAuth credentials are not configured in environment")
		return nil, errors.New("google sign-in is temporarily unavailable")
	}

	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", clientID)
	data.Set("client_secret", clientSecret)
	data.Set("redirect_uri", redirectURI)
	data.Set("grant_type", "authorization_code")

	client := &http.Client{Timeout: 8 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://oauth2.googleapis.com/token", strings.NewReader(data.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var tokenResp struct {
		IDToken     string `json:"id_token"`
		AccessToken string `json:"access_token"`
		Error       string `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}
	if tokenResp.Error != "" {
		return nil, fmt.Errorf("google oauth token error: %s", tokenResp.Error)
	}
	if tokenResp.IDToken != "" {
		return verifyGoogleIDToken(ctx, tokenResp.IDToken)
	}
	return nil, errors.New("failed to retrieve id_token from google oauth response")
}

func (u *userUsecase) GetMyPurpleBadge(ctx context.Context, userID string) (*domain.PurpleBadgeStatusDTO, error) {
	prof, err := u.userRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	feeCents, err := u.userRepo.GetPurpleBadgeFeeCents(ctx)
	if err != nil {
		feeCents = 4900
	}
	status := prof.PurpleBadgeStatus
	if status == "" {
		status = "none"
	}
	active := status == "active" && (prof.PurpleBadgeExpiresAt == nil || prof.PurpleBadgeExpiresAt.After(time.Now().UTC()))
	return &domain.PurpleBadgeStatusDTO{
		Status:    status,
		Active:    active,
		CertURL:   prof.PurpleBadgeCertURL,
		Notes:     prof.PurpleBadgeNotes,
		FeeCents:  feeCents,
		PaidAt:    prof.PurpleBadgePaidAt,
		ExpiresAt: prof.PurpleBadgeExpiresAt,
	}, nil
}

func (u *userUsecase) SubmitPurpleBadge(ctx context.Context, userID string, req *domain.SubmitPurpleBadgeRequest) (*domain.PurpleBadgeStatusDTO, error) {
	if strings.TrimSpace(req.CertURL) == "" {
		return nil, errors.New("certification document or URL is required")
	}
	if err := u.userRepo.SubmitPurpleBadge(ctx, userID, strings.TrimSpace(req.CertURL), strings.TrimSpace(req.Notes)); err != nil {
		return nil, err
	}
	return u.GetMyPurpleBadge(ctx, userID)
}

func (u *userUsecase) WithdrawPurpleBadge(ctx context.Context, userID string) (*domain.PurpleBadgeStatusDTO, error) {
	if err := u.userRepo.WithdrawPurpleBadge(ctx, userID); err != nil {
		return nil, err
	}
	return u.GetMyPurpleBadge(ctx, userID)
}

func (u *userUsecase) PayPurpleBadge(ctx context.Context, userID string) (*domain.PurpleBadgeStatusDTO, error) {
	prof, err := u.userRepo.GetProfileByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	expired := prof.PurpleBadgeStatus == "active" && prof.PurpleBadgeExpiresAt != nil && !prof.PurpleBadgeExpiresAt.After(time.Now().UTC())
	if prof.PurpleBadgeStatus != "approved_unpaid" && !expired {
		return nil, errors.New("purple verification badge must be approved by admin or expired before payment")
	}
	feeCents, err := u.userRepo.GetPurpleBadgeFeeCents(ctx)
	if err != nil {
		return nil, err
	}
	if err := u.userRepo.PayPurpleBadge(ctx, userID, feeCents); err != nil {
		return nil, err
	}
	return u.GetMyPurpleBadge(ctx, userID)
}

func (u *userUsecase) ListPurpleBadgeRequests(ctx context.Context, status string) ([]domain.PurpleBadgeRequestItem, error) {
	return u.userRepo.ListPurpleBadgeRequests(ctx, status)
}

func (u *userUsecase) ReviewPurpleBadge(ctx context.Context, adminID, mentorID string, req *domain.ReviewPurpleBadgeRequest) error {
	status := "rejected"
	if strings.ToLower(strings.TrimSpace(req.Action)) == "approve" {
		status = "approved_unpaid"
	} else if strings.ToLower(strings.TrimSpace(req.Action)) != "reject" {
		return errors.New("action must be approve or reject")
	}
	return u.userRepo.ReviewPurpleBadge(ctx, adminID, mentorID, status, strings.TrimSpace(req.Notes))
}

func (u *userUsecase) GetPurpleBadgeFee(ctx context.Context) (int64, error) {
	return u.userRepo.GetPurpleBadgeFeeCents(ctx)
}

func (u *userUsecase) SetPurpleBadgeFee(ctx context.Context, feeCents int64) error {
	return u.userRepo.SetPurpleBadgeFeeCents(ctx, feeCents)
}

