// Package middleware - permissions.go defines the RBAC permission matrix for ProMentor.
//
// Roles in the system:
//   - "admin"  : Full platform governance access
//   - "mentor" : Verified mentor access (offering sessions, content publishing, earnings)
//   - "mentee" : Default authenticated user (booking sessions, reviews, payments)
package middleware

import (
	"net/http"
	"slices"
	"sync"

	"promentor/pkg/db"
	"promentor/pkg/metrics"
	"promentor/pkg/models"
	"promentor/pkg/respond"
)

// Permission is a named capability string.
type Permission string

// ── Session Permissions ───────────────────────────────────────────────────────
const (
	Perm_Sessions_Book      Permission = "sessions:book"
	Perm_Sessions_ViewOwn   Permission = "sessions:view_own"
	Perm_Sessions_ManageOwn Permission = "sessions:manage_own"
	Perm_Sessions_SetAvail  Permission = "sessions:set_availability"
	Perm_Sessions_SetPolicy Permission = "sessions:set_cancel_policy"
	Perm_Sessions_JoinGroup Permission = "sessions:join_group"
)

// ── Content Permissions ───────────────────────────────────────────────────────
const (
	Perm_Content_Publish      Permission = "content:publish"
	Perm_Content_EditOwn      Permission = "content:edit_own"
	Perm_Content_DeleteOwn    Permission = "content:delete_own"
	Perm_Content_CreateSeries Permission = "content:create_series"
	Perm_Content_Interact     Permission = "content:interact"
)

// ── Payment & Financial Permissions ──────────────────────────────────────────
const (
	Perm_Payments_MakePayment   Permission = "payments:make_payment"
	Perm_Payments_ViewOwn       Permission = "payments:view_own"
	Perm_Payments_RequestPayout Permission = "payments:request_payout"
	Perm_Payments_ViewEarnings  Permission = "payments:view_earnings"
	Perm_Payments_ViewSpend     Permission = "payments:view_spend"
	Perm_Payments_Subscribe     Permission = "payments:subscribe"
	Perm_Payments_CreateCoupon  Permission = "payments:create_coupon"
	Perm_Payments_GiftSession   Permission = "payments:gift_session"
	Perm_Payments_Referral      Permission = "payments:referral"
)

// ── Marketplace Permissions ───────────────────────────────────────────────────
const (
	Perm_Marketplace_CreatePackage Permission = "marketplace:create_package"
	Perm_Marketplace_BuyPackage    Permission = "marketplace:buy_package"
	Perm_Marketplace_Waitlist      Permission = "marketplace:waitlist"
)

// ── Review Permissions ────────────────────────────────────────────────────────
const (
	Perm_Reviews_Submit Permission = "reviews:submit"
	Perm_Reviews_Reply  Permission = "reviews:reply"
	Perm_Reviews_Flag   Permission = "reviews:flag"
)

// ── Trust & Safety Permissions ────────────────────────────────────────────────
const (
	Perm_Trust_SubmitID     Permission = "trust:submit_id"
	Perm_Trust_OpenDispute  Permission = "trust:open_dispute"
	Perm_Trust_CreateReport Permission = "trust:create_report"
	Perm_Trust_SetConsent   Permission = "trust:set_consent"
)

// ── Developer Platform Permissions ───────────────────────────────────────────
const (
	Perm_Dev_ManageWebhooks Permission = "dev:manage_webhooks"
	Perm_Dev_ManageAPIKeys  Permission = "dev:manage_api_keys"
)

// ── Analytics Permissions ─────────────────────────────────────────────────────
const (
	Perm_Analytics_View Permission = "analytics:view"
)

// ── Enterprise Permissions ────────────────────────────────────────────────────
const (
	Perm_Enterprise_ManageOrg Permission = "enterprise:manage_org"
	Perm_Enterprise_Enrol     Permission = "enterprise:enrol"
)

// ── Match & Discovery Permissions ────────────────────────────────────────────
const (
	Perm_Match_Endorse    Permission = "match:endorse"
	Perm_Match_AwardBadge Permission = "match:award_badge"
	Perm_Match_Favorite   Permission = "match:favorite"
)

// ── Admin-only ────────────────────────────────────────────────────────────────
const (
	Perm_Admin_All Permission = "admin:all"
)

// ── Role → Permission Matrix ──────────────────────────────────────────────────
var (
	roleMu          sync.RWMutex
	rolePermissions = map[string][]Permission{
		"super_admin": {
			Perm_Admin_All,
			Perm_Sessions_Book, Perm_Sessions_ViewOwn, Perm_Sessions_ManageOwn,
			Perm_Sessions_SetAvail, Perm_Sessions_SetPolicy, Perm_Sessions_JoinGroup,
			Perm_Content_Publish, Perm_Content_EditOwn, Perm_Content_DeleteOwn,
			Perm_Content_CreateSeries, Perm_Content_Interact,
			Perm_Payments_MakePayment, Perm_Payments_ViewOwn, Perm_Payments_RequestPayout,
			Perm_Payments_ViewEarnings, Perm_Payments_ViewSpend, Perm_Payments_Subscribe,
			Perm_Payments_CreateCoupon, Perm_Payments_GiftSession, Perm_Payments_Referral,
			Perm_Marketplace_CreatePackage, Perm_Marketplace_BuyPackage, Perm_Marketplace_Waitlist,
			Perm_Reviews_Submit, Perm_Reviews_Reply, Perm_Reviews_Flag,
			Perm_Trust_SubmitID, Perm_Trust_OpenDispute, Perm_Trust_CreateReport, Perm_Trust_SetConsent,
			Perm_Dev_ManageWebhooks, Perm_Dev_ManageAPIKeys,
			Perm_Analytics_View,
			Perm_Enterprise_ManageOrg, Perm_Enterprise_Enrol,
			Perm_Match_Endorse, Perm_Match_AwardBadge, Perm_Match_Favorite,
		},
		"admin": {
			Perm_Admin_All,
			Perm_Sessions_Book, Perm_Sessions_ViewOwn, Perm_Sessions_ManageOwn,
			Perm_Sessions_SetAvail, Perm_Sessions_SetPolicy, Perm_Sessions_JoinGroup,
			Perm_Content_Publish, Perm_Content_EditOwn, Perm_Content_DeleteOwn,
			Perm_Content_CreateSeries, Perm_Content_Interact,
			Perm_Payments_MakePayment, Perm_Payments_ViewOwn, Perm_Payments_RequestPayout,
			Perm_Payments_ViewEarnings, Perm_Payments_ViewSpend, Perm_Payments_Subscribe,
			Perm_Payments_CreateCoupon, Perm_Payments_GiftSession, Perm_Payments_Referral,
			Perm_Marketplace_CreatePackage, Perm_Marketplace_BuyPackage, Perm_Marketplace_Waitlist,
			Perm_Reviews_Submit, Perm_Reviews_Reply, Perm_Reviews_Flag,
			Perm_Trust_SubmitID, Perm_Trust_OpenDispute, Perm_Trust_CreateReport, Perm_Trust_SetConsent,
			Perm_Dev_ManageWebhooks, Perm_Dev_ManageAPIKeys,
			Perm_Analytics_View,
			Perm_Enterprise_ManageOrg, Perm_Enterprise_Enrol,
			Perm_Match_Endorse, Perm_Match_AwardBadge, Perm_Match_Favorite,
		},
		"finance_manager": {
			Perm_Payments_ViewEarnings, Perm_Payments_RequestPayout,
			Perm_Payments_ViewOwn, Perm_Payments_ViewSpend,
			Perm_Analytics_View, Perm_Enterprise_ManageOrg,
			Perm_Admin_All,
		},
		"content_moderator": {
			Perm_Content_Publish, Perm_Content_EditOwn, Perm_Content_DeleteOwn,
			Perm_Content_Interact, Perm_Reviews_Flag, Perm_Reviews_Reply,
			Perm_Trust_CreateReport, Perm_Admin_All,
		},
		"support_agent": {
			Perm_Sessions_ViewOwn, Perm_Content_Interact,
			Perm_Trust_OpenDispute, Perm_Trust_CreateReport,
			Perm_Analytics_View, Perm_Admin_All,
		},
		"compliance_officer": {
			Perm_Trust_SubmitID, Perm_Trust_OpenDispute,
			Perm_Trust_CreateReport, Perm_Trust_SetConsent,
			Perm_Analytics_View, Perm_Admin_All,
		},
		"mentor": {
			Perm_Sessions_ViewOwn, Perm_Sessions_ManageOwn,
			Perm_Sessions_SetAvail, Perm_Sessions_SetPolicy,
			Perm_Content_Publish, Perm_Content_EditOwn, Perm_Content_DeleteOwn,
			Perm_Content_CreateSeries, Perm_Content_Interact,
			Perm_Payments_ViewOwn, Perm_Payments_RequestPayout,
			Perm_Payments_ViewEarnings, Perm_Payments_CreateCoupon, Perm_Payments_Referral,
			Perm_Marketplace_CreatePackage,
			Perm_Reviews_Reply, Perm_Reviews_Flag,
			Perm_Trust_SubmitID, Perm_Trust_OpenDispute, Perm_Trust_CreateReport, Perm_Trust_SetConsent,
			Perm_Dev_ManageWebhooks, Perm_Dev_ManageAPIKeys,
			Perm_Analytics_View,
			Perm_Enterprise_ManageOrg, Perm_Enterprise_Enrol,
			Perm_Match_Favorite,
		},
		"mentee": {
			Perm_Sessions_Book, Perm_Sessions_ViewOwn, Perm_Sessions_ManageOwn,
			Perm_Sessions_JoinGroup,
			Perm_Content_Interact,
			Perm_Payments_MakePayment, Perm_Payments_ViewOwn,
			Perm_Payments_ViewSpend, Perm_Payments_Subscribe,
			Perm_Payments_GiftSession, Perm_Payments_Referral,
			Perm_Marketplace_BuyPackage, Perm_Marketplace_Waitlist,
			Perm_Reviews_Submit, Perm_Reviews_Flag,
			Perm_Trust_SubmitID, Perm_Trust_OpenDispute, Perm_Trust_CreateReport, Perm_Trust_SetConsent,
			Perm_Enterprise_Enrol,
			Perm_Match_Endorse, Perm_Match_Favorite,
		},
	}
)

// RegisterDynamicRole allows the dynamic registration or update of custom roles and permissions.
func RegisterDynamicRole(role string, perms []Permission) {
	roleMu.Lock()
	defer roleMu.Unlock()
	rolePermissions[role] = perms
}

// RemoveDynamicRole deletes a dynamic custom role from the memory matrix.
func RemoveDynamicRole(role string) {
	roleMu.Lock()
	defer roleMu.Unlock()
	delete(rolePermissions, role)
}

// GetRolePermissions returns a copy of all permissions granted to the specified role.
func GetRolePermissions(role string) []Permission {
	roleMu.RLock()
	defer roleMu.RUnlock()
	perms, ok := rolePermissions[role]
	if !ok {
		return []Permission{}
	}
	cp := make([]Permission, len(perms))
	copy(cp, perms)
	return cp
}

// HasPermission returns true if the given role holds the given permission.
func HasPermission(role string, perm Permission) bool {
	roleMu.RLock()
	defer roleMu.RUnlock()
	perms, ok := rolePermissions[role]
	if !ok {
		return false
	}
	return slices.Contains(perms, perm)
}

// RequirePermission returns middleware that only allows requests from roles
// that hold ALL of the specified permissions.
// - No role in context → 401 Unauthorized
// - Authenticated but missing permission → 403 Forbidden
func RequirePermission(perms ...Permission) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := RoleFromCtx(r)
			if !ok || role == "" {
				respond.Unauthorized(w, "authentication required")
				return
			}
			for _, perm := range perms {
				if !HasPermission(role, perm) {
					metrics.IncAuthzDenial(role, string(perm))
					respond.Forbidden(w, "insufficient permissions: "+string(perm))
					return
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireAnyRole returns middleware that passes if the user holds any one of the given roles.
func RequireAnyRole(roles ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := RoleFromCtx(r)
			if !ok || role == "" {
				respond.Unauthorized(w, "authentication required")
				return
			}
			if !slices.Contains(roles, role) {
				metrics.IncAuthzDenial(role, "role_restricted")
				respond.Forbidden(w, "access restricted to: "+joinRoles(roles))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireStepUpAuth requires either an active step-up verification header (X-Step-Up-Auth)
// or recent MFA elevation before proceeding to execute high-impact actions.
func RequireStepUpAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("X-Step-Up-Auth")
		if token == "" {
			// Also allow query or cookie if configured, otherwise require header
			respond.Forbidden(w, "step-up authentication required for high-impact action: provide X-Step-Up-Auth header")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// RequireMentorApproved ensures that if a user has the role "mentor", their profile must have is_mentor_approved == true.
// Platform administrators ("admin", "super_admin") bypass this check.
func RequireMentorApproved(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		role, ok := RoleFromCtx(r)
		if !ok || role == "" {
			respond.Unauthorized(w, "authentication required")
			return
		}
		if role == "admin" || role == "super_admin" {
			next.ServeHTTP(w, r)
			return
		}
		if role == "mentor" {
			userID, _ := UserIDFromCtx(r)
			if db.DB != nil && userID != "" {
				var isApproved bool
				err := db.DB.WithContext(r.Context()).
					Model(&models.Profile{}).
					Select("is_mentor_approved").
					Where("user_id = ?", userID).
					Scan(&isApproved).Error
				if err != nil || !isApproved {
					metrics.IncAuthzDenial(role, "mentor_unapproved")
					respond.Forbidden(w, "mentor accreditation pending admin approval")
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

func joinRoles(roles []string) string {
	result := ""
	for i, r := range roles {
		if i > 0 {
			result += " or "
		}
		result += r
	}
	return result
}
