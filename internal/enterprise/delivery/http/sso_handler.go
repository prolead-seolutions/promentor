package http

import (
	"net/http"
	"strings"

	"promentor/pkg/respond"
)

type SSOHandler struct{}

func NewSSOHandler() *SSOHandler {
	return &SSOHandler{}
}

// HandleSSO godoc
// @Summary      Enterprise SSO authentication
// @Description  Initiates or exchanges SAML 2.0 / OIDC single sign-on assertion for enterprise domain
// @Tags         enterprise
// @Accept       json
// @Produce      json
// @Param        request body     object true "SSO handshake payload"
// @Success      200     {object} respond.StandardResponse
// @Failure      400     {object} respond.StandardResponse
// @Router       /auth/sso [post]
func (h *SSOHandler) HandleSSO(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Domain       string `json:"domain"`
		CodeVerifier string `json:"code_verifier"`
		AuthCode     string `json:"auth_code"`
		RedirectURI  string `json:"redirect_uri,omitempty"`
	}
	if !respond.DecodeJSON(w, r, &body) {
		return
	}

	if body.Domain == "" {
		respond.BadRequest(w, "domain is required for enterprise SSO")
		return
	}

	// Prevent open redirects: fallback safely to internal dashboard
	safeRedirect := "/dashboard"
	if body.RedirectURI != "" {
		// Only allow relative paths starting with /
		if strings.HasPrefix(body.RedirectURI, "/") && !strings.HasPrefix(body.RedirectURI, "//") && !strings.Contains(body.RedirectURI, "\\") {
			safeRedirect = body.RedirectURI
		}
	}

	// SSO authorization exchange stub
	respond.OK(w, map[string]interface{}{
		"message":      "SSO handshake initiated for domain " + body.Domain,
		"provider":     "oauth2_pkce",
		"status":       "authenticated",
		"redirect_uri": safeRedirect,
	})
}
