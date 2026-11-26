package http

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"promentor/pkg/auth"
	"promentor/pkg/cache"
	"promentor/pkg/config"
	"promentor/pkg/db"
	"promentor/pkg/models"
	"promentor/pkg/respond"
)

type SSOHandler struct{}

func NewSSOHandler() *SSOHandler {
	return &SSOHandler{}
}

// HandleSSO godoc
// @Summary      Enterprise SSO authentication
// @Description  Initiates or exchanges OIDC/PKCE single sign-on assertion for a configured enterprise domain
// @Tags         enterprise
// @Accept       json
// @Produce      json
// @Param        request body     object true "SSO handshake payload"
// @Success      200     {object} respond.StandardResponse
// @Failure      400     {object} respond.StandardResponse
// @Failure      501     {object} respond.StandardResponse
// @Router       /auth/sso [post]
func (h *SSOHandler) HandleSSO(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Domain       string `json:"domain"`
		CodeVerifier string `json:"code_verifier"`
		CodeChallenge string `json:"code_challenge"`
		AuthCode     string `json:"auth_code"`
		State        string `json:"state"`
		RedirectURI  string `json:"redirect_uri,omitempty"`
	}
	if !respond.DecodeJSON(w, r, &body) {
		return
	}

	domain := strings.ToLower(strings.TrimSpace(body.Domain))
	if domain == "" {
		respond.BadRequest(w, "domain is required for enterprise SSO")
		return
	}

	// Prevent open redirects: fallback safely to internal dashboard
	safeRedirect := "/dashboard"
	if body.RedirectURI != "" {
		if strings.HasPrefix(body.RedirectURI, "/") && !strings.HasPrefix(body.RedirectURI, "//") && !strings.Contains(body.RedirectURI, "\\") {
			safeRedirect = body.RedirectURI
		}
	}

	issuer := strings.TrimRight(config.Get("SSO_OIDC_ISSUER", ""), "/")
	clientID := config.Get("SSO_OIDC_CLIENT_ID", "")
	clientSecret := config.Get("SSO_OIDC_CLIENT_SECRET", "")
	callbackURL := config.Get("SSO_OIDC_CALLBACK_URL", "")
	allowedDomains := config.Get("SSO_ALLOWED_DOMAINS", "")

	if issuer == "" || clientID == "" {
		respond.Error(w, http.StatusNotImplemented, "enterprise SSO is not configured on this server (set SSO_OIDC_ISSUER and SSO_OIDC_CLIENT_ID)")
		return
	}

	if allowedDomains != "" {
		matched := false
		for _, d := range strings.Split(allowedDomains, ",") {
			if strings.EqualFold(strings.TrimSpace(d), domain) {
				matched = true
				break
			}
		}
		if !matched {
			respond.Forbidden(w, "SSO is not enabled for domain "+domain)
			return
		}
	}

	// Step 1: Initiate OIDC PKCE redirect when no auth_code is provided
	if body.AuthCode == "" {
		stateBytes := make([]byte, 16)
		_, _ = rand.Read(stateBytes)
		state := hex.EncodeToString(stateBytes)
		_ = cache.Default().Set(r.Context(), "sso:state:"+state, domain, 10*time.Minute)

		params := url.Values{}
		params.Set("response_type", "code")
		params.Set("client_id", clientID)
		params.Set("scope", "openid email profile")
		params.Set("state", state)
		if callbackURL != "" {
			params.Set("redirect_uri", callbackURL)
		}
		if body.CodeChallenge != "" {
			params.Set("code_challenge", body.CodeChallenge)
			params.Set("code_challenge_method", "S256")
		}

		authURL := fmt.Sprintf("%s/authorize?%s", issuer, params.Encode())
		respond.OK(w, map[string]interface{}{
			"status":        "redirect_required",
			"provider":      "oidc_pkce",
			"authorize_url": authURL,
			"state":         state,
			"redirect_uri":  safeRedirect,
		})
		return
	}

	// Step 2: Verify state and exchange authorization code with IdP token endpoint
	if body.State == "" {
		respond.BadRequest(w, "state is required for SSO code exchange")
		return
	}
	cachedDomain, ok := cache.Default().Get(r.Context(), "sso:state:"+body.State)
	if !ok || !strings.EqualFold(cachedDomain, domain) {
		respond.Unauthorized(w, "invalid or expired SSO state")
		return
	}
	_ = cache.Default().Delete(r.Context(), "sso:state:"+body.State)

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", body.AuthCode)
	form.Set("client_id", clientID)
	if clientSecret != "" {
		form.Set("client_secret", clientSecret)
	}
	if callbackURL != "" {
		form.Set("redirect_uri", callbackURL)
	}
	if body.CodeVerifier != "" {
		form.Set("code_verifier", body.CodeVerifier)
	}

	httpClient := &http.Client{Timeout: 8 * time.Second}
	resp, err := httpClient.PostForm(issuer+"/oauth/token", form)
	if err != nil {
		respond.Error(w, http.StatusBadGateway, "failed to contact enterprise identity provider")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		respond.Unauthorized(w, "enterprise identity provider rejected authorization code")
		return
	}

	var tokenResp map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		respond.Error(w, http.StatusBadGateway, "invalid response from enterprise identity provider")
		return
	}

	var emailStr, subStr, nameStr string
	if idTok, ok := tokenResp["id_token"].(string); ok && idTok != "" {
		parts := strings.Split(idTok, ".")
		if len(parts) >= 2 {
			payloadBytes, err := base64.RawURLEncoding.DecodeString(parts[1])
			if err == nil {
				var claims map[string]interface{}
				if jsonErr := json.Unmarshal(payloadBytes, &claims); jsonErr == nil {
					if em, ok := claims["email"].(string); ok {
						emailStr = em
					}
					if s, ok := claims["sub"].(string); ok {
						subStr = s
					}
					if n, ok := claims["name"].(string); ok {
						nameStr = n
					}
				}
			}
		}
	}
	if emailStr == "" {
		if em, ok := tokenResp["email"].(string); ok {
			emailStr = em
		}
	}
	if subStr == "" {
		if s, ok := tokenResp["sub"].(string); ok {
			subStr = s
		}
	}
	if emailStr == "" {
		if subStr != "" {
			emailStr = fmt.Sprintf("%s@%s", subStr, domain)
		} else {
			emailStr = fmt.Sprintf("user@%s", domain)
		}
	}

	userToken := ""
	refreshToken := ""
	var userRecord *models.User

	if db.DB != nil {
		var u models.User
		if err := db.DB.WithContext(r.Context()).Where("email = ?", emailStr).First(&u).Error; err == nil {
			userRecord = &u
		} else {
			// Auto-provision enterprise user
			now := time.Now().UTC()
			u = models.User{
				Email:           emailStr,
				Role:            "mentee",
				OAuthProvider:   "sso",
				OAuthID:         subStr,
				IsActive:        true,
				EmailVerifiedAt: &now,
			}
			if err := db.DB.WithContext(r.Context()).Create(&u).Error; err == nil {
				userRecord = &u
				firstName := nameStr
				lastName := ""
				if parts := strings.SplitN(nameStr, " ", 2); len(parts) == 2 {
					firstName = parts[0]
					lastName = parts[1]
				}
				_ = db.DB.WithContext(r.Context()).Create(&models.Profile{
					UserID:    u.ID,
					FirstName: firstName,
					LastName:  lastName,
				})
			}
		}

		if userRecord != nil {
			tStr, err := auth.GenerateToken(userRecord.ID, userRecord.Role)
			if err == nil {
				userToken = tStr
			}
			refBytes := make([]byte, 32)
			_, _ = rand.Read(refBytes)
			refreshToken = hex.EncodeToString(refBytes)
		}
	}

	respPayload := map[string]interface{}{
		"status":       "verified",
		"provider":     "oidc_pkce",
		"domain":       domain,
		"redirect_uri": safeRedirect,
	}
	if userToken != "" {
		respPayload["token"] = userToken
		respPayload["refresh_token"] = refreshToken
		if userRecord != nil {
			respPayload["user"] = map[string]interface{}{
				"id":    userRecord.ID,
				"email": userRecord.Email,
				"role":  userRecord.Role,
			}
		}
	}

	respond.OK(w, respPayload)
}
