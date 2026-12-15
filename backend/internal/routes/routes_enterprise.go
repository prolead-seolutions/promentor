package routes

import (
	"promentor/pkg/middleware"

	"github.com/go-chi/chi/v5"
)

func registerEnterpriseAndTrustRoutes(r chi.Router, h *handlers) {
	// SCIM 2.0 Enterprise Directory Sync
	r.Route("/scim/v2", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Use(middleware.RequireAnyRole("admin", "super_admin", "enterprise_admin"))
		r.Get("/Users", h.scim.ListUsers)
		r.Post("/Users", h.scim.CreateUser)
		r.Get("/Users/{id}", h.scim.GetUser)
		r.Patch("/Users/{id}", h.scim.PatchUser)
		r.Delete("/Users/{id}", h.scim.DeleteUser)
		r.Get("/ServiceProviderConfig", h.scim.GetServiceProviderConfig)
		r.Get("/Schemas", h.scim.GetSchemas)
	})

	// Trust & Safety
	r.Route("/identity", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.With(middleware.RequirePermission(middleware.Perm_Trust_SubmitID)).Post("/verify", h.trust.SubmitIDVerification)
		r.With(middleware.RequirePermission(middleware.Perm_Trust_SubmitID)).Get("/status", h.trust.GetIDVerificationStatus)
	})

	r.Route("/disputes", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.With(middleware.RequirePermission(middleware.Perm_Trust_OpenDispute)).Post("/", h.trust.OpenDispute)
		r.With(middleware.RequirePermission(middleware.Perm_Trust_OpenDispute)).Get("/", h.trust.ListMyDisputes)
		r.With(middleware.RequirePermission(middleware.Perm_Trust_OpenDispute)).Get("/{id}", h.trust.GetDispute)
		r.With(middleware.RequireAnyRole("admin", "super_admin", "support_agent", "compliance_officer")).Patch("/{id}", h.trust.ResolveDispute)
	})

	r.Route("/reports", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.With(middleware.RequirePermission(middleware.Perm_Trust_CreateReport)).Post("/", h.trust.CreateReport)
	})

	// Enterprise / B2B
	r.Route("/organisations", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Post("/", h.enterprise.CreateOrganisation)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}", h.enterprise.GetOrganisation)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Post("/{id}/members", h.enterprise.AddMember)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/members", h.enterprise.GetMembers)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/dashboard", h.enterprise.GetDashboard)

		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Post("/{id}/stipends", h.enterprise.AllocateStipend)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/stipends", h.enterprise.GetOrgStipends)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/skill-matrix", h.enterprise.GetOrgSkillMatrix)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Get("/{id}/skill-gap-matrix", h.enterprise.GetSkillGapMatrix)
	})

	// Structured Cohort Programs, Mentor Classes & Certification Programmes
	r.Route("/cohorts", func(r chi.Router) {
		r.Get("/", h.enterprise.ListCohortPrograms)
		r.With(middleware.AuthRequired).Get("/mine", h.enterprise.ListMyCohortPrograms)
		r.With(middleware.AuthRequired).Get("/enrollments/me", h.enterprise.GetMyCohortEnrollments)
		r.With(middleware.AuthRequired).Post("/", h.enterprise.CreateCohortProgram)
		r.With(middleware.AuthRequired).Delete("/{id}", h.enterprise.DeleteCohortProgram)
		r.With(middleware.AuthRequired).Post("/{id}/enroll", h.enterprise.EnrollInCohort)
		r.With(middleware.AuthRequired).Post("/{id}/complete", h.enterprise.CompleteCohortProgram)
		r.With(middleware.AuthRequired).Get("/{id}/enrollments", h.enterprise.GetCohortEnrollments)
		r.With(middleware.AuthRequired).Post("/{id}/enrollments/{userID}/approve", h.enterprise.ApproveCohortCompletion)
	})

	r.Route("/learning-paths", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_ManageOrg)).Post("/", h.enterprise.CreateLearningPath)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_Enrol)).Get("/{id}", h.enterprise.GetLearningPath)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_Enrol)).Post("/{id}/enrol", h.enterprise.EnrolLearningPath)
		r.With(middleware.RequirePermission(middleware.Perm_Enterprise_Enrol)).Get("/{id}/progress", h.enterprise.GetLearningPathProgress)
	})

	// Analytics
	r.Route("/analytics", func(r chi.Router) {
		r.Post("/funnel/event", h.analytics.RecordFunnelEvent)
		r.Get("/content/{id}", h.analytics.GetContentAnalytics)
		r.Post("/content/{id}/view", h.analytics.RecordContentView)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.With(middleware.RequirePermission(middleware.Perm_Analytics_View)).Get("/growth", h.analytics.GetUserGrowth)
			r.With(middleware.RequirePermission(middleware.Perm_Analytics_View)).Get("/funnel", h.analytics.GetFunnelMetrics)
			r.With(middleware.RequirePermission(middleware.Perm_Analytics_View)).Get("/platform", h.analytics.GetPlatformHealth)
		})
	})
}
