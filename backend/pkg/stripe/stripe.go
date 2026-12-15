package stripe

import (
	"context"
	"fmt"
	"strings"
	"time"

	"promentor/pkg/config"
	"promentor/pkg/logger"
	"promentor/pkg/telemetry"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/account"
	"github.com/stripe/stripe-go/v82/accountlink"
	"github.com/stripe/stripe-go/v82/checkout/session"
	"github.com/stripe/stripe-go/v82/customer"
	"github.com/stripe/stripe-go/v82/loginlink"
	"github.com/stripe/stripe-go/v82/paymentintent"
	"github.com/stripe/stripe-go/v82/paymentmethod"
	"github.com/stripe/stripe-go/v82/price"
	"github.com/stripe/stripe-go/v82/product"
	"github.com/stripe/stripe-go/v82/refund"
	"github.com/stripe/stripe-go/v82/setupintent"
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
	// Staging and development must never be able to take real money.
	appEnv := strings.ToLower(config.Get("APP_ENV", "development"))
	isProd := appEnv == "production" || appEnv == "prod"
	if !isProd && detectMode(key) == "live" {
		logger.Log.Error("refusing to initialise Stripe with a live key outside production; payments are disabled",
			zap.String("app_env", appEnv))
		return
	}
	stripe.Key = key
	logger.Log.Info("Stripe SDK initialised", zap.String("mode", detectMode(key)))
}

func detectMode(key string) string {
	if strings.HasPrefix(key, "sk_test_") || strings.HasPrefix(key, "rk_test_") {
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
// If defaultPaymentMethodID is provided, Stripe charges it immediately and errors if incomplete.
func CreateSubscription(ctx context.Context, customerID, priceID string, defaultPaymentMethodID ...string) (*CreateSubscriptionResult, error) {
	params := &stripe.SubscriptionParams{
		Customer: stripe.String(customerID),
		Items: []*stripe.SubscriptionItemsParams{
			{Price: stripe.String(priceID)},
		},
		PaymentBehavior: stripe.String("default_incomplete"),
		Expand:          stripe.StringSlice([]string{"latest_invoice.payment_intent"}),
	}
	if len(defaultPaymentMethodID) > 0 && defaultPaymentMethodID[0] != "" {
		params.DefaultPaymentMethod = stripe.String(defaultPaymentMethodID[0])
		params.PaymentBehavior = stripe.String("error_if_incomplete")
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

// ──────────────────────────────────────────────────────────────────────────────
// SetupIntents & Saved PaymentMethods (Zero card storage locally)
// ──────────────────────────────────────────────────────────────────────────────

// SetupIntentResult holds the client secret for the frontend to save a card.
type SetupIntentResult struct {
	ID           string `json:"id"`
	ClientSecret string `json:"client_secret"`
	Status       string `json:"status"`
}

// SavedPaymentMethod holds non-sensitive metadata for cards saved in Stripe.
type SavedPaymentMethod struct {
	ID        string `json:"id"`
	Brand     string `json:"brand"`
	Last4     string `json:"last4"`
	ExpMonth  int64  `json:"exp_month"`
	ExpYear   int64  `json:"exp_year"`
	IsDefault bool   `json:"is_default"`
}

// CreateSetupIntent creates a Stripe SetupIntent for a customer.
func CreateSetupIntent(ctx context.Context, customerID string) (*SetupIntentResult, error) {
	params := &stripe.SetupIntentParams{
		Customer: stripe.String(customerID),
		AutomaticPaymentMethods: &stripe.SetupIntentAutomaticPaymentMethodsParams{
			Enabled: stripe.Bool(true),
		},
	}
	params.Context = ctx

	var si *stripe.SetupIntent
	err := stripeBreaker.Execute(func() error {
		var execErr error
		si, execErr = setupintent.New(params)
		return execErr
	})
	if err != nil {
		return nil, fmt.Errorf("stripe: create setup intent: %w", err)
	}

	return &SetupIntentResult{
		ID:           si.ID,
		ClientSecret: si.ClientSecret,
		Status:       string(si.Status),
	}, nil
}

// ListCustomerPaymentMethods retrieves saved card payment methods for a customer.
func ListCustomerPaymentMethods(ctx context.Context, customerID string) ([]SavedPaymentMethod, error) {
	params := &stripe.PaymentMethodListParams{
		Customer: stripe.String(customerID),
		Type:     stripe.String(string(stripe.PaymentMethodTypeCard)),
	}
	params.Context = ctx

	var methods []SavedPaymentMethod
	err := stripeBreaker.Execute(func() error {
		i := paymentmethod.List(params)
		for i.Next() {
			pm := i.PaymentMethod()
			cardInfo := SavedPaymentMethod{
				ID: pm.ID,
			}
			if pm.Card != nil {
				cardInfo.Brand = string(pm.Card.Brand)
				cardInfo.Last4 = pm.Card.Last4
				cardInfo.ExpMonth = pm.Card.ExpMonth
				cardInfo.ExpYear = pm.Card.ExpYear
			}
			methods = append(methods, cardInfo)
		}
		return i.Err()
	})
	if err != nil {
		return nil, fmt.Errorf("stripe: list payment methods: %w", err)
	}

	return methods, nil
}

// DetachPaymentMethod detaches a payment method from a customer.
func DetachPaymentMethod(ctx context.Context, pmID string) error {
	params := &stripe.PaymentMethodDetachParams{}
	params.Context = ctx

	err := stripeBreaker.Execute(func() error {
		_, execErr := paymentmethod.Detach(pmID, params)
		return execErr
	})
	if err != nil {
		return fmt.Errorf("stripe: detach payment method: %w", err)
	}
	return nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Stripe Connect (Mentor onboarding, dashboard links, account status)
// ──────────────────────────────────────────────────────────────────────────────

// ConnectAccountResult contains Stripe Connect account information.
type ConnectAccountResult struct {
	AccountID        string `json:"account_id"`
	ChargesEnabled   bool   `json:"charges_enabled"`
	PayoutsEnabled   bool   `json:"payouts_enabled"`
	DetailsSubmitted bool   `json:"details_submitted"`
	Email            string `json:"email"`
}

// CreateConnectAccount creates an Express account for a mentor on Stripe Connect.
func CreateConnectAccount(ctx context.Context, email, country, mentorID string) (*ConnectAccountResult, error) {
	if country == "" {
		country = "US"
	}
	params := &stripe.AccountParams{
		Type:         stripe.String(string(stripe.AccountTypeExpress)),
		Country:      stripe.String(country),
		Email:        stripe.String(email),
		BusinessType: stripe.String(string(stripe.AccountBusinessTypeIndividual)),
		Capabilities: &stripe.AccountCapabilitiesParams{
			CardPayments: &stripe.AccountCapabilitiesCardPaymentsParams{
				Requested: stripe.Bool(true),
			},
			Transfers: &stripe.AccountCapabilitiesTransfersParams{
				Requested: stripe.Bool(true),
			},
		},
	}
	params.Context = ctx
	params.AddMetadata("mentor_id", mentorID)

	var acct *stripe.Account
	err := stripeBreaker.Execute(func() error {
		var execErr error
		acct, execErr = account.New(params)
		return execErr
	})
	if err != nil {
		return nil, fmt.Errorf("stripe: create connect account: %w", err)
	}

	return &ConnectAccountResult{
		AccountID:        acct.ID,
		ChargesEnabled:   acct.ChargesEnabled,
		PayoutsEnabled:   acct.PayoutsEnabled,
		DetailsSubmitted: acct.DetailsSubmitted,
		Email:            acct.Email,
	}, nil
}

// CreateAccountLink generates an onboarding link for the mentor to complete Stripe Express onboarding.
func CreateAccountLink(ctx context.Context, accountID, refreshURL, returnURL string) (string, error) {
	params := &stripe.AccountLinkParams{
		Account:    stripe.String(accountID),
		RefreshURL: stripe.String(refreshURL),
		ReturnURL:  stripe.String(returnURL),
		Type:       stripe.String("account_onboarding"),
	}
	params.Context = ctx

	var link *stripe.AccountLink
	err := stripeBreaker.Execute(func() error {
		var execErr error
		link, execErr = accountlink.New(params)
		return execErr
	})
	if err != nil {
		return "", fmt.Errorf("stripe: create account link: %w", err)
	}

	return link.URL, nil
}

// GetConnectAccount retrieves the status of a mentor's connected Stripe account.
func GetConnectAccount(ctx context.Context, accountID string) (*ConnectAccountResult, error) {
	params := &stripe.AccountParams{}
	params.Context = ctx

	var acct *stripe.Account
	err := stripeBreaker.Execute(func() error {
		var execErr error
		acct, execErr = account.GetByID(accountID, params)
		return execErr
	})
	if err != nil {
		return nil, fmt.Errorf("stripe: get connect account %s: %w", accountID, err)
	}

	return &ConnectAccountResult{
		AccountID:        acct.ID,
		ChargesEnabled:   acct.ChargesEnabled,
		PayoutsEnabled:   acct.PayoutsEnabled,
		DetailsSubmitted: acct.DetailsSubmitted,
		Email:            acct.Email,
	}, nil
}

// CreateLoginLink creates a single-sign-on URL to the mentor's Stripe Express Dashboard.
func CreateLoginLink(ctx context.Context, accountID string) (string, error) {
	params := &stripe.LoginLinkParams{
		Account: stripe.String(accountID),
	}
	params.Context = ctx

	var link *stripe.LoginLink
	err := stripeBreaker.Execute(func() error {
		var execErr error
		link, execErr = loginlink.New(params)
		return execErr
	})
	if err != nil {
		return "", fmt.Errorf("stripe: create login link for %s: %w", accountID, err)
	}

	return link.URL, nil
}

// ──────────────────────────────────────────────────────────────────────────────
// Products & Recurring Subscription Prices
// ──────────────────────────────────────────────────────────────────────────────

// CreateProductAndPriceResult holds the generated Stripe product and price IDs.
type CreateProductAndPriceResult struct {
	ProductID string
	PriceID   string
}

// CreateSubscriptionProductAndPrice creates a Stripe Product and recurring Price.
func CreateSubscriptionProductAndPrice(ctx context.Context, name, description string, amountCents int64, currency, interval string, metadata map[string]string) (*CreateProductAndPriceResult, error) {
	if currency == "" {
		currency = "usd"
	}
	if interval == "" {
		interval = "month"
	}

	if stripe.Key != "" {
		prodParams := &stripe.ProductParams{
			Name:        stripe.String(name),
			Description: stripe.String(description),
			Active:      stripe.Bool(true),
		}
		prodParams.Context = ctx
		for k, v := range metadata {
			prodParams.AddMetadata(k, v)
		}

		var prod *stripe.Product
		err := stripeBreaker.Execute(func() error {
			var execErr error
			prod, execErr = product.New(prodParams)
			return execErr
		})
		if err != nil {
			return nil, fmt.Errorf("stripe: create product %q: %w", name, err)
		}

		priceParams := &stripe.PriceParams{
			Product:    stripe.String(prod.ID),
			Currency:   stripe.String(currency),
			UnitAmount: stripe.Int64(amountCents),
			Recurring: &stripe.PriceRecurringParams{
				Interval: stripe.String(interval),
			},
			Active: stripe.Bool(true),
		}
		priceParams.Context = ctx
		for k, v := range metadata {
			priceParams.AddMetadata(k, v)
		}

		var pr *stripe.Price
		err = stripeBreaker.Execute(func() error {
			var execErr error
			pr, execErr = price.New(priceParams)
			return execErr
		})
		if err != nil {
			return nil, fmt.Errorf("stripe: create recurring price for product %s: %w", prod.ID, err)
		}

		return &CreateProductAndPriceResult{
			ProductID: prod.ID,
			PriceID:   pr.ID,
		}, nil
	}

	// Local dev / test fallback
	simProdID := fmt.Sprintf("prod_sim_%d", time.Now().UnixNano())
	simPriceID := fmt.Sprintf("price_sim_%d", time.Now().UnixNano())
	return &CreateProductAndPriceResult{
		ProductID: simProdID,
		PriceID:   simPriceID,
	}, nil
}

// UpdateSubscriptionPriceStatus toggles the active state of a Stripe Price and Product.
func UpdateSubscriptionPriceStatus(ctx context.Context, productID, priceID string, active bool) error {
	if stripe.Key == "" {
		return nil
	}
	if priceID != "" {
		pParams := &stripe.PriceParams{Active: stripe.Bool(active)}
		pParams.Context = ctx
		_ = stripeBreaker.Execute(func() error {
			_, err := price.Update(priceID, pParams)
			return err
		})
	}
	if productID != "" {
		prodParams := &stripe.ProductParams{Active: stripe.Bool(active)}
		prodParams.Context = ctx
		_ = stripeBreaker.Execute(func() error {
			_, err := product.Update(productID, prodParams)
			return err
		})
	}
	return nil
}

