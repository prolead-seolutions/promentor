package stripe

import (
	"context"
	"fmt"
	"time"

	"promentor/pkg/config"
	"promentor/pkg/logger"
	"promentor/pkg/telemetry"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/customer"
	"github.com/stripe/stripe-go/v82/paymentintent"
	"github.com/stripe/stripe-go/v82/refund"
	"github.com/stripe/stripe-go/v82/subscription"
	"github.com/stripe/stripe-go/v82/transfer"
	"github.com/stripe/stripe-go/v82/webhook"
	"go.uber.org/zap"
)

var stripeBreaker = telemetry.NewCircuitBreaker(5, 30*time.Second)

// Init configures the Stripe SDK with the secret key from environment.
// Call this once at application startup.
func Init() {
	key := config.Get("STRIPE_SECRET_KEY", "")
	if key == "" {
		logger.Log.Warn("STRIPE_SECRET_KEY is not set — Stripe payments will fail at runtime")
		return
	}
	stripe.Key = key
	logger.Log.Info("Stripe SDK initialised", zap.String("mode", detectMode(key)))
}

func detectMode(key string) string {
	if len(key) > 3 && key[3] == 't' {
		return "test"
	}
	return "live"
}

// ──────────────────────────────────────────────────────────────────────────────
// PaymentIntents
// ──────────────────────────────────────────────────────────────────────────────

// CreatePaymentIntentResult holds the result of a new PaymentIntent.
type CreatePaymentIntentResult struct {
	ID           string // pi_...
	ClientSecret string // Used by the frontend to confirm payment
	Status       string
}

// CreatePaymentIntent creates a new Stripe PaymentIntent with automatic payment methods.
func CreatePaymentIntent(ctx context.Context, amountCents int64, currency string, meta map[string]string) (*CreatePaymentIntentResult, error) {
	params := &stripe.PaymentIntentParams{
		Amount:             stripe.Int64(amountCents),
		Currency:           stripe.String(currency),
		AutomaticPaymentMethods: &stripe.PaymentIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	}
	params.Context = ctx
	for k, v := range meta {
		params.AddMetadata(k, v)
	}

	var pi *stripe.PaymentIntent
	err := stripeBreaker.Execute(func() error {
		var execErr error
		pi, execErr = paymentintent.New(params)
		return execErr
	})
	if err != nil {
		return nil, fmt.Errorf("stripe: create payment intent: %w", err)
	}

	return &CreatePaymentIntentResult{
		ID:           pi.ID,
		ClientSecret: pi.ClientSecret,
		Status:       string(pi.Status),
	}, nil
}

// CancelPaymentIntent cancels an uncaptured PaymentIntent (e.g. refund for escrow).
func CancelPaymentIntent(ctx context.Context, piID string) error {
	params := &stripe.PaymentIntentCancelParams{}
	params.Context = ctx
	err := stripeBreaker.Execute(func() error {
		_, execErr := paymentintent.Cancel(piID, params)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("stripe: cancel payment intent %s: %w", piID, err)
	}
	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Checkout Sessions (for frontend Payment Element flow)
// ──────────────────────────────────────────────────────────────────────────────

// CheckoutSessionResult holds the result of a Checkout Session.
type CheckoutSessionResult struct {
	ID        string
	URL       string // Hosted Checkout page URL
	PaymentIntentID string
}

// CreateCheckoutSession creates a Stripe Checkout Session for the frontend.
func CreateCheckoutSession(ctx context.Context, amountCents int64, currency, successURL, cancelURL string, meta map[string]string) (*CheckoutSessionResult, error) {
	params := &stripe.CheckoutSessionParams{
		PaymentMethodTypes: stripe.StringSlice([]string{"card"}),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
					Currency: stripe.String(currency),
					ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
						Name: stripe.String("ProMentor Session"),
					},
					UnitAmount: stripe.Int64(amountCents),
				},
				Quantity: stripe.Int64(1),
			},
		},
		Mode:       stripe.String(string(stripe.CheckoutSessionModePayment)),
		SuccessURL: stripe.String(successURL),
		CancelURL:  stripe.String(cancelURL),
	}
	params.Context = ctx
	for k, v := range meta {
		params.AddMetadata(k, v)
	}

	var cs *stripe.CheckoutSession
	err := stripeBreaker.Execute(func() error {
		var execErr error
		cs, execErr = session.New(params)
		return execErr
	})
	if err != nil {
		return nil, fmt.Errorf("stripe: create checkout session: %w", err)
	}

	piID := ""
	if cs.PaymentIntent != nil {
		piID = cs.PaymentIntent.ID
	}

	return &CheckoutSessionResult{
		ID:              cs.ID,
		URL:             cs.URL,
		PaymentIntentID: piID,
	}, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Refunds
// ──────────────────────────────────────────────────────────────────────────────

// IssueRefund issues a (full or partial) refund against a PaymentIntent.
func IssueRefund(ctx context.Context, piID string, amountCents int64) error {
	params := &stripe.RefundParams{
		PaymentIntent: stripe.String(piID),
	}
	params.Context = ctx
	if amountCents > 0 {
		params.Amount = stripe.Int64(amountCents)
	}

	err := stripeBreaker.Execute(func() error {
		_, execErr := refund.New(params)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("stripe: refund payment intent %s: %w", piID, err)
	}
	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Customers
// ──────────────────────────────────────────────────────────────────────────────

// CreateCustomer creates or retrieves a Stripe Customer for the given email.
func CreateCustomer(ctx context.Context, email, name string, meta map[string]string) (string, error) {
	params := &stripe.CustomerParams{
		Email: stripe.String(email),
		Name:  stripe.String(name),
	}
	params.Context = ctx
	for k, v := range meta {
		params.AddMetadata(k, v)
	}

	var c *stripe.Customer
	err := stripeBreaker.Execute(func() error {
		var execErr error
		c, execErr = customer.New(params)
		return execErr
	})
	if err != nil {
		return "", fmt.Errorf("stripe: create customer: %w", err)
	}
	return c.ID, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Subscriptions
// ──────────────────────────────────────────────────────────────────────────────

// CreateSubscriptionResult holds Stripe subscription details.
type CreateSubscriptionResult struct {
	ID                 string
	Status             string
	CurrentPeriodEnd   int64  // Unix timestamp
	LatestInvoiceID    string
}

// CreateSubscription creates a Stripe Subscription for a customer.
func CreateSubscription(ctx context.Context, customerID, priceID string) (*CreateSubscriptionResult, error) {
	params := &stripe.SubscriptionParams{
		Customer: stripe.String(customerID),
		Items: []*stripe.SubscriptionItemsParams{
			{Price: stripe.String(priceID)},
		},
		PaymentBehavior: stripe.String("default_incomplete"),
		Expand:          stripe.StringSlice([]string{"latest_invoice.payment_intent"}),
	}
	params.Context = ctx

	var sub *stripe.Subscription
	err := stripeBreaker.Execute(func() error {
		var execErr error
		sub, execErr = subscription.New(params)
		return execErr
	})
	if err != nil {
		return nil, fmt.Errorf("stripe: create subscription: %w", err)
	}

	// In Stripe API v2024+, current_period_end lives on each SubscriptionItem.
	// We grab it from the first item if present, otherwise fall back to trial end.
	var periodEnd int64
	if sub.Items != nil && len(sub.Items.Data) > 0 {
		periodEnd = sub.Items.Data[0].CurrentPeriodEnd
	}
	if periodEnd == 0 {
		periodEnd = sub.TrialEnd
	}

	res := &CreateSubscriptionResult{
		ID:               sub.ID,
		Status:           string(sub.Status),
		CurrentPeriodEnd: periodEnd,
	}
	if sub.LatestInvoice != nil {
		res.LatestInvoiceID = sub.LatestInvoice.ID
	}
	return res, nil
}

// CancelSubscription cancels a Stripe Subscription at period end.
func CancelSubscription(ctx context.Context, subID string) error {
	params := &stripe.SubscriptionCancelParams{}
	params.Context = ctx
	err := stripeBreaker.Execute(func() error {
		_, execErr := subscription.Cancel(subID, params)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("stripe: cancel subscription %s: %w", subID, err)
	}
	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Connect Transfers (mentor payouts)
// ──────────────────────────────────────────────────────────────────────────────

// CreateTransfer sends funds to a connected Stripe account (mentor payout).
func CreateTransfer(ctx context.Context, amountCents int64, currency, destination string, meta map[string]string) (string, error) {
	params := &stripe.TransferParams{
		Amount:      stripe.Int64(amountCents),
		Currency:    stripe.String(currency),
		Destination: stripe.String(destination),
	}
	params.Context = ctx
	for k, v := range meta {
		params.AddMetadata(k, v)
	}

	var t *stripe.Transfer
	err := stripeBreaker.Execute(func() error {
		var execErr error
		t, execErr = transfer.New(params)
		return execErr
	})
	if err != nil {
		return "", fmt.Errorf("stripe: create transfer to %s: %w", destination, err)
	}
	return t.ID, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Webhooks
// ──────────────────────────────────────────────────────────────────────────────

// ConstructWebhookEvent parses and validates an inbound Stripe webhook event.
// Returns a *stripe.Event ready for type-switch dispatch.
func ConstructWebhookEvent(payload []byte, sigHeader, secret string) (*stripe.Event, error) {
	event, err := webhook.ConstructEvent(payload, sigHeader, secret)
	if err != nil {
		return nil, fmt.Errorf("stripe: webhook signature verification failed: %w", err)
	}
	return &event, nil
}
