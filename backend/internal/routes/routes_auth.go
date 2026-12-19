package routes

import (
	"promentor/pkg/middleware"

	"github.com/go-chi/chi/v5"
)

func registerAuthAndUserRoutes(r chi.Router, h *handlers, authLimiter *middleware.AuthRateLimiter) {
	// Auth
	r.Route("/auth", func(r chi.Router) {
		r.Group(func(r chi.Router) {
			r.Use(authLimiter.Limit)
			r.Post("/register", h.user.Register)
			r.Post("/login", h.user.Login)
			r.Post("/refresh", h.user.RefreshToken)
			r.Post("/forgot-password", h.user.ForgotPassword)
			r.Post("/reset-password", h.user.ResetPassword)
			r.Post("/verify-email", h.user.VerifyEmail)
			r.Post("/resend-verification", h.user.ResendVerification)
			r.Post("/sso", h.sso.HandleSSO)
			r.Get("/oauth/{provider}", h.user.InitiateOAuth)
			r.Get("/oauth/{provider}/callback", h.user.OAuthCallback)
			r.Get("/oauth/{provider}/config", h.user.GetOAuthConfig)
			r.Post("/oauth/{provider}", h.user.OAuthLogin)
			r.Post("/oauth/exchange", h.user.ExchangeOAuthCode)
			r.Post("/passkey/login-challenge", h.user.GeneratePasskeyLoginOptions)
			r.Post("/passkey/login", h.user.VerifyPasskeyLogin)
		})

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Post("/logout", h.user.Logout)
			r.Post("/switch-role", h.user.SwitchRole)
			r.Post("/change-password", h.user.ChangePassword)
			r.Post("/mfa/setup", h.user.SetupMFA)
			r.With(authLimiter.Limit).Post("/mfa/verify", h.user.VerifyMFA)
			r.Post("/passkey/register-challenge", h.user.GeneratePasskeyRegisterOptions)
			r.Post("/passkey/register", h.user.VerifyPasskeyRegistration)
			r.Post("/send-verification", h.user.SendEmailVerification)
			r.Delete("/me", h.user.DeleteAccount)
		})
	})

	// Users & Profiles
	r.Route("/users", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Get("/me", h.user.GetMe)
		r.Get("/me/permissions", h.user.GetMyPermissions)
		r.Get("/me/profile", h.user.GetProfile)
		r.Put("/me/profile", h.user.UpdateProfile)
		r.Patch("/me/avatar", h.user.UploadAvatar)
		r.Post("/me/avatar", h.user.UploadAvatar)
		r.Patch("/me/settings", h.user.UpdateSettings)
		r.Patch("/me/preferences", h.user.UpdateUIPreferences)
		r.Get("/me/onboarding", h.user.GetOnboardingChecklist)
		r.Patch("/me/onboarding/{step}", h.user.CompleteOnboardingStep)
		r.Get("/me/activity", h.user.GetUserActivity)

		r.Post("/me/apply-mentor", h.user.ApplyMentor)
		r.Post("/me/kyc-document", h.user.UploadKYCDocument)
		r.Get("/kyc-document/{docID}/signed-url", h.user.GetKYCSignedURL)
		r.Get("/kyc-document/{docID}", h.user.DownloadKYCDocument)
		r.Get("/me/application", h.user.GetMyApplication)
		r.Get("/me/purple-badge", h.user.GetMyPurpleBadge)
		r.Post("/me/purple-badge/submit", h.user.SubmitPurpleBadge)
		r.Delete("/me/purple-badge", h.user.WithdrawPurpleBadge)
		r.Post("/me/purple-badge/pay", h.user.PayPurpleBadge)

		r.With(middleware.RequirePermission(middleware.Perm_Match_Endorse)).Post("/mentors/{mentorID}/endorse", h.user.EndorseSkill)

		r.Get("/me/streak", h.user.GetStreak)
		r.Post("/me/streak/check-in", h.user.RecordDailyCheckIn)
		r.Get("/me/achievements", h.user.GetAchievements)
		r.Get("/me/export-archive", h.user.ExportUserArchive)
	})

	// Matching & Search
	r.Route("/match", func(r chi.Router) {
		r.Use(middleware.OptionalAuth)
		r.With(middleware.CacheControl(60)).Get("/mentors", h.match.SearchMentors)
		r.Get("/mentors/{id}/calendar", h.match.GetMentorCalendar)
		r.With(middleware.CacheControl(120)).Get("/mentors/{id}/badges", h.match.GetMentorBadges)
		r.Get("/mentors/{id}/relationship", h.match.GetRelationship)
		r.With(middleware.CacheControl(300)).Get("/badges", h.match.ListBadges)
		r.Post("/guided-search", h.match.GuidedGoalSearch)

		r.Get("/skill-trees", h.match.ListSkillTrees)
		r.Get("/skill-trees/{id}", h.match.GetSkillTree)
		r.Get("/study-circles", h.match.ListStudyCircles)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Patch("/skill-trees/{id}/nodes/{nodeID}", h.match.UpdateNodeProgress)
			r.Post("/skill-trees/{id}/nodes/{nodeID}", h.match.UpdateNodeProgress)
			r.Post("/study-circles/{id}/join", h.match.JoinStudyCircle)
			r.Post("/study-circles/{id}/leave", h.match.LeaveStudyCircle)
			r.Delete("/study-circles/{id}/leave", h.match.LeaveStudyCircle)

			r.With(middleware.RequirePermission(middleware.Perm_Match_Favorite)).Post("/mentors/{id}/favorite", h.match.AddFavorite)
			r.With(middleware.RequirePermission(middleware.Perm_Match_Favorite)).Delete("/mentors/{id}/favorite", h.match.RemoveFavorite)
			r.With(middleware.RequirePermission(middleware.Perm_Match_Favorite)).Get("/favorites", h.match.GetFavorites)
			r.With(middleware.RequirePermission(middleware.Perm_Match_AwardBadge)).Post("/badges/{mentorID}/award", h.match.AwardBadge)
		})
	})

	// Local Vector AI Insights
	r.Route("/insights", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Get("/fit-score/{mentorID}", h.insights.ComputeFitScore)
		r.Get("/profile-gaps", h.insights.GetProfileGaps)
		r.Get("/similar-sessions/{sessionID}", h.insights.GetSimilarSessions)
		r.Get("/feed", h.insights.GetPersonalisedFeed)
		r.Get("/goal-estimate/{mentorID}", h.insights.GetGoalEstimate)
		r.Get("/session/{sessionID}/tags", h.insights.GetAutoTags)
		r.Get("/session/{sessionID}/sentiment", h.insights.GetSentimentDensity)
	})

	// Marketplace Growth
	r.Route("/marketplace", func(r chi.Router) {
		r.With(middleware.CacheControl(120)).Get("/spotlight", h.marketplace.GetSpotlight)
		r.With(middleware.CacheControl(60)).Get("/packages/{mentorID}", h.marketplace.GetMentorPackages)
		r.Get("/waitlist/{mentorID}", h.marketplace.GetWaitlist)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.With(middleware.RequirePermission(middleware.Perm_Marketplace_CreatePackage)).Post("/packages", h.marketplace.CreatePackage)
			r.With(middleware.RequirePermission(middleware.Perm_Marketplace_CreatePackage)).Delete("/packages/{id}", h.marketplace.DeletePackage)
			r.With(middleware.RequirePermission(middleware.Perm_Marketplace_BuyPackage)).Post("/packages/{id}/buy", h.marketplace.BuyPackage)
			r.Get("/credits", h.marketplace.GetUserCredits)
			r.With(middleware.RequirePermission(middleware.Perm_Marketplace_Waitlist)).Post("/waitlist/{mentorID}", h.marketplace.JoinWaitlist)
			r.With(middleware.RequirePermission(middleware.Perm_Marketplace_Waitlist)).Delete("/waitlist/{mentorID}", h.marketplace.LeaveWaitlist)
		})
	})

	// Gamified Skill Trees
	r.Route("/skill-trees", func(r chi.Router) {
		r.Get("/", h.match.ListSkillTrees)
		r.Get("/{id}", h.match.GetSkillTree)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.With(middleware.RequireAnyRole("admin", "mentor")).Post("/", h.match.CreateSkillTree)
			r.Post("/{id}/nodes/{nodeID}/progress", h.match.UpdateNodeProgress)
		})
	})

	// Peer Study Circles
	r.Route("/study-circles", func(r chi.Router) {
		r.Get("/", h.match.ListStudyCircles)
		r.Get("/{id}/members", h.match.GetCircleMembers)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Post("/", h.match.CreateStudyCircle)
			r.Post("/{id}/join", h.match.JoinStudyCircle)
			r.Post("/{id}/leave", h.match.LeaveStudyCircle)
			r.Delete("/{id}/leave", h.match.LeaveStudyCircle)
		})
	})

	// Reviews & Ratings
	r.Route("/reviews", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.With(middleware.RequirePermission(middleware.Perm_Reviews_Submit)).Post("/", h.review.SubmitReview)
		r.Get("/user/{userID}", h.review.GetUserReviews)
		r.Get("/session/{sessionID}", h.review.GetSessionReview)
		r.With(middleware.RequirePermission(middleware.Perm_Reviews_Reply)).Post("/{id}/reply", h.review.Reply)
		r.Get("/{id}/suggest-templates", h.review.SuggestTemplates)
		r.With(middleware.RequirePermission(middleware.Perm_Reviews_Flag)).Post("/{id}/flag", h.review.FlagReview)
	})
}
