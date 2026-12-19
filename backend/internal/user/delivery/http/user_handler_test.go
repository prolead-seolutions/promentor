package http

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"promentor/internal/user/domain"
	"promentor/pkg/middleware"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockUserUsecase struct {
	mock.Mock
}

func (m *mockUserUsecase) Register(ctx context.Context, req *domain.RegisterRequest) (*domain.User, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserUsecase) Login(ctx context.Context, req *domain.LoginRequest) (*domain.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AuthResponse), args.Error(1)
}

func (m *mockUserUsecase) RefreshToken(ctx context.Context, req *domain.RefreshTokenRequest) (*domain.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AuthResponse), args.Error(1)
}

func (m *mockUserUsecase) Logout(ctx context.Context, req *domain.LogoutRequest) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockUserUsecase) OAuthLogin(ctx context.Context, req *domain.OAuthLoginRequest) (*domain.AuthResponse, error) {
	args := m.Called(ctx, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AuthResponse), args.Error(1)
}

func (m *mockUserUsecase) PasskeyLogin(ctx context.Context, email string) (*domain.AuthResponse, error) {
	args := m.Called(ctx, email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AuthResponse), args.Error(1)
}

func (m *mockUserUsecase) GetMe(ctx context.Context, userID string) (*domain.User, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.User), args.Error(1)
}

func (m *mockUserUsecase) GetProfile(ctx context.Context, userID string) (*domain.Profile, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Profile), args.Error(1)
}

func (m *mockUserUsecase) UpdateProfile(ctx context.Context, userID string, req *domain.UpdateProfileRequest) error {
	return m.Called(ctx, userID, req).Error(0)
}

func (m *mockUserUsecase) UpdateAvatar(ctx context.Context, userID, avatarURL string) error {
	return m.Called(ctx, userID, avatarURL).Error(0)
}

func (m *mockUserUsecase) UpdateSettings(ctx context.Context, userID string, req *domain.UpdateSettingsRequest) error {
	return m.Called(ctx, userID, req).Error(0)
}

func (m *mockUserUsecase) UpdateUIPreferences(ctx context.Context, userID string, req *domain.UIPreferencesRequest) error {
	return m.Called(ctx, userID, req).Error(0)
}

func (m *mockUserUsecase) ForgotPassword(ctx context.Context, req *domain.ForgotPasswordRequest) (string, error) {
	args := m.Called(ctx, req)
	return args.String(0), args.Error(1)
}

func (m *mockUserUsecase) ResetPassword(ctx context.Context, req *domain.ResetPasswordRequest) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockUserUsecase) ChangePassword(ctx context.Context, userID string, req *domain.ChangePasswordRequest) error {
	return m.Called(ctx, userID, req).Error(0)
}

func (m *mockUserUsecase) SetupMFA(ctx context.Context, userID string) (*domain.MFASetupResponse, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.MFASetupResponse), args.Error(1)
}

func (m *mockUserUsecase) VerifyMFA(ctx context.Context, userID string, req *domain.MFAVerifyRequest) error {
	return m.Called(ctx, userID, req).Error(0)
}

func (m *mockUserUsecase) SendEmailVerification(ctx context.Context, userID string) error {
	return m.Called(ctx, userID).Error(0)
}

func (m *mockUserUsecase) ResendVerificationByEmail(ctx context.Context, email string) error {
	return m.Called(ctx, email).Error(0)
}

func (m *mockUserUsecase) VerifyEmail(ctx context.Context, req *domain.VerifyEmailRequest) error {
	return m.Called(ctx, req).Error(0)
}

func (m *mockUserUsecase) DeleteAccount(ctx context.Context, userID string) error {
	return m.Called(ctx, userID).Error(0)
}

func (m *mockUserUsecase) EndorseSkill(ctx context.Context, mentorID, menteeID, skill string) error {
	return m.Called(ctx, mentorID, menteeID, skill).Error(0)
}

func (m *mockUserUsecase) SubmitMentorApplication(ctx context.Context, userID string, req *domain.ApplyMentorRequest) (*domain.MentorApplication, error) {
	args := m.Called(ctx, userID, req)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.MentorApplication), args.Error(1)
}

func (m *mockUserUsecase) GetMyApplication(ctx context.Context, userID string) (*domain.MentorApplication, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.MentorApplication), args.Error(1)
}

func (m *mockUserUsecase) ReviewMentorApplication(ctx context.Context, adminID, appID string, req *domain.ReviewApplicationRequest) error {
	return m.Called(ctx, adminID, appID, req).Error(0)
}

func (m *mockUserUsecase) ListMentorApplications(ctx context.Context, status string) ([]domain.MentorApplication, error) {
	args := m.Called(ctx, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.MentorApplication), args.Error(1)
}

func (m *mockUserUsecase) GetUserActivity(ctx context.Context, userID string) ([]domain.UserActivity, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.UserActivity), args.Error(1)
}

func (m *mockUserUsecase) GetOnboardingChecklist(ctx context.Context, userID string) (*domain.OnboardingChecklist, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.OnboardingChecklist), args.Error(1)
}

func (m *mockUserUsecase) CompleteOnboardingStep(ctx context.Context, userID, stepKey string) error {
	return m.Called(ctx, userID, stepKey).Error(0)
}

func (m *mockUserUsecase) GetStreak(ctx context.Context, userID string) (*domain.StreakDTO, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.StreakDTO), args.Error(1)
}

func (m *mockUserUsecase) RecordDailyCheckIn(ctx context.Context, userID string) (*domain.StreakDTO, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.StreakDTO), args.Error(1)
}

func (m *mockUserUsecase) GetAchievements(ctx context.Context, userID string) ([]domain.AchievementDTO, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]domain.AchievementDTO), args.Error(1)
}

func (m *mockUserUsecase) ExportUserArchive(ctx context.Context, userID string) (*domain.UserArchiveExport, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.UserArchiveExport), args.Error(1)
}

func (m *mockUserUsecase) SwitchRole(ctx context.Context, userID, targetRole string) (*domain.AuthResponse, error) {
	args := m.Called(ctx, userID, targetRole)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.AuthResponse), args.Error(1)
}

func (m *mockUserUsecase) GetMyPurpleBadge(ctx context.Context, userID string) (*domain.PurpleBadgeStatusDTO, error) {
	return &domain.PurpleBadgeStatusDTO{Status: "none", FeeCents: 4900}, nil
}
func (m *mockUserUsecase) SubmitPurpleBadge(ctx context.Context, userID string, req *domain.SubmitPurpleBadgeRequest) (*domain.PurpleBadgeStatusDTO, error) {
	return &domain.PurpleBadgeStatusDTO{Status: "pending_review", FeeCents: 4900}, nil
}
func (m *mockUserUsecase) WithdrawPurpleBadge(ctx context.Context, userID string) (*domain.PurpleBadgeStatusDTO, error) {
	return &domain.PurpleBadgeStatusDTO{Status: "none", FeeCents: 4900}, nil
}
func (m *mockUserUsecase) PayPurpleBadge(ctx context.Context, userID string) (*domain.PurpleBadgeStatusDTO, error) {
	return &domain.PurpleBadgeStatusDTO{Status: "active", Active: true, FeeCents: 4900}, nil
}
func (m *mockUserUsecase) ListPurpleBadgeRequests(ctx context.Context, status string) ([]domain.PurpleBadgeRequestItem, error) {
	return nil, nil
}
func (m *mockUserUsecase) ReviewPurpleBadge(ctx context.Context, adminID, mentorID string, req *domain.ReviewPurpleBadgeRequest) error {
	return nil
}
func (m *mockUserUsecase) GetPurpleBadgeFee(ctx context.Context) (int64, error) { return 4900, nil }
func (m *mockUserUsecase) SetPurpleBadgeFee(ctx context.Context, feeCents int64) error { return nil }

func TestExchangeOAuthCode(t *testing.T) {
	mockUC := new(mockUserUsecase)
	handler := NewUserHandler(mockUC)

	t.Run("returns 400 when code is empty", func(t *testing.T) {
		body := bytes.NewBufferString(`{"code":""}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth/exchange", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.ExchangeOAuthCode(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("returns 400 when code does not exist", func(t *testing.T) {
		body := bytes.NewBufferString(`{"code":"non-existent-code"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth/exchange", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.ExchangeOAuthCode(rec, req)
		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("returns 200 and single-use consumes code", func(t *testing.T) {
		testCode := "test-single-use-code-12345"
		expectedResp := &domain.AuthResponse{
			Token: "jwt-test-token",
			User:  &domain.User{ID: "usr-1", Email: "test@example.com"},
		}

		_ = StoreOAuthExchangeCode(context.Background(), testCode, expectedResp, 30*time.Second)

		body := bytes.NewBufferString(`{"code":"` + testCode + `"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth/exchange", body)
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		handler.ExchangeOAuthCode(rec, req)
		assert.Equal(t, http.StatusOK, rec.Code)

		var res domain.AuthResponse
		err := json.NewDecoder(rec.Body).Decode(&res)
		assert.NoError(t, err)
		assert.Equal(t, "jwt-test-token", res.Token)

		// Second attempt with same code must fail (single-use)
		body2 := bytes.NewBufferString(`{"code":"` + testCode + `"}`)
		req2 := httptest.NewRequest(http.MethodPost, "/api/v1/auth/oauth/exchange", body2)
		req2.Header.Set("Content-Type", "application/json")
		rec2 := httptest.NewRecorder()

		handler.ExchangeOAuthCode(rec2, req2)
		assert.Equal(t, http.StatusBadRequest, rec2.Code)
	})
}

func TestUploadAvatar_MIMEValidation(t *testing.T) {
	mockUC := new(mockUserUsecase)
	handler := NewUserHandler(mockUC)

	t.Run("rejects disguised non-image files with bad magic bytes", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("avatar", "malicious.png")
		assert.NoError(t, err)

		// Plain text content disguised as a .png
		_, _ = part.Write([]byte("<?php echo 'malicious script'; ?>"))
		_ = writer.Close()

		req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me/avatar", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		ctx := context.WithValue(req.Context(), middleware.UserIDKey, "usr-test-123")
		req = req.WithContext(ctx)

		rec := httptest.NewRecorder()
		handler.UploadAvatar(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "invalid image content")
	})

	t.Run("rejects unsupported extensions", func(t *testing.T) {
		body := &bytes.Buffer{}
		writer := multipart.NewWriter(body)
		part, err := writer.CreateFormFile("avatar", "payload.exe")
		assert.NoError(t, err)
		_, _ = part.Write([]byte("binary content"))
		_ = writer.Close()

		req := httptest.NewRequest(http.MethodPatch, "/api/v1/users/me/avatar", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		ctx := context.WithValue(req.Context(), middleware.UserIDKey, "usr-test-123")
		req = req.WithContext(ctx)

		rec := httptest.NewRecorder()
		handler.UploadAvatar(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
		assert.Contains(t, rec.Body.String(), "only image files")
	})
}
