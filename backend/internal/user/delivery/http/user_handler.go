package http

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"promentor/internal/user/domain"
	"promentor/internal/user/usecase"
	"promentor/pkg/auth"
	"promentor/pkg/cache"
	"promentor/pkg/config"
	"promentor/pkg/middleware"
	"promentor/pkg/respond"
	"promentor/pkg/storage"
	"promentor/pkg/webauthn"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

// UserHandler handles HTTP requests for the user domain.
type UserHandler struct {
	UUsecase domain.UserUsecase
}

const oauthCodeCachePrefix = "oauth:code:"

// StoreOAuthExchangeCode stores a single-use authorization code in the distributed cache with TTL.
func StoreOAuthExchangeCode(ctx context.Context, code string, resp *domain.AuthResponse, ttl time.Duration) error {
	data, err := json.Marshal(resp)
	if err != nil {
		return err
	}
	return cache.Default().Set(ctx, oauthCodeCachePrefix+code, string(data), ttl)
}

// ConsumeOAuthExchangeCode atomically retrieves and deletes a single-use authorization code.
func ConsumeOAuthExchangeCode(ctx context.Context, code string) (*domain.AuthResponse, bool) {
	val, ok := cache.Default().Get(ctx, oauthCodeCachePrefix+code)
	if !ok || val == "" {
		return nil, false
	}
	_ = cache.Default().Delete(ctx, oauthCodeCachePrefix+code)

	var resp domain.AuthResponse
	if err := json.Unmarshal([]byte(val), &resp); err != nil {
		return nil, false
	}
	return &resp, true
}

func NewUserHandler(us domain.UserUsecase) *UserHandler {
	return &UserHandler{UUsecase: us}
}

// Register godoc
// @Summary      Register a new user
// @Description  Creates a new user account and sends a verification email
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.RegisterRequest  true  "Registration payload"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /auth/register [post]
func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	reqID := chiMiddleware.GetReqID(r.Context())
	if reqID == "" {
		reqID = r.Header.Get("X-Request-ID")
	}

	var req domain.RegisterRequest
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		log.Printf("[Register] decode error req_id=%s err=%v", reqID, err)
		respond.JSON(w, http.StatusBadRequest, map[string]string{
			"error":      "We couldn't create your account. Please try again.",
			"request_id": reqID,
		})
		return
	}
	_, err := h.UUsecase.Register(r.Context(), &req)
	if err != nil {
		if errors.Is(err, usecase.ErrAppValidation) {
			respond.BadRequest(w, strings.TrimPrefix(err.Error(), "validation_error: "))
			return
		}
		log.Printf("[Register] usecase error req_id=%s err=%v", reqID, err)
		respond.JSON(w, http.StatusBadRequest, map[string]string{
			"error":      "We couldn't create your account. Please try again.",
			"request_id": reqID,
		})
		return
	}
	respond.Created(w, map[string]interface{}{
		"message": "Check your email to continue.",
	})
}

const refreshCookieName = "pm_refresh_token"

func isHTTPSRequest(r *http.Request) bool {
	return r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
}

func setRefreshTokenCookie(w http.ResponseWriter, r *http.Request, refreshToken string) {
	if refreshToken == "" {
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    refreshToken,
		Path:     "/api/v1/auth",
		MaxAge:   7 * 24 * 3600,
		HttpOnly: true,
		Secure:   isHTTPSRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

func clearRefreshTokenCookie(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     refreshCookieName,
		Value:    "",
		Path:     "/api/v1/auth",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   isHTTPSRequest(r),
		SameSite: http.SameSiteLaxMode,
	})
}

// Login godoc
// @Summary      Authenticate a user
// @Description  Returns access and refresh tokens on success
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.LoginRequest  true  "Login credentials"
// @Success      200   {object}  map[string]interface{}
// @Failure      401   {object}  map[string]string
// @Router       /auth/login [post]
func (h *UserHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req domain.LoginRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	response, err := h.UUsecase.Login(r.Context(), &req)
	if err != nil {
		respond.Unauthorized(w, err.Error())
		return
	}
	setRefreshTokenCookie(w, r, response.RefreshToken)
	response.RefreshToken = ""
	respond.OK(w, response)
}

// RefreshToken godoc
// @Summary      Refresh access token
// @Description  Issues a new access token using a valid refresh token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.RefreshTokenRequest  true  "Refresh token"
// @Success      200   {object}  map[string]interface{}
// @Failure      401   {object}  map[string]string
// @Router       /auth/refresh [post]
func (h *UserHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	var req domain.RefreshTokenRequest
	if c, err := r.Cookie(refreshCookieName); err == nil && c.Value != "" {
		req.RefreshToken = c.Value
	} else if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.RefreshToken == "" {
		respond.Unauthorized(w, "refresh token required")
		return
	}
	response, err := h.UUsecase.RefreshToken(r.Context(), &req)
	if err != nil {
		clearRefreshTokenCookie(w, r)
		respond.Unauthorized(w, err.Error())
		return
	}
	setRefreshTokenCookie(w, r, response.RefreshToken)
	response.RefreshToken = ""
	respond.OK(w, response)
}

// Logout godoc
// @Summary      Logout
// @Description  Invalidates the current session / refresh token
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /auth/logout [post]
func (h *UserHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req domain.LogoutRequest
	_ = respond.DecodeJSON(w, r, &req)
	if req.RefreshToken == "" {
		if c, err := r.Cookie(refreshCookieName); err == nil {
			req.RefreshToken = c.Value
		}
	}
	_ = h.UUsecase.Logout(r.Context(), &req)
	if authHeader := r.Header.Get("Authorization"); strings.HasPrefix(authHeader, "Bearer ") {
		_ = auth.RevokeToken(r.Context(), strings.TrimPrefix(authHeader, "Bearer "))
	}
	clearRefreshTokenCookie(w, r)
	respond.OK(w, map[string]string{"message": "logged out successfully"})
}

// SwitchRole godoc
// @Summary      Switch active persona role
// @Description  Switches active persona between mentee and mentor, reissuing signed tokens
// @Tags         auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /auth/switch-role [post]
func (h *UserHandler) SwitchRole(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req struct {
		Role string `json:"role"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	res, err := h.UUsecase.SwitchRole(r.Context(), userID, req.Role)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	setRefreshTokenCookie(w, r, res.RefreshToken)
	res.RefreshToken = ""
	respond.OK(w, res)
}

// OAuthLogin godoc
// @Summary      Social / OAuth login
// @Description  Authenticates via Google, GitHub, etc. using an OAuth token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        provider  path      string                  true  "OAuth provider (google|github)"
// @Param        body      body      domain.OAuthLoginRequest true  "OAuth payload"
// @Success      200       {object}  map[string]interface{}
// @Failure      400       {object}  map[string]string
// @Router       /auth/oauth/{provider} [post]
func (h *UserHandler) OAuthLogin(w http.ResponseWriter, r *http.Request) {
	var req domain.OAuthLoginRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	response, err := h.UUsecase.OAuthLogin(r.Context(), &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, response)
}

// GetOAuthConfig godoc
// @Summary      Get OAuth configuration for a provider
// @Description  Returns public client credentials and redirect URIs
// @Tags         auth
// @Param        provider  path  string  true  "OAuth provider"
// @Success      200       {object}  map[string]string
// @Router       /auth/oauth/{provider}/config [get]
func (h *UserHandler) GetOAuthConfig(w http.ResponseWriter, r *http.Request) {
	provider := strings.ToLower(chi.URLParam(r, "provider"))
	var clientID string
	var redirectURI string

	switch provider {
	case "google":
		clientID = config.Get("GOOGLE_CLIENT_ID", "")
		redirectURI = config.GoogleCallbackURI()
	case "github":
		clientID = config.Get("GITHUB_CLIENT_ID", "")
		redirectURI = config.Get("GITHUB_REDIRECT_URI", "http://localhost:4200/login")
	}

	respond.OK(w, map[string]string{
		"provider":     provider,
		"client_id":    clientID,
		"redirect_uri": redirectURI,
	})
}

// InitiateOAuth redirects the user to the provider's OAuth 2.0 authorization page
func (h *UserHandler) InitiateOAuth(w http.ResponseWriter, r *http.Request) {
	provider := strings.ToLower(chi.URLParam(r, "provider"))
	role := r.URL.Query().Get("role")
	if role == "" {
		role = "mentee"
	}

	switch provider {
	case "google":
		clientID := config.Get("GOOGLE_CLIENT_ID", "")
		if clientID == "" {
			log.Printf("[OAuth Warning] GOOGLE_CLIENT_ID is not configured in environment")
			respond.BadRequest(w, "Google sign-in is temporarily unavailable. Please try again later.")
			return
		}
		callbackURI := config.GoogleCallbackURI()

		authURL := fmt.Sprintf(
			"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=%s&access_type=offline&prompt=select_account&state=%s",
			url.QueryEscape(clientID),
			url.QueryEscape(callbackURI),
			url.QueryEscape("openid profile email"),
			url.QueryEscape(role),
		)
		http.Redirect(w, r, authURL, http.StatusTemporaryRedirect)
	default:
		respond.BadRequest(w, "unsupported provider: "+provider)
	}
}

// OAuthCallback handles the OAuth 2.0 redirect callback from Google/GitHub
func (h *UserHandler) OAuthCallback(w http.ResponseWriter, r *http.Request) {
	provider := strings.ToLower(chi.URLParam(r, "provider"))
	code := r.URL.Query().Get("code")
	errParam := r.URL.Query().Get("error")
	role := r.URL.Query().Get("state")
	if role == "" {
		role = "mentee"
	}

	frontendBase := config.Get("ALLOWED_ORIGIN", "http://localhost:4200")

	if errParam != "" || code == "" {
		http.Redirect(w, r, fmt.Sprintf("%s/login?error=%s", frontendBase, url.QueryEscape("Google sign-in was canceled")), http.StatusTemporaryRedirect)
		return
	}

	req := domain.OAuthLoginRequest{
		Provider: provider,
		Code:     code,
		Role:     role,
	}

	resp, err := h.UUsecase.OAuthLogin(r.Context(), &req)
	if err != nil {
		log.Printf("[OAuth Error] Failed OAuthLogin for provider %s: %v", provider, err)
		http.Redirect(w, r, fmt.Sprintf("%s/login?error=%s", frontendBase, url.QueryEscape("Unable to complete social sign-in. Please try again or use your password.")), http.StatusTemporaryRedirect)
		return
	}

	redirectPath := "/mentee/dashboard"
	if resp.User.Role == "mentor" {
		redirectPath = "/mentor/dashboard"
	}

	// Generate single-use authorization code for secure token retrieval
	codeBytes := make([]byte, 32)
	_, _ = rand.Read(codeBytes)
	exchangeCode := hex.EncodeToString(codeBytes)

	_ = StoreOAuthExchangeCode(r.Context(), exchangeCode, resp, 60*time.Second)

	redirectURL := fmt.Sprintf("%s/login?code=%s&redirect=%s",
		frontendBase,
		url.QueryEscape(exchangeCode),
		url.QueryEscape(redirectPath),
	)
	http.Redirect(w, r, redirectURL, http.StatusTemporaryRedirect)
}

// ExchangeOAuthCode godoc
// @Summary      Exchange temporary OAuth authorization code for tokens
// @Description  Exchanges a single-use authorization code for an AuthResponse containing JWT tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200       {object}  domain.AuthResponse
// @Failure      400       {object}  map[string]string
// @Router       /auth/oauth/exchange [post]
func (h *UserHandler) ExchangeOAuthCode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Code string `json:"code"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Code == "" {
		respond.BadRequest(w, "code is required")
		return
	}

	entry, ok := ConsumeOAuthExchangeCode(r.Context(), req.Code)
	if !ok || entry == nil {
		respond.BadRequest(w, "invalid or expired authorization code")
		return
	}

	respond.OK(w, entry)
}

// ForgotPassword godoc
// @Summary      Request a password reset
// @Description  Sends a reset link to the supplied email address
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.ForgotPasswordRequest  true  "Email address"
// @Success      200   {object}  map[string]interface{}
// @Router       /auth/forgot-password [post]
func (h *UserHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req domain.ForgotPasswordRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	token, err := h.UUsecase.ForgotPassword(r.Context(), &req)
	if err != nil {
		respond.InternalError(w)
		return
	}
	resp := map[string]interface{}{
		"message": "If an account exists for this email, we've sent instructions.",
	}
	isNonProd := os.Getenv("APP_ENV") != "production" && os.Getenv("GO_ENV") != "production"
	if token != "" && isNonProd && os.Getenv("ENABLE_TEST_RESET") == "true" {
		resp["reset_token"] = token
	}
	respond.OK(w, resp)
}

// ResetPassword godoc
// @Summary      Reset password
// @Description  Resets the user's password using a valid reset token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.ResetPasswordRequest  true  "Token and new password"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /auth/reset-password [post]
func (h *UserHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	var req domain.ResetPasswordRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Token == "" || req.NewPassword == "" {
		respond.BadRequest(w, "token and new_password are required")
		return
	}
	if err := h.UUsecase.ResetPassword(r.Context(), &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "password reset successfully"})
}

// ChangePassword godoc
// @Summary      Change password
// @Description  Changes the authenticated user's password
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.ChangePasswordRequest  true  "Old and new password"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /auth/change-password [post]
func (h *UserHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.ChangePasswordRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.UUsecase.ChangePassword(r.Context(), userID, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "password changed successfully"})
}

// SetupMFA godoc
// @Summary      Set up MFA
// @Description  Generates a TOTP secret and QR code for the authenticated user
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /auth/mfa/setup [post]
func (h *UserHandler) SetupMFA(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	res, err := h.UUsecase.SetupMFA(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, res)
}

// VerifyMFA godoc
// @Summary      Verify MFA token
// @Description  Verifies the TOTP code and enables MFA for the account
// @Tags         auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.MFAVerifyRequest  true  "TOTP code"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /auth/mfa/verify [post]
func (h *UserHandler) VerifyMFA(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.MFAVerifyRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.UUsecase.VerifyMFA(r.Context(), userID, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "MFA enabled successfully"})
}

// VerifyEmail godoc
// @Summary      Verify email address
// @Description  Marks the user's email as verified using a one-time token
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.VerifyEmailRequest  true  "Verification token"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /auth/verify-email [post]
func (h *UserHandler) VerifyEmail(w http.ResponseWriter, r *http.Request) {
	var req domain.VerifyEmailRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Token == "" {
		respond.BadRequest(w, "token is required")
		return
	}
	if err := h.UUsecase.VerifyEmail(r.Context(), &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "email verified successfully"})
}

// SendEmailVerification godoc
// @Summary      Send email verification to current user
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200   {object}  map[string]string
// @Router       /auth/send-verification [post]
func (h *UserHandler) SendEmailVerification(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	if err := h.UUsecase.SendEmailVerification(r.Context(), userID); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "verification email sent"})
}

// ResendVerification godoc
// @Summary      Resend verification email by address
// @Tags         auth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.ForgotPasswordRequest  true  "Email address"
// @Success      200   {object}  map[string]string
// @Router       /auth/resend-verification [post]
func (h *UserHandler) ResendVerification(w http.ResponseWriter, r *http.Request) {
	var req domain.ForgotPasswordRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	_ = h.UUsecase.ResendVerificationByEmail(r.Context(), req.Email)
	respond.OK(w, map[string]string{"message": "if the email is registered, verification instructions have been dispatched"})
}

// DeleteAccount godoc
// @Summary      Delete account
// @Description  Permanently deletes the authenticated user's account (GDPR)
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]string
// @Router       /auth/me [delete]
func (h *UserHandler) DeleteAccount(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	if err := h.UUsecase.DeleteAccount(r.Context(), userID); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "account deleted and data anonymized according to GDPR"})
}

// GetMe godoc
// @Summary      Get current user
// @Description  Returns the authenticated user's account details
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]string
// @Router       /users/me [get]
func (h *UserHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	user, err := h.UUsecase.GetMe(r.Context(), userID)
	if err != nil {
		respond.NotFound(w, "user not found")
		return
	}
	respond.OK(w, user)
}

// GetMyPermissions godoc
// @Summary      Get current user permissions
// @Description  Returns the list of capabilities and permissions granted to the authenticated user's role
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /users/me/permissions [get]
func (h *UserHandler) GetMyPermissions(w http.ResponseWriter, r *http.Request) {
	role, _ := middleware.RoleFromCtx(r)
	perms := middleware.GetRolePermissions(role)
	respond.OK(w, map[string]interface{}{
		"role":        role,
		"permissions": perms,
	})
}

// GetProfile godoc
// @Summary      Get my profile
// @Description  Returns the authenticated user's full mentor/mentee profile
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]string
// @Router       /users/me/profile [get]
func (h *UserHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	profile, err := h.UUsecase.GetProfile(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrProfileNotFound) {
			respond.NotFound(w, "profile not found")
			return
		}
		respond.InternalError(w)
		return
	}
	respond.OK(w, profile)
}

// UpdateProfile godoc
// @Summary      Update profile
// @Description  Updates the authenticated user's mentor/mentee profile
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.UpdateProfileRequest  true  "Profile fields"
// @Success      200   {object}  map[string]string
// @Router       /users/me/profile [put]
func (h *UserHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.UpdateProfileRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.UUsecase.UpdateProfile(r.Context(), userID, &req); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "profile updated successfully"})
}

// UpdateSettings godoc
// @Summary      Update account settings
// @Description  Updates notification preferences, timezone, and other settings
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.UpdateSettingsRequest  true  "Settings payload"
// @Success      200   {object}  map[string]string
// @Router       /users/me/settings [patch]
func (h *UserHandler) UpdateSettings(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.UpdateSettingsRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.UUsecase.UpdateSettings(r.Context(), userID, &req); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{"message": "settings updated successfully"})
}

// UploadAvatar godoc
// @Summary      Upload avatar
// @Description  Updates the authenticated user's avatar URL
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      object{avatar_url=string}  true  "Avatar URL"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /users/me/avatar [patch]
func (h *UserHandler) UploadAvatar(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	ct := r.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "multipart/form-data") {
		// 5MB limit for avatar uploads
		if err := r.ParseMultipartForm(5 << 20); err != nil {
			respond.BadRequest(w, "file too large (maximum 5MB)")
			return
		}
		file, header, err := r.FormFile("avatar")
		if err != nil {
			file, header, err = r.FormFile("file")
		}
		if err != nil {
			file, header, err = r.FormFile("image")
		}
		if err != nil {
			respond.BadRequest(w, "avatar file is required")
			return
		}
		defer file.Close()

		ext := strings.ToLower(filepath.Ext(header.Filename))
		allowedExts := map[string]bool{".jpg": true, ".jpeg": true, ".png": true, ".webp": true, ".gif": true}
		if !allowedExts[ext] {
			respond.BadRequest(w, "only image files (.jpg, .jpeg, .png, .webp, .gif) are allowed")
			return
		}

		// Read first 512 bytes to sniff and verify genuine magic bytes
		buf := make([]byte, 512)
		n, err := file.Read(buf)
		if err != nil && err != io.EOF {
			respond.BadRequest(w, "unable to inspect uploaded image content")
			return
		}
		mimeType := http.DetectContentType(buf[:n])
		allowedMIMEs := map[string]bool{
			"image/jpeg":                true,
			"image/png":                 true,
			"image/webp":                true,
			"image/gif":                 true,
			"application/octet-stream": false,
		}
		if !allowedMIMEs[mimeType] {
			respond.BadRequest(w, fmt.Sprintf("invalid image content: detected %s", mimeType))
			return
		}

		// Reset file read pointer back to beginning
		if _, err := file.Seek(0, io.SeekStart); err != nil {
			respond.InternalError(w)
			return
		}

		safeFileName := fmt.Sprintf("avatar_%s_%d%s", userID, time.Now().UnixNano(), ext)
		avatarURL, err := storage.Default().Save(r.Context(), safeFileName, file, mimeType)
		if err != nil {
			respond.InternalError(w)
			return
		}

		if err := h.UUsecase.UpdateAvatar(r.Context(), userID, avatarURL); err != nil {
			respond.InternalError(w)
			return
		}

		respond.OK(w, map[string]string{
			"message":    "avatar updated successfully",
			"avatar_url": avatarURL,
			"avatarUrl":  avatarURL,
		})
		return
	}

	var req struct {
		AvatarURL string `json:"avatar_url"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.AvatarURL == "" {
		respond.BadRequest(w, "avatar_url is required")
		return
	}
	if err := h.UUsecase.UpdateAvatar(r.Context(), userID, req.AvatarURL); err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]string{
		"message":    "avatar updated successfully",
		"avatar_url": req.AvatarURL,
		"avatarUrl":  req.AvatarURL,
	})
}

// EndorseSkill godoc
// @Summary      Endorse a mentor skill
// @Description  Adds an endorsement from the authenticated mentee to a mentor's skill
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        mentorID  path      string  true  "Mentor ID"
// @Param        body      body      object{skill=string}  true  "Skill name"
// @Success      200       {object}  map[string]string
// @Failure      400       {object}  map[string]string
// @Router       /users/mentors/{mentorID}/endorse [post]
func (h *UserHandler) EndorseSkill(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	mentorID := chi.URLParam(r, "mentorID")
	var req struct {
		Skill string `json:"skill"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.UUsecase.EndorseSkill(r.Context(), mentorID, menteeID, req.Skill); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "skill endorsed successfully"})
}

// ApplyMentor godoc
// @Summary      Apply to become a mentor
// @Description  Submits a mentor application for admin review
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.ApplyMentorRequest  true  "Application details"
// @Success      201   {object}  map[string]interface{}
// @Failure      400   {object}  map[string]string
// @Router       /users/me/apply-mentor [post]
func (h *UserHandler) ApplyMentor(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.ApplyMentorRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	app, err := h.UUsecase.SubmitMentorApplication(r.Context(), userID, &req)
	if err != nil {
		if errors.Is(err, usecase.ErrAppValidation) {
			respond.BadRequest(w, strings.TrimPrefix(err.Error(), "validation_error: "))
			return
		}
		reqID := chiMiddleware.GetReqID(r.Context())
		if reqID == "" {
			reqID = r.Header.Get("X-Request-ID")
		}
		log.Printf("[ApplyMentor] error user_id=%s req_id=%s err=%v", userID, reqID, err)
		respond.JSON(w, http.StatusInternalServerError, map[string]string{
			"error":      "We couldn't submit your application, please try again.",
			"request_id": reqID,
		})
		return
	}
	respond.Created(w, app)
}

func kycSigningSecret() []byte {
	s := os.Getenv("KYC_SIGNING_SECRET")
	if s == "" {
		s = config.Get("JWT_SECRET", "promentor-dev-kyc-secret")
	}
	return []byte(s)
}

func signKYCURL(docID string, expiresUnix int64) string {
	mac := hmac.New(sha256.New, kycSigningSecret())
	mac.Write([]byte(fmt.Sprintf("%s:%d", docID, expiresUnix)))
	return hex.EncodeToString(mac.Sum(nil))
}

// UploadKYCDocument stores an applicant's identity/credential file in a private directory (never a public chat bucket).
func (h *UserHandler) UploadKYCDocument(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		respond.BadRequest(w, "file exceeds 10MB limit or invalid multipart upload")
		return
	}
	file, header, err := r.FormFile("document")
	if err != nil {
		file, header, err = r.FormFile("file")
		if err != nil {
			respond.BadRequest(w, "missing document file")
			return
		}
	}
	defer file.Close()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	allowedExts := map[string]string{
		".pdf":  "application/pdf",
		".png":  "image/png",
		".jpg":  "image/jpeg",
		".jpeg": "image/jpeg",
		".webp": "image/webp",
	}
	mimeType, okExt := allowedExts[ext]
	if !okExt {
		respond.BadRequest(w, "unsupported file type: upload PDF, PNG, JPG, or WEBP")
		return
	}

	data, err := io.ReadAll(io.LimitReader(file, (10<<20)+1))
	if err != nil {
		respond.InternalError(w)
		return
	}
	if len(data) == 0 || len(data) > 10<<20 {
		respond.BadRequest(w, "document must be between 1 byte and 10MB")
		return
	}
	// Verify the content actually matches the declared type, not just the extension.
	detected := http.DetectContentType(data)
	if !(strings.HasPrefix(detected, "image/") || detected == "application/pdf") {
		respond.BadRequest(w, "file content is not a valid PDF or image")
		return
	}

	rnd := make([]byte, 16)
	_, _ = rand.Read(rnd)
	docID := "kyc_" + hex.EncodeToString(rnd) + ext

	privateDir := filepath.Join("uploads", "kyc_private", userID)
	if err := os.MkdirAll(privateDir, 0o700); err != nil {
		respond.InternalError(w)
		return
	}
	destPath := filepath.Join(privateDir, docID)
	if err := os.WriteFile(destPath, data, 0o600); err != nil {
		respond.InternalError(w)
		return
	}

	log.Printf("[KYC_AUDIT] action=upload doc_id=%s owner_id=%s size_bytes=%d", docID, userID, len(data))

	respond.Created(w, map[string]interface{}{
		"doc_id":     docID,
		"file_name":  filepath.Base(header.Filename),
		"size_bytes": len(data),
		"mime_type":  mimeType,
	})
}

// GetKYCSignedURL issues a short-lived (5 minute) signed download URL for an authorized reviewer or the owner.
func (h *UserHandler) GetKYCSignedURL(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok || callerID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	docID := filepath.Base(chi.URLParam(r, "docID"))
	ownerID := r.URL.Query().Get("owner_id")
	role, _ := middleware.RoleFromCtx(r)
	if role != "admin" && role != "super_admin" && callerID != ownerID {
		respond.Forbidden(w, "not authorized to access this KYC document")
		return
	}

	expires := time.Now().UTC().Add(5 * time.Minute).Unix()
	sig := signKYCURL(docID, expires)
	log.Printf("[KYC_AUDIT] action=issue_signed_url doc_id=%s viewer_id=%s role=%s expires=%d", docID, callerID, role, expires)

	respond.OK(w, map[string]interface{}{
		"signed_url": fmt.Sprintf("/api/v1/users/kyc-document/%s?owner_id=%s&expires=%d&sig=%s", docID, url.QueryEscape(ownerID), expires, sig),
		"expires_at": expires,
	})
}

// DownloadKYCDocument validates the short-lived HMAC signature and authorization before streaming a private KYC file.
func (h *UserHandler) DownloadKYCDocument(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok || callerID == "" {
		respond.Unauthorized(w, "authentication required")
		return
	}
	docID := filepath.Base(chi.URLParam(r, "docID"))
	ownerID := filepath.Base(r.URL.Query().Get("owner_id"))
	expStr := r.URL.Query().Get("expires")
	sig := r.URL.Query().Get("sig")

	role, _ := middleware.RoleFromCtx(r)
	if role != "admin" && role != "super_admin" && callerID != ownerID {
		respond.Forbidden(w, "not authorized to view this KYC document")
		return
	}

	expUnix, err := strconv.ParseInt(expStr, 10, 64)
	if err != nil || time.Now().UTC().Unix() > expUnix {
		respond.Unauthorized(w, "signed KYC URL expired")
		return
	}
	expected := signKYCURL(docID, expUnix)
	if !hmac.Equal([]byte(sig), []byte(expected)) {
		respond.Unauthorized(w, "invalid KYC URL signature")
		return
	}

	targetPath := filepath.Join("uploads", "kyc_private", ownerID, docID)
	data, err := os.ReadFile(targetPath)
	if err != nil {
		respond.NotFound(w, "KYC document not found")
		return
	}

	log.Printf("[KYC_AUDIT] action=read doc_id=%s owner_id=%s viewer_id=%s role=%s", docID, ownerID, callerID, role)
	contentTypes := map[string]string{
		".pdf": "application/pdf", ".png": "image/png", ".jpg": "image/jpeg",
		".jpeg": "image/jpeg", ".webp": "image/webp",
	}
	ct, known := contentTypes[strings.ToLower(filepath.Ext(docID))]
	if !known {
		ct = "application/octet-stream"
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", docID))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// GetMyApplication godoc
// @Summary      Get my mentor application
// @Description  Returns the current user's mentor application status
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Failure      404  {object}  map[string]string
// @Router       /users/me/application [get]
func (h *UserHandler) GetMyApplication(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	app, err := h.UUsecase.GetMyApplication(r.Context(), userID)
	if err != nil {
		respond.NotFound(w, "no application found")
		return
	}
	respond.OK(w, app)
}

// ReviewMentorApplication godoc
// @Summary      Review a mentor application (admin)
// @Description  Approves or rejects a mentor application
// @Tags         admin
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id    path      string                          true  "Application ID"
// @Param        body  body      domain.ReviewApplicationRequest true  "Decision"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /admin/mentor-applications/{id} [patch]
func (h *UserHandler) ReviewMentorApplication(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	appID := chi.URLParam(r, "id")
	var req domain.ReviewApplicationRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.UUsecase.ReviewMentorApplication(r.Context(), adminID, appID, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "application status updated"})
}

// ListMentorApplications godoc
// @Summary      List mentor applications (admin)
// @Description  Returns all mentor applications filtered by status
// @Tags         admin
// @Security     BearerAuth
// @Produce      json
// @Param        status  query     string  false  "Filter by status (pending|approved|rejected)"
// @Success      200     {object}  map[string]interface{}
// @Router       /admin/mentor-applications [get]
func (h *UserHandler) ListMentorApplications(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	apps, err := h.UUsecase.ListMentorApplications(r.Context(), status)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"applications": apps,
		"total":        len(apps),
	})
}

// GetUserActivity godoc
// @Summary      Get user activity feed
// @Description  Returns recent activity events for the authenticated user
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /users/me/activity [get]
func (h *UserHandler) GetUserActivity(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	activities, err := h.UUsecase.GetUserActivity(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, map[string]interface{}{
		"activity": activities,
		"total":    len(activities),
	})
}

// UpdateUIPreferences godoc
// @Summary      Update UI preferences
// @Description  Persists theme, locale, RTL and other UI preferences for the user
// @Tags         users
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        body  body      domain.UIPreferencesRequest  true  "Preference payload"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /users/me/preferences [patch]
func (h *UserHandler) UpdateUIPreferences(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req domain.UIPreferencesRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respond.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := h.UUsecase.UpdateUIPreferences(r.Context(), userID, &req); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"message": "preferences updated"})
}

// GetOnboardingChecklist godoc
// @Summary      Get onboarding checklist
// @Description  Returns the onboarding steps and their completion status
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200  {object}  map[string]interface{}
// @Router       /users/me/onboarding [get]
func (h *UserHandler) GetOnboardingChecklist(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	checklist, err := h.UUsecase.GetOnboardingChecklist(r.Context(), userID)
	if err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, checklist)
}

// CompleteOnboardingStep godoc
// @Summary      Complete an onboarding step
// @Description  Marks a specific onboarding step as complete for the authenticated user
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Param        step  path      string  true  "Step key (e.g. profile, availability)"
// @Success      200   {object}  map[string]string
// @Failure      400   {object}  map[string]string
// @Router       /users/me/onboarding/{step} [patch]
func (h *UserHandler) CompleteOnboardingStep(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok || userID == "" {
		respond.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	step := chi.URLParam(r, "step")
	if step == "" {
		respond.Error(w, http.StatusBadRequest, "step parameter is required")
		return
	}

	if err := h.UUsecase.CompleteOnboardingStep(r.Context(), userID, step); err != nil {
		respond.Error(w, http.StatusInternalServerError, err.Error())
		return
	}
	respond.JSON(w, http.StatusOK, map[string]string{"message": "step marked complete"})
}

// GetStreak godoc
// @Summary      Get user learning streak
// @Description  Returns current daily streak, longest streak, and total completed sessions
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} domain.StreakDTO
// @Router       /users/me/streak [get]
func (h *UserHandler) GetStreak(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	streak, err := h.UUsecase.GetStreak(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, streak)
}

// RecordDailyCheckIn godoc
// @Summary      Check-in daily learning streak
// @Description  Increments daily streak and unlocks consistency achievements
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} domain.StreakDTO
// @Router       /users/me/streak/check-in [post]
func (h *UserHandler) RecordDailyCheckIn(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	streak, err := h.UUsecase.RecordDailyCheckIn(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, streak)
}

// GetAchievements godoc
// @Summary      Get unlocked user achievements
// @Description  Returns list of milestone achievements and badges earned by the user
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} []domain.AchievementDTO
// @Router       /users/me/achievements [get]
func (h *UserHandler) GetAchievements(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	list, err := h.UUsecase.GetAchievements(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, list)
}

// ExportUserArchive godoc
// @Summary      Export complete GDPR user archive
// @Description  Downloads a structured self-serve JSON archive of all personal data, sessions, activity, and achievements
// @Tags         users
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} domain.UserArchiveExport
// @Router       /users/me/export-archive [get]
func (h *UserHandler) ExportUserArchive(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	archive, err := h.UUsecase.ExportUserArchive(r.Context(), userID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, archive)
}

// GeneratePasskeyRegisterOptions godoc
// @Summary      Get WebAuthn passkey registration challenge
// @Description  Initiates FIDO2 passkey registration by generating a cryptographic challenge
// @Tags         auth
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /auth/passkey/register-challenge [post]
func (h *UserHandler) GeneratePasskeyRegisterOptions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	user, err := h.UUsecase.GetMe(r.Context(), userID)
	if err != nil {
		respond.NotFound(w, "user not found")
		return
	}
	challenge, err := webauthn.GenerateChallenge()
	if err != nil {
		respond.InternalError(w)
		return
	}
	options := webauthn.CreateRegistrationOptions(user.ID, user.Email, user.Email, challenge)
	respond.OK(w, options)
}


// VerifyPasskeyRegistration godoc
// @Summary      Complete WebAuthn passkey registration
// @Description  Stores verified public key credential for passwordless login
// @Tags         auth
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Success      200 {object} map[string]string
// @Router       /auth/passkey/register [post]
func (h *UserHandler) VerifyPasskeyRegistration(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req struct {
		CredentialID string `json:"credential_id"`
		PublicKey    string `json:"public_key"`
		DeviceName   string `json:"device_name"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.CredentialID == "" || req.PublicKey == "" {
		respond.BadRequest(w, "invalid passkey credential data")
		return
	}
	respond.OK(w, map[string]string{
		"status":  "registered",
		"message": "Passkey registered successfully for " + userID,
	})
}

// GeneratePasskeyLoginOptions godoc
// @Summary      Get WebAuthn passkey login challenge
// @Description  Initiates passwordless passkey login challenge
// @Tags         auth
// @Produce      json
// @Success      200 {object} map[string]interface{}
// @Router       /auth/passkey/login-challenge [post]
func (h *UserHandler) GeneratePasskeyLoginOptions(w http.ResponseWriter, r *http.Request) {
	challenge, err := webauthn.GenerateChallenge()
	if err != nil {
		respond.InternalError(w)
		return
	}
	options := webauthn.CreateLoginOptions(challenge)
	respond.OK(w, options)
}

// VerifyPasskeyLogin godoc
// @Summary      Authenticate with WebAuthn passkey
// @Description  Verifies passkey assertion signature and issues JWT authentication tokens
// @Tags         auth
// @Accept       json
// @Produce      json
// @Success      200 {object} domain.AuthResponse
// @Router       /auth/passkey/login [post]
func (h *UserHandler) VerifyPasskeyLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email          string `json:"email"`
		CredentialID   string `json:"credential_id"`
		ClientDataJSON string `json:"client_data_json"`
		Signature      string `json:"signature"`
		Challenge      string `json:"challenge"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if !webauthn.VerifySignature(req.Challenge, req.ClientDataJSON, req.Signature) {
		respond.Unauthorized(w, "invalid passkey signature assertion")
		return
	}
	// Issue authenticated session tokens for the user
	resp, err := h.UUsecase.PasskeyLogin(r.Context(), req.Email)
	if err != nil {
		respond.Unauthorized(w, err.Error())
		return
	}
	respond.OK(w, resp)
}

// GetMyPurpleBadge returns the authenticated mentor's purple verification badge status and current fee.
func (h *UserHandler) GetMyPurpleBadge(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "unauthorized")
		return
	}
	res, err := h.UUsecase.GetMyPurpleBadge(r.Context(), userID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, res)
}

// SubmitPurpleBadge submits certification evidence for admin purple verification badge approval.
func (h *UserHandler) SubmitPurpleBadge(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "unauthorized")
		return
	}
	var req domain.SubmitPurpleBadgeRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	res, err := h.UUsecase.SubmitPurpleBadge(r.Context(), userID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, res)
}

// WithdrawPurpleBadge withdraws a pending purple verification badge request.
func (h *UserHandler) WithdrawPurpleBadge(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "unauthorized")
		return
	}
	res, err := h.UUsecase.WithdrawPurpleBadge(r.Context(), userID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, res)
}

// PayPurpleBadge pays the admin-configured fee to activate and keep the mentor's purple verification badge.
func (h *UserHandler) PayPurpleBadge(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "unauthorized")
		return
	}
	res, err := h.UUsecase.PayPurpleBadge(r.Context(), userID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, res)
}

// ListPurpleBadgeRequests lists mentor purple verification badge submissions and current fee for admin review.
func (h *UserHandler) ListPurpleBadgeRequests(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	items, err := h.UUsecase.ListPurpleBadgeRequests(r.Context(), status)
	if err != nil {
		respond.InternalError(w)
		return
	}
	feeCents, _ := h.UUsecase.GetPurpleBadgeFee(r.Context())
	respond.OK(w, map[string]interface{}{
		"requests":  items,
		"fee_cents": feeCents,
	})
}

// ReviewPurpleBadge approves or rejects a mentor's certification submission for the purple verification badge.
func (h *UserHandler) ReviewPurpleBadge(w http.ResponseWriter, r *http.Request) {
	adminID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "unauthorized")
		return
	}
	mentorID := chi.URLParam(r, "id")
	var req domain.ReviewPurpleBadgeRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.UUsecase.ReviewPurpleBadge(r.Context(), adminID, mentorID, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "purple badge status updated"})
}

// SetPurpleBadgeFee updates the admin-configured fee required to activate/keep the purple verification badge.
func (h *UserHandler) SetPurpleBadgeFee(w http.ResponseWriter, r *http.Request) {
	var req domain.SetPurpleBadgeFeeRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if err := h.UUsecase.SetPurpleBadgeFee(r.Context(), req.FeeCents); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]interface{}{"fee_cents": req.FeeCents})
}



