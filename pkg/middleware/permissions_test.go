package middleware

import (
	"testing"
)

func TestHasPermission_Admin(t *testing.T) {
	// Admin should have every defined permission
	allPerms := []Permission{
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
	}
	for _, p := range allPerms {
		if !HasPermission("admin", p) {
			t.Errorf("admin should have permission %s", p)
		}
	}
}

func TestHasPermission_Mentor(t *testing.T) {
	// Mentor-specific capabilities
	allowed := []Permission{
		Perm_Sessions_ViewOwn, Perm_Sessions_ManageOwn, Perm_Sessions_SetAvail, Perm_Sessions_SetPolicy,
		Perm_Content_Publish, Perm_Content_EditOwn, Perm_Content_DeleteOwn, Perm_Content_CreateSeries,
		Perm_Content_Interact,
		Perm_Payments_RequestPayout, Perm_Payments_ViewEarnings,
		Perm_Reviews_Reply, Perm_Reviews_Flag,
		Perm_Analytics_View,
		Perm_Dev_ManageWebhooks, Perm_Dev_ManageAPIKeys,
		Perm_Match_Favorite,
	}
	for _, p := range allowed {
		if !HasPermission("mentor", p) {
			t.Errorf("mentor should have permission %s", p)
		}
	}

	// Mentor should NOT have these
	denied := []Permission{
		Perm_Sessions_Book,   // mentors don't book sessions, they offer them
		Perm_Payments_MakePayment, // mentors don't pay for sessions
		Perm_Payments_ViewSpend,
		Perm_Marketplace_BuyPackage,
		Perm_Reviews_Submit,  // mentors cannot submit reviews of mentees
		Perm_Match_Endorse,   // only mentees endorse mentors
		Perm_Match_AwardBadge, // only admin
		Perm_Admin_All,
	}
	for _, p := range denied {
		if HasPermission("mentor", p) {
			t.Errorf("mentor should NOT have permission %s", p)
		}
	}
}

func TestHasPermission_Mentee(t *testing.T) {
	// Mentee-specific capabilities
	allowed := []Permission{
		Perm_Sessions_Book, Perm_Sessions_ViewOwn, Perm_Sessions_ManageOwn, Perm_Sessions_JoinGroup,
		Perm_Content_Interact,
		Perm_Payments_MakePayment, Perm_Payments_ViewOwn, Perm_Payments_ViewSpend,
		Perm_Payments_Subscribe, Perm_Payments_GiftSession, Perm_Payments_Referral,
		Perm_Marketplace_BuyPackage, Perm_Marketplace_Waitlist,
		Perm_Reviews_Submit, Perm_Reviews_Flag,
		Perm_Trust_SubmitID, Perm_Trust_OpenDispute, Perm_Trust_CreateReport,
		Perm_Match_Endorse, Perm_Match_Favorite,
	}
	for _, p := range allowed {
		if !HasPermission("mentee", p) {
			t.Errorf("mentee should have permission %s", p)
		}
	}

	// Mentee should NOT have these
	denied := []Permission{
		Perm_Sessions_SetAvail,    // mentors set their availability, not mentees
		Perm_Sessions_SetPolicy,
		Perm_Content_Publish,      // mentees can't publish content
		Perm_Content_EditOwn,
		Perm_Content_DeleteOwn,
		Perm_Content_CreateSeries,
		Perm_Payments_RequestPayout, // mentees don't earn money on the platform
		Perm_Payments_ViewEarnings,
		Perm_Payments_CreateCoupon,
		Perm_Marketplace_CreatePackage,
		Perm_Reviews_Reply,        // only mentors reply to reviews
		Perm_Dev_ManageWebhooks,   // mentees don't get API/webhook access
		Perm_Dev_ManageAPIKeys,
		Perm_Analytics_View,
		Perm_Enterprise_ManageOrg,
		Perm_Match_AwardBadge,
		Perm_Admin_All,
	}
	for _, p := range denied {
		if HasPermission("mentee", p) {
			t.Errorf("mentee should NOT have permission %s", p)
		}
	}
}

func TestHasPermission_UnknownRole(t *testing.T) {
	if HasPermission("guest", Perm_Sessions_Book) {
		t.Error("unknown role 'guest' should not have any permissions")
	}
	if HasPermission("", Perm_Admin_All) {
		t.Error("empty role should not have any permissions")
	}
}

func TestHasPermission_SubAdminPersonas(t *testing.T) {
	// super_admin
	if !HasPermission("super_admin", Perm_Admin_All) {
		t.Error("super_admin should have Perm_Admin_All")
	}

	// finance_manager
	if !HasPermission("finance_manager", Perm_Payments_RequestPayout) {
		t.Error("finance_manager should have Perm_Payments_RequestPayout")
	}
	if HasPermission("finance_manager", Perm_Sessions_SetAvail) {
		t.Error("finance_manager should NOT have Perm_Sessions_SetAvail")
	}

	// content_moderator
	if !HasPermission("content_moderator", Perm_Content_Publish) {
		t.Error("content_moderator should have Perm_Content_Publish")
	}

	// support_agent
	if !HasPermission("support_agent", Perm_Trust_OpenDispute) {
		t.Error("support_agent should have Perm_Trust_OpenDispute")
	}
}

func TestDynamicRoleRegistration(t *testing.T) {
	customRole := "event_speaker"
	customPerms := []Permission{Perm_Content_Publish, Perm_Sessions_ViewOwn}

	RegisterDynamicRole(customRole, customPerms)

	if !HasPermission(customRole, Perm_Content_Publish) {
		t.Errorf("expected %s to have Perm_Content_Publish", customRole)
	}
	if HasPermission(customRole, Perm_Admin_All) {
		t.Errorf("expected %s to NOT have Perm_Admin_All", customRole)
	}

	rolesPerms := GetRolePermissions(customRole)
	if len(rolesPerms) != 2 {
		t.Errorf("expected 2 permissions for %s, got %d", customRole, len(rolesPerms))
	}

	RemoveDynamicRole(customRole)
	if HasPermission(customRole, Perm_Content_Publish) {
		t.Errorf("expected %s to have no permissions after removal", customRole)
	}
}
