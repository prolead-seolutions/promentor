package routes

import (
	"promentor/pkg/middleware"

	"github.com/go-chi/chi/v5"
)

func registerPaymentRoutes(r chi.Router, h *handlers) {
	// Payments & Monetization
	r.Route("/payments", func(r chi.Router) {
		r.Post("/webhook", h.payment.Webhook)
		r.Get("/split-info", h.payment.GetTransactionSplit)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/", h.payment.ProcessPayment)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/checkout", h.payment.ProcessPayment)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/checkout-session", h.payment.CreateCheckoutSession)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/my", h.payment.GetUserPayments)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/history", h.payment.GetUserPayments)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/{id}", h.payment.GetPayment)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/{id}/invoice.pdf", h.payment.DownloadInvoicePDF)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/{id}/reimbursement-packet", h.payment.GenerateEmployerReimbursementPacket)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/invoices/{id}", h.payment.GetInvoice)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/escrow/{sessionID}/release", h.payment.ReleaseEscrow)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/escrow/{sessionID}/refund", h.payment.RefundEscrow)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/convert", h.payment.ConvertCurrency)

			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewSpend)).Get("/mentee/expenditure", h.payment.GetMenteeExpenditure)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewSpend)).Get("/dashboard/mentee", h.payment.GetMenteeDashboard)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewEarnings)).Get("/mentor/earnings", h.payment.GetMentorEarnings)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewEarnings)).Get("/mentor/analytics", h.payment.GetMentorAnalytics)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewEarnings)).Get("/dashboard/mentor", h.payment.GetMentorDashboard)

			r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Post("/mentor/payout", h.payment.RequestPayout)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Get("/mentor/payouts", h.payment.GetPayouts)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Post("/mentor/connect/onboard", h.payment.OnboardStripeConnect)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Get("/mentor/connect/status", h.payment.GetConnectStatus)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_RequestPayout)).Get("/mentor/connect/dashboard", h.payment.GetConnectDashboard)

			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/setup-intent", h.payment.CreateSetupIntent)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/payment-methods", h.payment.ListPaymentMethods)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Delete("/payment-methods/{id}", h.payment.DeletePaymentMethod)

			r.With(middleware.RequirePermission(middleware.Perm_Payments_Subscribe)).Post("/subscriptions", h.payment.Subscribe)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_Subscribe)).Get("/subscriptions/me", h.payment.GetSubscription)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_Subscribe)).Post("/subscriptions/cancel", h.payment.CancelSubscription)

			r.With(middleware.RequirePermission(middleware.Perm_Payments_CreateCoupon)).Post("/coupons", h.payment.CreateCoupon)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/coupons/validate", h.payment.ValidateCoupon)

			r.With(middleware.RequirePermission(middleware.Perm_Payments_GiftSession)).Post("/gift", h.payment.GiftSession)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_GiftSession)).Post("/gift/redeem", h.payment.RedeemGift)

			r.With(middleware.RequirePermission(middleware.Perm_Payments_Referral)).Get("/referral/me", h.payment.GetReferralInfo)
			r.With(middleware.RequirePermission(middleware.Perm_Payments_Referral)).Post("/referral/apply", h.payment.ApplyReferral)
		})
	})

	// Creator Monetization: Membership Tiers & Surge Pricing
	r.Route("/mentors", func(r chi.Router) {
		r.Get("/{id}/membership-tiers", h.payment.GetMembershipTiers)
		r.Get("/{id}/surge-pricing", h.payment.GetSurgeRules)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthRequired)
			r.Post("/{id}/membership-tiers", h.payment.CreateMembershipTier)
			r.Delete("/{id}/membership-tiers/{tierID}", h.payment.DeleteMembershipTier)
			r.Post("/{id}/surge-pricing", h.payment.SaveSurgeRule)
			r.Post("/membership-tiers/{tierID}/subscribe", h.payment.SubscribeToTier)
			r.Get("/memberships/me", h.payment.GetTierSubscriptions)
		})
	})

	// Milestone Escrow Contracts
	r.Route("/contracts", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.With(middleware.RequirePermission(middleware.Perm_Payments_MakePayment)).Post("/", h.payment.CreateContract)
		r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/", h.payment.ListContracts)
		r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Get("/{id}", h.payment.GetContract)
		r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/milestones/{id}/submit", h.payment.SubmitMilestoneProof)
		r.With(middleware.RequirePermission(middleware.Perm_Payments_ViewOwn)).Post("/milestones/{id}/release", h.payment.ReleaseMilestone)
	})

	// Monthly Mentorship Retainers
	r.Route("/retainers", func(r chi.Router) {
		r.Use(middleware.AuthRequired)
		r.Post("/", h.retainer.SubscribeRetainer)
		r.Get("/", h.retainer.ListMyRetainers)
		r.Post("/{id}/cancel", h.retainer.CancelRetainer)
	})
}
