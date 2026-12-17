package http

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"promentor/internal/payment/domain"
	"promentor/pkg/config"
	"promentor/pkg/db"
	"promentor/pkg/middleware"
	"promentor/pkg/models"
	"promentor/pkg/pdf"
	"promentor/pkg/respond"

	"github.com/go-chi/chi/v5"
)

// PaymentHandler handles HTTP requests for payments, escrow, dashboards, payouts, and subscriptions.
type PaymentHandler struct {
	PUsecase domain.PaymentUsecase
}

func NewPaymentHandler(pu domain.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{PUsecase: pu}
}

// ProcessPayment godoc
// @Summary      Process payment / create escrow
// @Description  Creates a payment intent, charges mentee and holds funds in escrow for a session
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.CreatePaymentRequest true "Payment request"
// @Success      201     {object}  respond.StandardResponse{data=domain.Payment}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Router       /payments [post]
func (h *PaymentHandler) ProcessPayment(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.CreatePaymentRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.SessionID == "" && !req.IsGift {
		respond.BadRequest(w, "session_id is required")
		return
	}
	if req.MentorID == "" {
		respond.BadRequest(w, "mentor_id is required")
		return
	}

	payment, err := h.PUsecase.ProcessPayment(r.Context(), menteeID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, payment)
}

// ProcessSessionPayment godoc
// @Summary      Process payment for a specific session
// @Description  Processes payment for a mentorship session using session ID in path
// @Tags         payments, sessions
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id   path     string                     true "Session ID"
// @Param        body body     domain.CreatePaymentRequest false "Payment Request"
// @Success      201  {object} respond.StandardResponse{data=domain.Payment}
// @Router       /sessions/{id}/pay [post]
func (h *PaymentHandler) ProcessSessionPayment(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sessionID := chi.URLParam(r, "id")

	var req domain.CreatePaymentRequest
	_ = respond.DecodeJSON(w, r, &req)
	req.SessionID = sessionID
	role, _ := middleware.RoleFromCtx(r)

	if db.DB != nil && sessionID != "" {
		var sess models.Session
		if err := db.DB.WithContext(r.Context()).Select("id, mentee_id, mentor_id, is_intro, intro_rate_cents").Where("id = ?", sessionID).First(&sess).Error; err != nil {
			respond.NotFound(w, "session not found")
			return
		}
		if role != "admin" && role != "super_admin" && sess.MenteeID != menteeID {
			respond.Forbidden(w, "not authorized to pay for this session")
			return
		}
		req.MentorID = sess.MentorID
		if sess.IsIntro && sess.IntroRateCents > 0 {
			req.AmountCents = sess.IntroRateCents
		} else {
			var prof models.Profile
			if err := db.DB.WithContext(r.Context()).Select("hourly_rate_cents").Where("user_id = ?", sess.MentorID).First(&prof).Error; err == nil && prof.HourlyRateCents > 0 {
				req.AmountCents = prof.HourlyRateCents
			}
		}
	}

	if req.AmountCents <= 0 {
		req.AmountCents = 7500 // fallback session rate
	}
	if req.MentorID == "" {
		req.MentorID = "session-mentor"
	}
	if req.Currency == "" {
		req.Currency = "USD"
	}

	payment, err := h.PUsecase.ProcessPayment(r.Context(), menteeID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, payment)
}

// Webhook handles Stripe webhook events with HMAC signature validation.
// @Summary      Stripe Webhook
// @Description  Receives asynchronous webhook callbacks from Stripe
// @Tags         payments
// @Accept       json
// @Produce      json
// @Param        Stripe-Signature header    string                     false "Webhook signature"
// @Param        request          body      domain.WebhookEventRequest true  "Stripe Event"
// @Success      200              {object}  respond.StandardResponse
// @Failure      400              {object}  respond.StandardResponse
// @Failure      401              {object}  respond.StandardResponse
// @Router       /payments/webhook [post]
func (h *PaymentHandler) Webhook(w http.ResponseWriter, r *http.Request) {
	sigHeader := r.Header.Get("Stripe-Signature")
	webhookSecret := config.Get("STRIPE_WEBHOOK_SECRET", "")
	env := strings.ToLower(strings.TrimSpace(config.Get("APP_ENV", "development")))

	if (env == "production" || env == "prod" || env == "staging" || env == "stage") && (webhookSecret == "" || sigHeader == "") {
		respond.Unauthorized(w, "Stripe-Signature header and webhook secret are required in production")
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		respond.BadRequest(w, "failed to read body")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	if webhookSecret != "" {
		if sigHeader == "" || !verifyStripeSignature(bodyBytes, sigHeader, webhookSecret) {
			respond.Unauthorized(w, "invalid webhook signature")
			return
		}
	}

	var req domain.WebhookEventRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	// Try extracting Stripe event ID from raw body if not directly specified
	if req.EventID == "" {
		var rawMap map[string]interface{}
		if jsonErr := json.Unmarshal(bodyBytes, &rawMap); jsonErr == nil {
			if idStr, ok := rawMap["id"].(string); ok && strings.HasPrefix(idStr, "evt_") {
				req.EventID = idStr
			}
		}
	}

	if err := h.PUsecase.HandleWebhook(r.Context(), &req, sigHeader); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"received": "true"})
}

func verifyStripeSignature(payload []byte, sigHeader, secret string) bool {
	var timestamp, signature string
	parts := strings.Split(sigHeader, ",")
	for _, p := range parts {
		kv := strings.SplitN(strings.TrimSpace(p), "=", 2)
		if len(kv) == 2 {
			switch kv[0] {
			case "t":
				timestamp = kv[1]
			case "v1":
				signature = kv[1]
			}
		}
	}
	if timestamp == "" || signature == "" {
		return false
	}

	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}
	// Replay defense: Reject events older than 300 seconds (5 min) or more than 60s in future
	diff := time.Now().UTC().Unix() - ts
	if diff > 300 || diff < -60 {
		return false
	}

	signedPayload := fmt.Sprintf("%s.%s", timestamp, string(payload))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signedPayload))
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(signature), []byte(expected))
}

// GetPayment godoc
// @Summary      Get payment details
// @Description  Returns payment details by ID
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Param        id  path      string true "Payment ID"
// @Success      200 {object}  respond.StandardResponse{data=domain.Payment}
// @Failure      403 {object}  respond.StandardResponse
// @Failure      404 {object}  respond.StandardResponse
// @Failure      500 {object}  respond.StandardResponse
// @Router       /payments/{id} [get]
func (h *PaymentHandler) GetPayment(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	id := chi.URLParam(r, "id")
	payment, err := h.PUsecase.GetPayment(r.Context(), id)
	if err != nil {
		if errors.Is(err, domain.ErrPaymentNotFound) {
			respond.NotFound(w, "payment not found")
			return
		}
		respond.InternalError(w)
		return
	}

	// IDOR Protection: Verify caller is mentee, mentor, or admin
	if role != "admin" && payment.MenteeID != callerID && payment.MentorID != callerID {
		respond.Forbidden(w, "access denied: you do not have permission to view this payment")
		return
	}

	respond.OK(w, payment)
}

// GetUserPayments godoc
// @Summary      Get user payments
// @Description  Returns transaction history for the authenticated user
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=[]domain.Payment}
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/my [get]
func (h *PaymentHandler) GetUserPayments(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	payments, err := h.PUsecase.GetUserPayments(r.Context(), userID, role)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, payments)
}

// ReleaseEscrow godoc
// @Summary      Release escrow
// @Description  Releases escrowed funds to the mentor upon successful session completion
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Param        sessionID path     string true "Session ID"
// @Success      200       {object} respond.StandardResponse
// @Failure      400       {object} respond.StandardResponse
// @Router       /payments/escrow/{sessionID}/release [post]
func (h *PaymentHandler) ReleaseEscrow(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	userID, _ := middleware.UserIDFromCtx(r)
	role, _ := middleware.RoleFromCtx(r)
	if err := h.PUsecase.ReleaseEscrow(r.Context(), sessionID, userID, role); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	if (role == "admin" || role == "super_admin" || role == "finance_manager") && db.DB != nil {
		_ = db.DB.WithContext(r.Context()).Create(&models.AuditLog{
			ActorID:    userID,
			Action:     "admin_escrow_release",
			TargetType: "session",
			TargetID:   sessionID,
			Details:    fmt.Sprintf("Admin %s released escrow for session %s", userID, sessionID),
			IPAddress:  r.RemoteAddr,
			CreatedAt:  time.Now().UTC(),
		}).Error
	}

	respond.OK(w, map[string]string{"message": "escrow released successfully"})
}

// RefundEscrow godoc
// @Summary      Refund escrow
// @Description  Refunds escrowed funds back to the mentee
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Param        sessionID path     string true "Session ID"
// @Success      200       {object} respond.StandardResponse
// @Failure      400       {object} respond.StandardResponse
// @Router       /payments/escrow/{sessionID}/refund [post]
func (h *PaymentHandler) RefundEscrow(w http.ResponseWriter, r *http.Request) {
	sessionID := chi.URLParam(r, "sessionID")
	userID, _ := middleware.UserIDFromCtx(r)
	role, _ := middleware.RoleFromCtx(r)
	if err := h.PUsecase.RefundEscrow(r.Context(), sessionID, userID, role); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}

	if (role == "admin" || role == "super_admin" || role == "finance_manager") && db.DB != nil {
		_ = db.DB.WithContext(r.Context()).Create(&models.AuditLog{
			ActorID:    userID,
			Action:     "admin_escrow_refund",
			TargetType: "session",
			TargetID:   sessionID,
			Details:    fmt.Sprintf("Admin %s refunded escrow for session %s", userID, sessionID),
			IPAddress:  r.RemoteAddr,
			CreatedAt:  time.Now().UTC(),
		}).Error
	}

	respond.OK(w, map[string]string{"message": "escrow refunded successfully"})
}

// GetMentorDashboard godoc
// @Summary      Mentor dashboard
// @Description  Summary of mentor revenue and payouts
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=domain.MentorEarningsSummary}
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/dashboard/mentor [get]
func (h *PaymentHandler) GetMentorDashboard(w http.ResponseWriter, r *http.Request) {
	h.GetMentorEarnings(w, r)
}

// GetMenteeDashboard godoc
// @Summary      Mentee dashboard
// @Description  Summary of mentee spending and session hours
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=domain.MenteeExpenditureSummary}
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/dashboard/mentee [get]
func (h *PaymentHandler) GetMenteeDashboard(w http.ResponseWriter, r *http.Request) {
	h.GetMenteeExpenditure(w, r)
}

// GetMentorEarnings godoc
// @Summary      Mentor earnings summary
// @Description  Returns total earnings, pending escrow, and available balance
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=domain.MentorEarningsSummary}
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/earnings/mentor [get]
func (h *PaymentHandler) GetMentorEarnings(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	earnings, err := h.PUsecase.GetMentorEarnings(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, earnings)
}

// GetMentorAnalytics godoc
// @Summary      Mentor revenue analytics
// @Description  Detailed breakdown of monthly earnings, booking counts, and projections
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=domain.MentorRevenueAnalytics}
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/analytics/mentor [get]
func (h *PaymentHandler) GetMentorAnalytics(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	analytics, err := h.PUsecase.GetMentorAnalytics(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, analytics)
}

// GetMenteeExpenditure godoc
// @Summary      Mentee spending breakdown
// @Description  Returns lifetime expenditure, active bookings, and category distribution
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=domain.MenteeExpenditureSummary}
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/expenditure/mentee [get]
func (h *PaymentHandler) GetMenteeExpenditure(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	exp, err := h.PUsecase.GetMenteeExpenditure(r.Context(), menteeID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, exp)
}

// GetInvoice godoc
// @Summary      Get invoice PDF/HTML data
// @Description  Returns structured invoice metadata for a completed transaction
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Payment ID"
// @Success      200 {object} respond.StandardResponse{data=domain.InvoiceDetails}
// @Failure      404 {object} respond.StandardResponse
// @Router       /payments/{id}/invoice [get]
func (h *PaymentHandler) GetInvoice(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)

	paymentID := chi.URLParam(r, "id")
	inv, err := h.PUsecase.GetInvoiceDetails(r.Context(), paymentID)
	if err != nil {
		respond.NotFound(w, "invoice not found")
		return
	}

	// IDOR Protection: Verify caller is mentee, mentor, or admin
	if role != "admin" && inv.MenteeID != callerID && inv.MentorID != callerID {
		respond.Forbidden(w, "access denied: you do not have permission to view this invoice")
		return
	}

	respond.OK(w, inv)
}

// RequestPayout godoc
// @Summary      Request payout
// @Description  Requests a payout of available earnings to Stripe/bank
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.RequestPayoutRequest true "Payout request"
// @Success      201     {object} respond.StandardResponse{data=domain.Payout}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /payments/payouts [post]
func (h *PaymentHandler) RequestPayout(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.RequestPayoutRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.AmountCents <= 0 || req.PayoutDestination == "" {
		respond.BadRequest(w, "amount_cents and payout_destination are required")
		return
	}

	payout, err := h.PUsecase.RequestPayout(r.Context(), mentorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, payout)
}

// GetPayouts godoc
// @Summary      List mentor payouts
// @Description  Returns history of requested and processed payouts
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=[]domain.Payout}
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/payouts [get]
func (h *PaymentHandler) GetPayouts(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	payouts, err := h.PUsecase.GetPayouts(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, payouts)
}

// Subscribe godoc
// @Summary      Subscribe to a mentor membership tier
// @Description  Creates a monthly subscription to access ongoing mentorship
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.SubscribeRequest true "Subscribe request"
// @Success      201     {object} respond.StandardResponse{data=domain.Subscription}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /payments/subscriptions [post]
func (h *PaymentHandler) Subscribe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.SubscribeRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	sub, err := h.PUsecase.Subscribe(r.Context(), userID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, sub)
}

// GetSubscription godoc
// @Summary      Get user subscription
// @Description  Returns the active mentorship subscription status
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=domain.Subscription}
// @Failure      401 {object} respond.StandardResponse
// @Failure      404 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/subscriptions/my [get]
func (h *PaymentHandler) GetSubscription(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	sub, err := h.PUsecase.GetSubscription(r.Context(), userID)
	if err != nil {
		if errors.Is(err, domain.ErrSubscriptionNotFound) {
			respond.OK(w, &domain.Subscription{
				UserID: userID,
				Tier:   "free",
				Status: "inactive",
			})
			return
		}
		respond.InternalError(w)
		return
	}
	respond.OK(w, sub)
}

// CancelSubscription godoc
// @Summary      Cancel mentorship subscription
// @Description  Cancels the user's active premium subscription
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Failure      400 {object} respond.StandardResponse
// @Router       /payments/subscriptions/cancel [post]
func (h *PaymentHandler) CancelSubscription(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	if err := h.PUsecase.CancelSubscription(r.Context(), userID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "subscription canceled successfully"})
}

// SubscribeNewsletter godoc
// @Summary      Subscribe to weekly operator newsletter
// @Description  Public newsletter subscription
// @Tags         newsletter
// @Accept       json
// @Produce      json
// @Success      200 {object} respond.StandardResponse
// @Router       /newsletter/subscribe [post]
func (h *PaymentHandler) SubscribeNewsletter(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email  string `json:"email"`
		Source string `json:"source"`
	}
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Email == "" {
		respond.BadRequest(w, "email is required")
		return
	}
	if err := h.PUsecase.SubscribeNewsletter(r.Context(), req.Email, req.Source); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "subscribed successfully"})
}

// CreateCoupon godoc
// @Summary      Create promo discount coupon
// @Description  Creates a promotional coupon code
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateCouponRequest true "Coupon request"
// @Success      201     {object} respond.StandardResponse{data=domain.Coupon}
// @Failure      400     {object} respond.StandardResponse
// @Router       /payments/coupons [post]
func (h *PaymentHandler) CreateCoupon(w http.ResponseWriter, r *http.Request) {
	var req domain.CreateCouponRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	c, err := h.PUsecase.CreateCoupon(r.Context(), &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, c)
}

// ValidateCoupon godoc
// @Summary      Validate promo coupon
// @Description  Validates a coupon code and calculates potential discount
// @Tags         payments
// @Produce      json
// @Param        code query    string true "Coupon code"
// @Success      200  {object} respond.StandardResponse
// @Failure      400  {object} respond.StandardResponse
// @Router       /payments/coupons/validate [get]
func (h *PaymentHandler) ValidateCoupon(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	discount, coupon, err := h.PUsecase.ValidateCoupon(r.Context(), code, 10000)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]interface{}{
		"valid":          true,
		"coupon":         coupon,
		"discount_cents": discount,
	})
}

// GiftSession godoc
// @Summary      Gift session to another user
// @Description  Purchases a mentorship session credit as a gift voucher
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.GiftSessionRequest true "Gift session request"
// @Success      201     {object} respond.StandardResponse{data=domain.SessionGift}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /payments/gift [post]
func (h *PaymentHandler) GiftSession(w http.ResponseWriter, r *http.Request) {
	payerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.GiftSessionRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	gift, err := h.PUsecase.GiftSession(r.Context(), payerID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, gift)
}

// RedeemGift godoc
// @Summary      Redeem session gift voucher
// @Description  Redeems a gift code into session credit for the authenticated user
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.RedeemGiftRequest true "Redeem gift request"
// @Success      200     {object} respond.StandardResponse{data=domain.SessionGift}
// @Failure      400     {object} respond.StandardResponse
// @Failure      401     {object} respond.StandardResponse
// @Router       /payments/gift/redeem [post]
func (h *PaymentHandler) RedeemGift(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.RedeemGiftRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	gift, err := h.PUsecase.RedeemGift(r.Context(), userID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, gift)
}

// GetReferralInfo godoc
// @Summary      Get user referral dashboard
// @Description  Returns user's unique referral code, invite link, and reward balance
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=domain.ReferralInfo}
// @Failure      401 {object} respond.StandardResponse
// @Failure      500 {object} respond.StandardResponse
// @Router       /payments/referral [get]
func (h *PaymentHandler) GetReferralInfo(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	info, err := h.PUsecase.GetReferralInfo(r.Context(), userID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, info)
}

// ApplyReferral godoc
// @Summary      Apply referral code
// @Description  Applies an invite referral code for new user onboarding credit
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Param        code query    string true "Referral code"
// @Success      200  {object} respond.StandardResponse
// @Failure      400  {object} respond.StandardResponse
// @Failure      401  {object} respond.StandardResponse
// @Router       /payments/referral/apply [post]
func (h *PaymentHandler) ApplyReferral(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	code := r.URL.Query().Get("code")
	if code == "" {
		respond.BadRequest(w, "referral code is required")
		return
	}
	if err := h.PUsecase.ProcessReferralSignup(r.Context(), code, userID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "referral reward applied"})
}

// CreateCheckoutSession godoc
// @Summary      Create Stripe Checkout Session
// @Description  Creates a Stripe hosted checkout session for paying session fees
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.CreateCheckoutSessionRequest true "Checkout session request"
// @Success      200     {object}  respond.StandardResponse{data=domain.CheckoutSessionResponse}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Router       /payments/checkout-session [post]
func (h *PaymentHandler) CreateCheckoutSession(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req domain.CreateCheckoutSessionRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	res, err := h.PUsecase.CreateCheckoutSession(r.Context(), menteeID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, res)
}

// ConvertCurrency godoc
// @Summary      Convert currency
// @Description  Converts an amount between supported currencies
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body      domain.CurrencyConversionRequest true "Conversion request"
// @Success      200     {object}  respond.StandardResponse{data=domain.CurrencyConversionResponse}
// @Failure      400     {object}  respond.StandardResponse
// @Router       /payments/convert [post]
func (h *PaymentHandler) ConvertCurrency(w http.ResponseWriter, r *http.Request) {
	var req domain.CurrencyConversionRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	converted, rate, err := h.PUsecase.ConvertCurrency(r.Context(), req.AmountCents, req.FromCurrency, req.ToCurrency)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, &domain.CurrencyConversionResponse{
		OriginalAmountCents:  req.AmountCents,
		ConvertedAmountCents: converted,
		FromCurrency:         req.FromCurrency,
		ToCurrency:           req.ToCurrency,
		ExchangeRate:         rate,
	})
}

// CreateMembershipTier godoc
// @Summary      Create mentor membership tier
// @Description  Creates a VIP/patron membership tier for recurring mentorship perks
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path      string                           true "Mentor ID"
// @Param        request body      domain.CreateMembershipTierRequest true "Tier definition"
// @Success      201     {object}  respond.StandardResponse{data=domain.MembershipTierDTO}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Failure      403     {object}  respond.StandardResponse
// @Router       /mentors/{id}/membership-tiers [post]
func (h *PaymentHandler) CreateMembershipTier(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	mentorID := chi.URLParam(r, "id")
	role, _ := middleware.RoleFromCtx(r)
	if role != "admin" && callerID != mentorID {
		respond.Forbidden(w, "only the mentor or admin can create membership tiers")
		return
	}

	var req domain.CreateMembershipTierRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if req.Name == "" || req.PriceCents <= 0 {
		respond.BadRequest(w, "name and positive price_cents are required")
		return
	}

	tier, err := h.PUsecase.CreateMembershipTier(r.Context(), mentorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, tier)
}

// GetMembershipTiers godoc
// @Summary      Get mentor membership tiers
// @Description  Returns active membership tiers offered by a mentor
// @Tags         payments
// @Produce      json
// @Param        id  path      string true "Mentor ID"
// @Success      200 {object}  respond.StandardResponse{data=[]domain.MembershipTierDTO}
// @Failure      500 {object}  respond.StandardResponse
// @Router       /mentors/{id}/membership-tiers [get]
func (h *PaymentHandler) GetMembershipTiers(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "id")
	tiers, err := h.PUsecase.GetMembershipTiers(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, tiers)
}

// DeleteMembershipTier deactivates a membership tier owned by the mentor.
func (h *PaymentHandler) DeleteMembershipTier(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	mentorID := chi.URLParam(r, "id")
	tierID := chi.URLParam(r, "tierID")
	role, _ := middleware.RoleFromCtx(r)
	if role != "admin" && callerID != mentorID {
		respond.Forbidden(w, "only the mentor or admin can delete membership tiers")
		return
	}
	if err := h.PUsecase.DeactivateMembershipTier(r.Context(), tierID, mentorID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]interface{}{"success": true})
}

// GetTransactionSplit returns the platform's transparent transaction split schedule.
func (h *PaymentHandler) GetTransactionSplit(w http.ResponseWriter, r *http.Request) {
	respond.OK(w, map[string]interface{}{
		"model":                        "transaction_split",
		"platform_subscription_cents":  0,
		"mentor_share_percent":         85,
		"platform_fee_percent":         15,
		"masterclass_mentor_percent":   70,
		"masterclass_platform_percent": 30,
		"description":                  "No platform subscription. Every 1:1 session, package, mentor plan, and live class is split 85% to the mentor and 15% platform fee.",
	})
}

// SubscribeToTier godoc
// @Summary      Subscribe to a mentor's membership tier
// @Description  Subscribes mentee to a recurring mentor club tier
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Param        tierID path      string true "Tier ID"
// @Success      201    {object}  respond.StandardResponse{data=domain.TierSubscriptionDTO}
// @Failure      400    {object}  respond.StandardResponse
// @Failure      401    {object}  respond.StandardResponse
// @Router       /mentors/membership-tiers/{tierID}/subscribe [post]
func (h *PaymentHandler) SubscribeToTier(w http.ResponseWriter, r *http.Request) {
	subscriberID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	tierID := chi.URLParam(r, "tierID")
	sub, err := h.PUsecase.SubscribeToTier(r.Context(), subscriberID, tierID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, sub)
}

// GetTierSubscriptions godoc
// @Summary      Get user's tier subscriptions
// @Description  Returns all active mentor tier subscriptions for the caller
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object}  respond.StandardResponse{data=[]domain.TierSubscriptionDTO}
// @Failure      401 {object}  respond.StandardResponse
// @Failure      500 {object}  respond.StandardResponse
// @Router       /mentors/memberships/me [get]
func (h *PaymentHandler) GetTierSubscriptions(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	subs, err := h.PUsecase.GetTierSubscriptions(r.Context(), callerID, role)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, subs)
}

// SaveSurgeRule godoc
// @Summary      Save surge pricing rule
// @Description  Configures dynamic time-of-day surge pricing multipliers
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id      path      string                        true "Mentor ID"
// @Param        request body      domain.SaveSurgeRuleRequest   true "Surge rule definition"
// @Success      201     {object}  respond.StandardResponse{data=domain.SurgeRuleDTO}
// @Failure      400     {object}  respond.StandardResponse
// @Failure      401     {object}  respond.StandardResponse
// @Failure      403     {object}  respond.StandardResponse
// @Router       /mentors/{id}/surge-pricing [post]
func (h *PaymentHandler) SaveSurgeRule(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	mentorID := chi.URLParam(r, "id")
	role, _ := middleware.RoleFromCtx(r)
	if role != "admin" && callerID != mentorID {
		respond.Forbidden(w, "only the mentor or admin can configure surge pricing")
		return
	}

	var req domain.SaveSurgeRuleRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	rule, err := h.PUsecase.SaveSurgeRule(r.Context(), mentorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, rule)
}

// GetSurgeRules godoc
// @Summary      Get mentor surge pricing rules
// @Description  Returns active surge pricing rules for a mentor
// @Tags         payments
// @Produce      json
// @Param        id  path      string true "Mentor ID"
// @Success      200 {object}  respond.StandardResponse{data=[]domain.SurgeRuleDTO}
// @Failure      500 {object}  respond.StandardResponse
// @Router       /mentors/{id}/surge-pricing [get]
func (h *PaymentHandler) GetSurgeRules(w http.ResponseWriter, r *http.Request) {
	mentorID := chi.URLParam(r, "id")
	rules, err := h.PUsecase.GetSurgeRules(r.Context(), mentorID)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, rules)
}

// DownloadInvoicePDF godoc
// @Summary      Download PDF invoice receipt
// @Description  Generates and downloads a VAT/GST-compliant PDF invoice receipt for a payment
// @Tags         payments
// @Security     BearerAuth
// @Produce      application/pdf
// @Param        id  path     string true "Payment ID"
// @Success      200 {string} string "PDF bytes"
// @Router       /payments/{id}/invoice.pdf [get]
func (h *PaymentHandler) DownloadInvoicePDF(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	id := chi.URLParam(r, "id")
	payment, err := h.PUsecase.GetPayment(r.Context(), id)
	if err != nil {
		respond.NotFound(w, "payment not found")
		return
	}
	if role != "admin" && role != "super_admin" && payment.MenteeID != callerID && payment.MentorID != callerID {
		respond.Forbidden(w, "not authorized to download this invoice")
		return
	}


	invNum := payment.ID
	if len(invNum) > 8 {
		invNum = invNum[:8]
	}

	invoiceData := &pdf.InvoiceData{
		InvoiceNumber: fmt.Sprintf("INV-%s", invNum),
		IssueDate:     payment.CreatedAt,
		DueDate:       payment.CreatedAt,
		IssuerName:    "ProMentor Platform Inc.",
		IssuerAddress: "100 Innovation Way, Suite 400",
		CustomerName:  "ProMentor Mentee",
		CustomerEmail: "billing@promentor.io",
		Items: []pdf.InvoiceItem{
			{
				Description: fmt.Sprintf("Mentorship Session %s", payment.SessionID),
				Quantity:    1,
				UnitCents:   payment.AmountCents,
				TotalCents:  payment.AmountCents,
			},
		},
		SubtotalCents: payment.AmountCents,
		TaxPercent:    payment.TaxRate,
		TaxCents:      int64(float64(payment.AmountCents) * (payment.TaxRate / 100.0)),
		TotalCents:    payment.AmountCents + int64(float64(payment.AmountCents)*(payment.TaxRate/100.0)),
		Currency:      payment.Currency,
		PaymentStatus: "PAID",
		TransactionID: payment.PaymentIntentID,
	}

	pdfBytes, err := pdf.GenerateInvoicePDF(invoiceData)
	if err != nil {
		respond.InternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=invoice-%s.pdf", invNum))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

// ReimbursementPacketRequest holds employer metadata for formal corporate expense packets.
type ReimbursementPacketRequest struct {
	CompanyName       string `json:"company_name"`
	EmployeeID        string `json:"employee_id"`
	Department        string `json:"department"`
	LearningObjective string `json:"learning_objective"`
	ManagerName       string `json:"manager_name,omitempty"`
}

// GenerateEmployerReimbursementPacket godoc
// @Summary      Generate formal corporate expense & reimbursement packet
// @Description  Produces an IRS & enterprise-compliant PDF expense reimbursement report with learning objectives, tax breakdowns, and manager sign-off sections
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      application/pdf
// @Param        id   path     string                     true "Payment ID"
// @Param        body body     ReimbursementPacketRequest true "Employer expense details"
// @Success      200  {string} string "PDF bytes"
// @Router       /payments/{id}/reimbursement-packet [post]
func (h *PaymentHandler) GenerateEmployerReimbursementPacket(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	id := chi.URLParam(r, "id")
	payment, err := h.PUsecase.GetPayment(r.Context(), id)
	if err != nil {
		respond.NotFound(w, "payment not found")
		return
	}
	if role != "admin" && role != "super_admin" && payment.MenteeID != callerID && payment.MentorID != callerID {
		respond.Forbidden(w, "not authorized to generate reimbursement packet for this payment")
		return
	}

	var req ReimbursementPacketRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}

	company := req.CompanyName
	if company == "" {
		company = "Corporate Employer"
	}
	objective := req.LearningObjective
	if objective == "" {
		objective = "Executive Technical Mentorship & Architecture Professional Development"
	}

	invNum := payment.ID
	if len(invNum) > 8 {
		invNum = invNum[:8]
	}

	empInfo := fmt.Sprintf("%s (Dept: %s)", company, req.Department)
	if req.EmployeeID != "" {
		empInfo = fmt.Sprintf("%s | Emp ID: %s", empInfo, req.EmployeeID)
	}

	invoiceData := &pdf.InvoiceData{
		InvoiceNumber: fmt.Sprintf("REIMB-%s", invNum),
		IssueDate:     payment.CreatedAt,
		DueDate:       payment.CreatedAt,
		IssuerName:    "ProMentor Corporate Learning & Enterprise Mentorship",
		IssuerAddress: "100 Innovation Way, Suite 400, Global Learning Division",
		CustomerName:  empInfo,
		CustomerEmail: "enterprise-billing@promentor.io",
		Items: []pdf.InvoiceItem{
			{
				Description: fmt.Sprintf("Professional Learning Objective: %s", objective),
				Quantity:    1,
				UnitCents:   payment.AmountCents,
				TotalCents:  payment.AmountCents,
			},
		},
		SubtotalCents: payment.AmountCents,
		TaxPercent:    payment.TaxRate,
		TaxCents:      int64(float64(payment.AmountCents) * (payment.TaxRate / 100.0)),
		TotalCents:    payment.AmountCents + int64(float64(payment.AmountCents)*(payment.TaxRate/100.0)),
		Currency:      payment.Currency,
		PaymentStatus: "PAID - VERIFIED FOR REIMBURSEMENT",
		TransactionID: payment.PaymentIntentID,
	}

	pdfBytes, err := pdf.GenerateInvoicePDF(invoiceData)
	if err != nil {
		respond.InternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=employer-reimbursement-packet-%s.pdf", invNum))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}

// ── Milestone Escrow Contracts ───────────────────────────────────────────────

// CreateContract godoc
// @Summary      Create milestone escrow contract
// @Description  Initiates a structured long-term package contract with staged release milestones
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        request body     domain.CreateMilestoneContractRequest true "Contract request"
// @Success      201     {object} respond.StandardResponse{data=domain.MilestoneContractDTO}
// @Failure      400     {object} respond.StandardResponse
// @Router       /contracts [post]
func (h *PaymentHandler) CreateContract(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	var req domain.CreateMilestoneContractRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	contract, err := h.PUsecase.CreateContract(r.Context(), mentorID, &req)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.Created(w, contract)
}

// GetContract godoc
// @Summary      Get milestone contract details
// @Description  Returns contract status, payment breakdown, and deliverable milestone stages
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Contract ID"
// @Success      200 {object} respond.StandardResponse{data=domain.MilestoneContractDTO}
// @Router       /contracts/{id} [get]
func (h *PaymentHandler) GetContract(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	id := chi.URLParam(r, "id")
	contract, err := h.PUsecase.GetContract(r.Context(), id)
	if err != nil {
		respond.NotFound(w, "contract not found")
		return
	}
	if role != "admin" && role != "super_admin" && contract.MentorID != callerID && contract.MenteeID != callerID {
		respond.Forbidden(w, "not authorized to view this contract")
		return
	}
	respond.OK(w, contract)
}

// ListContracts godoc
// @Summary      List user milestone contracts
// @Description  Returns active and past milestone contracts for the authenticated user
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} respond.StandardResponse{data=[]domain.MilestoneContractDTO}
// @Router       /contracts [get]
func (h *PaymentHandler) ListContracts(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	list, err := h.PUsecase.ListContracts(r.Context(), userID, role)
	if err != nil {
		respond.InternalError(w)
		return
	}
	respond.OK(w, list)
}

// SubmitMilestoneProof godoc
// @Summary      Submit milestone deliverable proof
// @Description  Uploads proof of work URL and marks milestone as submitted for mentee review
// @Tags         payments
// @Security     BearerAuth
// @Accept       json
// @Produce      json
// @Param        id          path     string                             true "Milestone ID"
// @Param        request     body     domain.SubmitMilestoneProofRequest true "Proof of work"
// @Success      200         {object} respond.StandardResponse
// @Router       /contracts/milestones/{id}/submit [post]
func (h *PaymentHandler) SubmitMilestoneProof(w http.ResponseWriter, r *http.Request) {
	callerID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	id := chi.URLParam(r, "id")
	var req domain.SubmitMilestoneProofRequest
	if !respond.DecodeJSON(w, r, &req) {
		return
	}
	if db.DB != nil {
		var ms models.ContractMilestone
		if err := db.DB.WithContext(r.Context()).Where("id = ?", id).First(&ms).Error; err != nil {
			respond.NotFound(w, "milestone not found")
			return
		}
		var contract models.MilestoneContract
		if err := db.DB.WithContext(r.Context()).Where("id = ?", ms.ContractID).First(&contract).Error; err != nil {
			respond.NotFound(w, "contract not found")
			return
		}
		if role != "admin" && role != "super_admin" && contract.MentorID != callerID {
			respond.Forbidden(w, "only the contract mentor can submit milestone proof")
			return
		}
	}
	if err := h.PUsecase.SubmitMilestone(r.Context(), id, &req); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "milestone proof submitted successfully"})
}

// ReleaseMilestone godoc
// @Summary      Approve and release milestone escrow payment
// @Description  Mentee approves submitted milestone work, triggering escrow payout to mentor
// @Tags         payments
// @Security     BearerAuth
// @Produce      json
// @Param        id  path     string true "Milestone ID"
// @Success      200 {object} respond.StandardResponse
// @Router       /contracts/milestones/{id}/release [post]
func (h *PaymentHandler) ReleaseMilestone(w http.ResponseWriter, r *http.Request) {
	menteeID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	role, _ := middleware.RoleFromCtx(r)
	id := chi.URLParam(r, "id")
	if db.DB != nil {
		var ms models.ContractMilestone
		if err := db.DB.WithContext(r.Context()).Where("id = ?", id).First(&ms).Error; err != nil {
			respond.NotFound(w, "milestone not found")
			return
		}
		var contract models.MilestoneContract
		if err := db.DB.WithContext(r.Context()).Where("id = ?", ms.ContractID).First(&contract).Error; err != nil {
			respond.NotFound(w, "contract not found")
			return
		}
		if role != "admin" && role != "super_admin" && contract.MenteeID != menteeID {
			respond.Forbidden(w, "only the contract mentee can release milestone funds")
			return
		}
		if ms.Status != "submitted" {
			respond.BadRequest(w, "milestone must be submitted before funds can be released")
			return
		}
	}
	if err := h.PUsecase.ReleaseMilestone(r.Context(), menteeID, id); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "milestone funds released to mentor"})
}

// OnboardStripeConnect initiates Stripe Connect onboarding for mentors.
func (h *PaymentHandler) OnboardStripeConnect(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req struct {
		ReturnURL  string `json:"return_url"`
		RefreshURL string `json:"refresh_url"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	status, err := h.PUsecase.CreateConnectAccount(r.Context(), mentorID, req.ReturnURL, req.RefreshURL)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, status)
}

// GetConnectStatus checks the mentor's Stripe Connect onboarding status.
func (h *PaymentHandler) GetConnectStatus(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	status, err := h.PUsecase.GetConnectStatus(r.Context(), mentorID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, status)
}

// GetConnectDashboard returns a direct Stripe Express login link.
func (h *PaymentHandler) GetConnectDashboard(w http.ResponseWriter, r *http.Request) {
	mentorID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	url, err := h.PUsecase.GetConnectDashboardURL(r.Context(), mentorID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"url": url})
}

// CreateSetupIntent creates a SetupIntent for securely saving a card with Stripe Elements.
func (h *PaymentHandler) CreateSetupIntent(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	var req struct {
		Email string `json:"email"`
		Name  string `json:"name"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)

	res, err := h.PUsecase.CreateSetupIntent(r.Context(), userID, req.Email, req.Name)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, res)
}

// ListPaymentMethods returns saved payment methods from Stripe for the user.
func (h *PaymentHandler) ListPaymentMethods(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}

	methods, err := h.PUsecase.ListPaymentMethods(r.Context(), userID)
	if err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, methods)
}

// DeletePaymentMethod detaches a payment method in Stripe.
func (h *PaymentHandler) DeletePaymentMethod(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromCtx(r)
	if !ok {
		respond.Unauthorized(w, "authentication required")
		return
	}
	pmID := chi.URLParam(r, "id")
	if pmID == "" {
		respond.BadRequest(w, "payment method ID is required")
		return
	}

	if err := h.PUsecase.DeletePaymentMethod(r.Context(), userID, pmID); err != nil {
		respond.BadRequest(w, err.Error())
		return
	}
	respond.OK(w, map[string]string{"message": "payment method removed"})
}



