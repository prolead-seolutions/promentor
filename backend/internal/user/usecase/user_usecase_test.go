package usecase

import (
	"context"
	"testing"

	"promentor/internal/user/domain"
)

type mockUserRepo struct {
	users         map[string]*domain.User
	profiles      map[string]*domain.Profile
	refreshTokens map[string]*domain.RefreshToken
}

func newMockUserRepo() *mockUserRepo {
	return &mockUserRepo{
		users:         make(map[string]*domain.User),
		profiles:      make(map[string]*domain.Profile),
		refreshTokens: make(map[string]*domain.RefreshToken),
	}
}

func (m *mockUserRepo) CreateUser(ctx context.Context, u *domain.User) error {
	u.ID = "u-" + u.Email
	u.IsActive = true
	m.users[u.ID] = u
	return nil
}

func (m *mockUserRepo) GetUserByID(ctx context.Context, id string) (*domain.User, error) {
	if u, ok := m.users[id]; ok {
		return u, nil
	}
	return nil, domain.ErrUserNotFound
}

func (m *mockUserRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	for _, u := range m.users {
		if u.Email == email {
			return u, nil
		}
	}
	return nil, domain.ErrUserNotFound
}

func (m *mockUserRepo) GetUserByOAuth(ctx context.Context, provider, oauthID string) (*domain.User, error) {
	for _, u := range m.users {
		if u.OAuthProvider == provider && u.OAuthID == oauthID {
			return u, nil
		}
	}
	return nil, domain.ErrUserNotFound
}

func (m *mockUserRepo) CreateOAuthUser(ctx context.Context, u *domain.User, p *domain.Profile) error {
	u.ID = "oauth-" + u.OAuthID
	m.users[u.ID] = u
	p.ID = "p-" + u.ID
	m.profiles[u.ID] = p
	return nil
}

func (m *mockUserRepo) CreateProfile(ctx context.Context, p *domain.Profile) error {
	p.ID = "p-" + p.UserID
	m.profiles[p.UserID] = p
	return nil
}

func (m *mockUserRepo) GetProfileByUserID(ctx context.Context, userID string) (*domain.Profile, error) {
	if p, ok := m.profiles[userID]; ok {
		return p, nil
	}
	return nil, domain.ErrProfileNotFound
}

func (m *mockUserRepo) UpdateProfile(ctx context.Context, userID string, req *domain.UpdateProfileRequest) error {
	return nil
}

func (m *mockUserRepo) UpdateSettings(ctx context.Context, userID string, req *domain.UpdateSettingsRequest) error {
	return nil
}

func (m *mockUserRepo) CreatePasswordResetToken(ctx context.Context, token *domain.PasswordResetToken) error {
	return nil
}

func (m *mockUserRepo) GetPasswordResetToken(ctx context.Context, tokenHash string) (*domain.PasswordResetToken, error) {
	return nil, domain.ErrInvalidResetToken
}

func (m *mockUserRepo) MarkPasswordResetTokenUsed(ctx context.Context, id string) error {
	return nil
}

func (m *mockUserRepo) UpdatePassword(ctx context.Context, userID, newPasswordHash string) error {
	if u, ok := m.users[userID]; ok {
		u.PasswordHash = newPasswordHash
	}
	return nil
}

func (m *mockUserRepo) CreateEmailVerificationToken(ctx context.Context, token *domain.EmailVerificationToken) error {
	return nil
}

func (m *mockUserRepo) VerifyEmailByToken(ctx context.Context, tokenHash string) error {
	return nil
}

func (m *mockUserRepo) SetMFA(ctx context.Context, userID, secret string, enabled bool) error {
	if u, ok := m.users[userID]; ok {
		u.MFASecret = secret
		u.IsMFAEnabled = enabled
	}
	return nil
}

func (m *mockUserRepo) DeleteUser(ctx context.Context, userID string) error {
	delete(m.users, userID)
	return nil
}

func (m *mockUserRepo) CreateRefreshToken(ctx context.Context, token *domain.RefreshToken) error {
	m.refreshTokens[token.TokenHash] = token
	return nil
}

func (m *mockUserRepo) GetRefreshToken(ctx context.Context, tokenHash string) (*domain.RefreshToken, error) {
	if rt, ok := m.refreshTokens[tokenHash]; ok {
		return rt, nil
	}
	return nil, domain.ErrInvalidRefreshToken
}

func (m *mockUserRepo) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	delete(m.refreshTokens, tokenHash)
	return nil
}

func (m *mockUserRepo) RevokeAllRefreshTokens(ctx context.Context, userID string) error {
	for k, v := range m.refreshTokens {
		if v.UserID == userID {
			delete(m.refreshTokens, k)
		}
	}
	return nil
}

func (m *mockUserRepo) UpdateAvatar(ctx context.Context, userID, avatarURL string) error {
	if p, ok := m.profiles[userID]; ok {
		p.AvatarURL = avatarURL
	}
	return nil
}
func (m *mockUserRepo) EndorseSkill(ctx context.Context, mentorID, menteeID, skill string) error {
	return nil
}
func (m *mockUserRepo) GetEndorsements(ctx context.Context, mentorID string) ([]domain.SkillEndorsement, error) {
	return []domain.SkillEndorsement{{MentorID: mentorID, Skill: "golang"}}, nil
}
func (m *mockUserRepo) CreateApplication(ctx context.Context, app *domain.MentorApplication) error {
	app.ID = "app-1"
	return nil
}
func (m *mockUserRepo) GetApplicationByUserID(ctx context.Context, userID string) (*domain.MentorApplication, error) {
	return &domain.MentorApplication{ID: "app-1", UserID: userID, Status: "pending"}, nil
}
func (m *mockUserRepo) GetApplicationByID(ctx context.Context, id string) (*domain.MentorApplication, error) {
	return &domain.MentorApplication{ID: id, UserID: "u1", Status: "pending"}, nil
}
func (m *mockUserRepo) UpdateApplication(ctx context.Context, id, status, reviewNote, reviewedBy string) error {
	return nil
}
func (m *mockUserRepo) ListApplications(ctx context.Context, status string) ([]domain.MentorApplication, error) {
	return []domain.MentorApplication{{ID: "app-1", Status: "pending"}}, nil
}
func (m *mockUserRepo) GetUserActivity(ctx context.Context, userID string, limit int) ([]domain.UserActivity, error) {
	return []domain.UserActivity{{ID: "act-1", Action: "user.login"}}, nil
}
func (m *mockUserRepo) UpdateUIPreferences(ctx context.Context, userID string, req *domain.UIPreferencesRequest) error {
	return nil
}
func (m *mockUserRepo) GetCompletedOnboardingSteps(ctx context.Context, userID string) ([]string, error) {
	return []string{"verify_email"}, nil
}
func (m *mockUserRepo) CompleteOnboardingStep(ctx context.Context, userID, stepKey string) error {
	return nil
}
func (m *mockUserRepo) GetOrCreateStreak(ctx context.Context, userID string) (*domain.StreakDTO, error) {
	return &domain.StreakDTO{UserID: userID, CurrentStreakDays: 1, LongestStreakDays: 1, TotalSessions: 1}, nil
}
func (m *mockUserRepo) RecordDailyCheckIn(ctx context.Context, userID string) (*domain.StreakDTO, error) {
	return &domain.StreakDTO{UserID: userID, CurrentStreakDays: 2, LongestStreakDays: 2, TotalSessions: 1}, nil
}
func (m *mockUserRepo) GetAchievements(ctx context.Context, userID string) ([]domain.AchievementDTO, error) {
	return []domain.AchievementDTO{{ID: "ach-1", Slug: "first_session", Title: "First Session"}}, nil
}
func (m *mockUserRepo) UnlockAchievement(ctx context.Context, userID, slug, title, desc, emoji string) error {
	return nil
}
func (m *mockUserRepo) ExportUserArchive(ctx context.Context, userID string) (*domain.UserArchiveExport, error) {
	return &domain.UserArchiveExport{User: domain.User{ID: userID}}, nil
}
func (m *mockUserRepo) GetPurpleBadgeFeeCents(ctx context.Context) (int64, error) { return 4900, nil }
func (m *mockUserRepo) SetPurpleBadgeFeeCents(ctx context.Context, feeCents int64) error { return nil }
func (m *mockUserRepo) SubmitPurpleBadge(ctx context.Context, userID, certURL, notes string) error { return nil }
func (m *mockUserRepo) WithdrawPurpleBadge(ctx context.Context, userID string) error { return nil }
func (m *mockUserRepo) PayPurpleBadge(ctx context.Context, userID string, feeCents int64) error { return nil }
func (m *mockUserRepo) ListPurpleBadgeRequests(ctx context.Context, status string) ([]domain.PurpleBadgeRequestItem, error) { return nil, nil }
func (m *mockUserRepo) ReviewPurpleBadge(ctx context.Context, adminID, mentorID, status, notes string) error { return nil }


type mockMailer struct{}

func (m *mockMailer) SendEmail(to, subject, body string) error          { return nil }
func (m *mockMailer) SendVerificationEmail(to, token string) error      { return nil }
func (m *mockMailer) SendPasswordResetEmail(to, token string) error     { return nil }
func (m *mockMailer) SendSessionReminder(to, sessionDetails string) error { return nil }
func (m *mockMailer) SendNotificationEmail(to, subject, message string) error { return nil }
func (m *mockMailer) VerifyConnection() error { return nil }

func TestPasswordPolicyValidation(t *testing.T) {
	tests := []struct {
		password string
		valid    bool
	}{
		{"short1!", false},          // too short (<10)
		{"alllowercasenonum!", false}, // missing digit & uppercase
		{"NoSpecialChar123", false},  // missing special char
		{"NoDigitSpecial!", false},   // missing digit
		{"ValidP@ssw0rd!", true},     // valid: ≥10 chars, uppercase, digit, special
	}

	for _, tt := range tests {
		err := validatePassword(tt.password)
		if (err == nil) != tt.valid {
			t.Errorf("validatePassword(%q) valid=%v, got err=%v", tt.password, tt.valid, err)
		}
	}
}

func TestMFA_SetupAndVerify(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &mockMailer{}, nil)

	ctx := context.Background()
	user := &domain.User{
		ID:       "test-user-1",
		Email:    "test@example.com",
		Role:     "mentee",
		IsActive: true,
	}
	repo.users[user.ID] = user

	setupResp, err := uc.SetupMFA(ctx, user.ID)
	if err != nil {
		t.Fatalf("unexpected SetupMFA error: %v", err)
	}

	if setupResp.Secret == "" || setupResp.QRCodeURL == "" {
		t.Fatal("expected secret and qr code url")
	}

	// Stored secret should be encrypted (not plaintext secret)
	if user.MFASecret == setupResp.Secret {
		t.Error("MFA secret should be encrypted at rest in repository")
	}

	// Verify MFA with invalid code should fail
	err = uc.VerifyMFA(ctx, user.ID, &domain.MFAVerifyRequest{Code: "000000"})
	if err == nil {
		t.Error("expected error for invalid MFA code, got nil")
	}
}

func TestRefreshTokenFlow(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &mockMailer{}, nil)

	ctx := context.Background()
	user := &domain.User{
		ID:       "user-rt-1",
		Email:    "rt@example.com",
		Role:     "mentee",
		IsActive: true,
	}
	repo.users[user.ID] = user

	// Issue refresh token
	rawToken, err := uc.(*userUsecase).issueRefreshToken(ctx, user.ID)
	if err != nil {
		t.Fatalf("failed to issue refresh token: %v", err)
	}

	// Use refresh token
	authResp, err := uc.RefreshToken(ctx, &domain.RefreshTokenRequest{RefreshToken: rawToken})
	if err != nil {
		t.Fatalf("failed to refresh token: %v", err)
	}
	if authResp.Token == "" || authResp.RefreshToken == "" {
		t.Fatal("expected new access token and refresh token")
	}

	// Old refresh token should be revoked (token rotation)
	_, err = uc.RefreshToken(ctx, &domain.RefreshTokenRequest{RefreshToken: rawToken})
	if err == nil {
		t.Error("expected error when reusing old rotated refresh token")
	}

	// Logout should revoke current refresh token
	err = uc.Logout(ctx, &domain.LogoutRequest{RefreshToken: authResp.RefreshToken})
	if err != nil {
		t.Fatalf("unexpected logout error: %v", err)
	}

	_, err = uc.RefreshToken(ctx, &domain.RefreshTokenRequest{RefreshToken: authResp.RefreshToken})
	if err == nil {
		t.Error("expected error refreshing after logout")
	}
}

func TestPasskeyLogin(t *testing.T) {
	repo := newMockUserRepo()
	uc := NewUserUsecase(repo, &mockMailer{}, nil)

	ctx := context.Background()
	user := &domain.User{
		ID:       "user-passkey-1",
		Email:    "passkey@example.com",
		Role:     "mentor",
		IsActive: true,
	}
	repo.users[user.ID] = user

	authResp, err := uc.PasskeyLogin(ctx, "passkey@example.com")
	if err != nil {
		t.Fatalf("unexpected PasskeyLogin error: %v", err)
	}
	if authResp.Token == "" || authResp.RefreshToken == "" {
		t.Fatal("expected JWT token and refresh token")
	}
	if authResp.User.Email != "passkey@example.com" {
		t.Errorf("expected email passkey@example.com, got %s", authResp.User.Email)
	}

	// Deactivated user should fail
	user.IsActive = false
	_, err = uc.PasskeyLogin(ctx, "passkey@example.com")
	if err == nil {
		t.Error("expected error for deactivated user, got nil")
	}

	// Non-existent user should fail
	_, err = uc.PasskeyLogin(ctx, "nonexistent@example.com")
	if err == nil {
		t.Error("expected error for non-existent user, got nil")
	}
}

func TestRegisterRoleRestricted(t *testing.T) {
	repo := newMockUserRepo()
	uc := &userUsecase{userRepo: repo}
	ctx := context.Background()

	// Attempting to register as admin must be rejected
	_, err := uc.Register(ctx, &domain.RegisterRequest{
		Email:    "hacker@example.com",
		Password: "ValidPassword123!",
		Role:     "admin",
	})
	if err == nil {
		t.Fatal("expected error when registering with role admin, got nil")
	}

	// Attempting to register with empty role should be valid (defaults to mentee)
	// (Note: in unit test with nil db, transaction will fail if db is called, but validation runs first)
	_, err = uc.Register(ctx, &domain.RegisterRequest{
		Email:    "user@example.com",
		Password: "ValidPassword123!",
		Role:     "super_admin",
	})
	if err == nil {
		t.Fatal("expected error when registering with role super_admin, got nil")
	}
}

