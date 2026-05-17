package main

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/stripe/stripe-go/v82"
	"github.com/stripe/stripe-go/v82/client"
)

// StripeSettings holds which mutating operations are permitted.
type StripeSettings struct {
	AllowCreate bool
	AllowRefund bool
	AllowCancel bool
}

func parseStripeSettings() *StripeSettings {
	s := &StripeSettings{}
	parseBool := func(key string) bool {
		if val := os.Getenv(key); val != "" {
			if b, err := strconv.ParseBool(val); err == nil {
				return b
			}
		}
		return false
	}
	s.AllowCreate = parseBool("STRIPE_ALLOW_CREATE")
	s.AllowRefund = parseBool("STRIPE_ALLOW_REFUND")
	s.AllowCancel = parseBool("STRIPE_ALLOW_CANCEL")
	return s
}

// StripeClient wraps the Stripe API client.
type StripeClient struct {
	api      *client.API
	settings *StripeSettings
}

// NewStripeClient creates a Stripe client from STRIPE_API_KEY env var.
func NewStripeClient() (*StripeClient, error) {
	key := os.Getenv("STRIPE_API_KEY")
	if key == "" {
		return &StripeClient{settings: parseStripeSettings()}, nil
	}
	c := &client.API{}
	c.Init(key, nil)
	return &StripeClient{api: c, settings: parseStripeSettings()}, nil
}

func (c *StripeClient) checkReady() error {
	if c.api == nil {
		return fmt.Errorf("Stripe not configured: set STRIPE_API_KEY")
	}
	return nil
}

// GetBalance fetches the Stripe account balance.
func (c *StripeClient) GetBalance(_ context.Context) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	bal, err := c.api.Balance.Get(nil)
	if err != nil {
		return "", fmt.Errorf("get balance: %w", err)
	}
	var sb strings.Builder
	sb.WriteString("Account Balance\n\n")
	for _, av := range bal.Available {
		sb.WriteString(fmt.Sprintf("Available (%s): %s\n", av.Currency, formatAmount(av.Amount, av.Currency)))
	}
	for _, pv := range bal.Pending {
		sb.WriteString(fmt.Sprintf("Pending   (%s): %s\n", pv.Currency, formatAmount(pv.Amount, pv.Currency)))
	}
	return sb.String(), nil
}

// ListCustomers returns a list of customers.
func (c *StripeClient) ListCustomers(_ context.Context, limit int64, email string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if limit <= 0 {
		limit = 20
	}
	params := &stripe.CustomerListParams{}
	params.Limit = stripe.Int64(limit)
	if email != "" {
		params.Email = stripe.String(email)
	}
	iter := c.api.Customers.List(params)
	var rows []string
	for iter.Next() {
		cu := iter.Customer()
		rows = append(rows, fmt.Sprintf("%s | %s | %s | %s",
			cu.ID, cu.Email, cu.Name, formatTimestamp(cu.Created)))
	}
	if err := iter.Err(); err != nil {
		return "", fmt.Errorf("list customers: %w", err)
	}
	if len(rows) == 0 {
		return "No customers found.", nil
	}
	header := "ID                            | Email                        | Name                  | Created"
	return fmt.Sprintf("Customers (%d)\n\n%s\n%s\n%s",
		len(rows), header, strings.Repeat("-", len(header)), strings.Join(rows, "\n")), nil
}

// GetCustomer fetches a single customer by ID.
func (c *StripeClient) GetCustomer(_ context.Context, id string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	cu, err := c.api.Customers.Get(id, nil)
	if err != nil {
		return "", fmt.Errorf("get customer: %w", err)
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Customer: %s\n\n", cu.ID))
	sb.WriteString(fmt.Sprintf("Email:       %s\n", cu.Email))
	sb.WriteString(fmt.Sprintf("Name:        %s\n", cu.Name))
	sb.WriteString(fmt.Sprintf("Phone:       %s\n", cu.Phone))
	sb.WriteString(fmt.Sprintf("Description: %s\n", cu.Description))
	sb.WriteString(fmt.Sprintf("Created:     %s\n", formatTimestamp(cu.Created)))
	sb.WriteString(fmt.Sprintf("Currency:    %s\n", cu.Currency))
	sb.WriteString(fmt.Sprintf("Balance:     %d\n", cu.Balance))
	return sb.String(), nil
}

// CreateCustomer creates a new customer.
func (c *StripeClient) CreateCustomer(_ context.Context, email, name, phone, description string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if !c.settings.AllowCreate {
		return "", fmt.Errorf("blocked: create operations disabled (set STRIPE_ALLOW_CREATE=true)")
	}
	params := &stripe.CustomerParams{
		Email:       stripe.String(email),
		Name:        stripe.String(name),
		Phone:       stripe.String(phone),
		Description: stripe.String(description),
	}
	cu, err := c.api.Customers.New(params)
	if err != nil {
		return "", fmt.Errorf("create customer: %w", err)
	}
	return fmt.Sprintf("Customer created: %s (email: %s)", cu.ID, cu.Email), nil
}

// ListPaymentIntents returns payment intents.
func (c *StripeClient) ListPaymentIntents(_ context.Context, limit int64, customer string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if limit <= 0 {
		limit = 20
	}
	params := &stripe.PaymentIntentListParams{}
	params.Limit = stripe.Int64(limit)
	if customer != "" {
		params.Customer = stripe.String(customer)
	}
	iter := c.api.PaymentIntents.List(params)
	var rows []string
	for iter.Next() {
		pi := iter.PaymentIntent()
		rows = append(rows, fmt.Sprintf("%s | %s | %s | %s | %s",
			pi.ID, formatAmount(pi.Amount, pi.Currency), pi.Currency, pi.Status, formatTimestamp(pi.Created)))
	}
	if err := iter.Err(); err != nil {
		return "", fmt.Errorf("list payment intents: %w", err)
	}
	if len(rows) == 0 {
		return "No payment intents found.", nil
	}
	header := "ID                            | Amount   | Currency | Status         | Created"
	return fmt.Sprintf("Payment Intents (%d)\n\n%s\n%s\n%s",
		len(rows), header, strings.Repeat("-", len(header)), strings.Join(rows, "\n")), nil
}

// GetPaymentIntent fetches a single payment intent.
func (c *StripeClient) GetPaymentIntent(_ context.Context, id string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	pi, err := c.api.PaymentIntents.Get(id, nil)
	if err != nil {
		return "", fmt.Errorf("get payment intent: %w", err)
	}
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("Payment Intent: %s\n\n", pi.ID))
	sb.WriteString(fmt.Sprintf("Amount:      %s\n", formatAmount(pi.Amount, pi.Currency)))
	sb.WriteString(fmt.Sprintf("Currency:    %s\n", pi.Currency))
	sb.WriteString(fmt.Sprintf("Status:      %s\n", pi.Status))
	sb.WriteString(fmt.Sprintf("Customer:    %s\n", pi.Customer))
	sb.WriteString(fmt.Sprintf("Description: %s\n", pi.Description))
	sb.WriteString(fmt.Sprintf("Created:     %s\n", formatTimestamp(pi.Created)))
	return sb.String(), nil
}

// CreatePaymentIntent creates a payment intent.
func (c *StripeClient) CreatePaymentIntent(_ context.Context, amount int64, currency, customerID, description string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if !c.settings.AllowCreate {
		return "", fmt.Errorf("blocked: create operations disabled (set STRIPE_ALLOW_CREATE=true)")
	}
	params := &stripe.PaymentIntentParams{
		Amount:      stripe.Int64(amount),
		Currency:    stripe.String(currency),
		Description: stripe.String(description),
	}
	if customerID != "" {
		params.Customer = stripe.String(customerID)
	}
	pi, err := c.api.PaymentIntents.New(params)
	if err != nil {
		return "", fmt.Errorf("create payment intent: %w", err)
	}
	return fmt.Sprintf("Payment Intent created: %s (amount: %s %s, status: %s)",
		pi.ID, formatAmount(pi.Amount, pi.Currency), pi.Currency, pi.Status), nil
}

// ListProducts returns products.
func (c *StripeClient) ListProducts(_ context.Context, limit int64, active *bool) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if limit <= 0 {
		limit = 20
	}
	params := &stripe.ProductListParams{}
	params.Limit = stripe.Int64(limit)
	if active != nil {
		params.Active = active
	}
	iter := c.api.Products.List(params)
	var rows []string
	for iter.Next() {
		p := iter.Product()
		activeStr := "inactive"
		if p.Active {
			activeStr = "active"
		}
		rows = append(rows, fmt.Sprintf("%s | %-30s | %s | %s",
			p.ID, p.Name, activeStr, formatTimestamp(p.Created)))
	}
	if err := iter.Err(); err != nil {
		return "", fmt.Errorf("list products: %w", err)
	}
	if len(rows) == 0 {
		return "No products found.", nil
	}
	header := "ID                    | Name                           | Status   | Created"
	return fmt.Sprintf("Products (%d)\n\n%s\n%s\n%s",
		len(rows), header, strings.Repeat("-", len(header)), strings.Join(rows, "\n")), nil
}

// CreateProduct creates a product.
func (c *StripeClient) CreateProduct(_ context.Context, name, description string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if !c.settings.AllowCreate {
		return "", fmt.Errorf("blocked: create operations disabled (set STRIPE_ALLOW_CREATE=true)")
	}
	params := &stripe.ProductParams{
		Name:        stripe.String(name),
		Description: stripe.String(description),
	}
	p, err := c.api.Products.New(params)
	if err != nil {
		return "", fmt.Errorf("create product: %w", err)
	}
	return fmt.Sprintf("Product created: %s (name: %s)", p.ID, p.Name), nil
}

// ListPrices returns prices, optionally filtered by product.
func (c *StripeClient) ListPrices(_ context.Context, limit int64, productID string, active *bool) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if limit <= 0 {
		limit = 20
	}
	params := &stripe.PriceListParams{}
	params.Limit = stripe.Int64(limit)
	if productID != "" {
		params.Product = stripe.String(productID)
	}
	if active != nil {
		params.Active = active
	}
	iter := c.api.Prices.List(params)
	var rows []string
	for iter.Next() {
		pr := iter.Price()
		recurring := "one_time"
		if pr.Recurring != nil {
			recurring = string(pr.Recurring.Interval)
		}
		rows = append(rows, fmt.Sprintf("%s | %s | %s | %s | %s",
			pr.ID, formatAmount(pr.UnitAmount, pr.Currency), pr.Currency, recurring, pr.Product.ID))
	}
	if err := iter.Err(); err != nil {
		return "", fmt.Errorf("list prices: %w", err)
	}
	if len(rows) == 0 {
		return "No prices found.", nil
	}
	header := "ID                    | Amount   | Currency | Interval | Product"
	return fmt.Sprintf("Prices (%d)\n\n%s\n%s\n%s",
		len(rows), header, strings.Repeat("-", len(header)), strings.Join(rows, "\n")), nil
}

// CreatePrice creates a price for a product.
func (c *StripeClient) CreatePrice(_ context.Context, productID string, unitAmount int64, currency, recurringInterval string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if !c.settings.AllowCreate {
		return "", fmt.Errorf("blocked: create operations disabled (set STRIPE_ALLOW_CREATE=true)")
	}
	params := &stripe.PriceParams{
		Product:    stripe.String(productID),
		UnitAmount: stripe.Int64(unitAmount),
		Currency:   stripe.String(currency),
	}
	if recurringInterval != "" {
		params.Recurring = &stripe.PriceRecurringParams{
			Interval: stripe.String(recurringInterval),
		}
	}
	pr, err := c.api.Prices.New(params)
	if err != nil {
		return "", fmt.Errorf("create price: %w", err)
	}
	return fmt.Sprintf("Price created: %s (%s %s)", pr.ID, formatAmount(pr.UnitAmount, pr.Currency), pr.Currency), nil
}

// ListSubscriptions returns subscriptions.
func (c *StripeClient) ListSubscriptions(_ context.Context, limit int64, customerID, status string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if limit <= 0 {
		limit = 20
	}
	params := &stripe.SubscriptionListParams{}
	params.Limit = stripe.Int64(limit)
	if customerID != "" {
		params.Customer = stripe.String(customerID)
	}
	if status != "" {
		params.Status = stripe.String(status)
	}
	iter := c.api.Subscriptions.List(params)
	var rows []string
	for iter.Next() {
		sub := iter.Subscription()
		rows = append(rows, fmt.Sprintf("%s | %s | %s | %s",
			sub.ID, sub.Customer.ID, sub.Status, formatTimestamp(sub.Created)))
	}
	if err := iter.Err(); err != nil {
		return "", fmt.Errorf("list subscriptions: %w", err)
	}
	if len(rows) == 0 {
		return "No subscriptions found.", nil
	}
	header := "ID                    | Customer                     | Status   | Created"
	return fmt.Sprintf("Subscriptions (%d)\n\n%s\n%s\n%s",
		len(rows), header, strings.Repeat("-", len(header)), strings.Join(rows, "\n")), nil
}

// CancelSubscription cancels a subscription.
func (c *StripeClient) CancelSubscription(_ context.Context, id string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if !c.settings.AllowCancel {
		return "", fmt.Errorf("blocked: cancel operations disabled (set STRIPE_ALLOW_CANCEL=true)")
	}
	sub, err := c.api.Subscriptions.Cancel(id, nil)
	if err != nil {
		return "", fmt.Errorf("cancel subscription: %w", err)
	}
	return fmt.Sprintf("Subscription %s cancelled (status: %s)", sub.ID, sub.Status), nil
}

// ListInvoices returns invoices.
func (c *StripeClient) ListInvoices(_ context.Context, limit int64, customerID, status string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if limit <= 0 {
		limit = 20
	}
	params := &stripe.InvoiceListParams{}
	params.Limit = stripe.Int64(limit)
	if customerID != "" {
		params.Customer = stripe.String(customerID)
	}
	if status != "" {
		params.Status = stripe.String(status)
	}
	iter := c.api.Invoices.List(params)
	var rows []string
	for iter.Next() {
		inv := iter.Invoice()
		custID := ""
		if inv.Customer != nil {
			custID = inv.Customer.ID
		}
		rows = append(rows, fmt.Sprintf("%s | %s | %s | %s | %s",
			inv.ID, custID, formatAmount(inv.AmountDue, inv.Currency), inv.Status, formatTimestamp(inv.Created)))
	}
	if err := iter.Err(); err != nil {
		return "", fmt.Errorf("list invoices: %w", err)
	}
	if len(rows) == 0 {
		return "No invoices found.", nil
	}
	header := "ID                    | Customer                     | Amount   | Status | Created"
	return fmt.Sprintf("Invoices (%d)\n\n%s\n%s\n%s",
		len(rows), header, strings.Repeat("-", len(header)), strings.Join(rows, "\n")), nil
}

// CreateRefund creates a refund for a payment intent.
func (c *StripeClient) CreateRefund(_ context.Context, paymentIntentID string, amount int64, reason string) (string, error) {
	if err := c.checkReady(); err != nil {
		return "", err
	}
	if !c.settings.AllowRefund {
		return "", fmt.Errorf("blocked: refund operations disabled (set STRIPE_ALLOW_REFUND=true)")
	}
	params := &stripe.RefundParams{
		PaymentIntent: stripe.String(paymentIntentID),
	}
	if amount > 0 {
		params.Amount = stripe.Int64(amount)
	}
	if reason != "" {
		params.Reason = stripe.String(reason)
	}
	ref, err := c.api.Refunds.New(params)
	if err != nil {
		return "", fmt.Errorf("create refund: %w", err)
	}
	return fmt.Sprintf("Refund created: %s (amount: %s %s, status: %s)",
		ref.ID, formatAmount(ref.Amount, ref.Currency), ref.Currency, ref.Status), nil
}

func formatAmount(cents int64, currency stripe.Currency) string {
	cur := strings.ToUpper(string(currency))
	// Zero-decimal currencies: these don't use cents
	zeroDec := map[string]bool{
		"BIF": true, "CLP": true, "DJF": true, "GNF": true, "JPY": true,
		"KMF": true, "KRW": true, "MGA": true, "PYG": true, "RWF": true,
		"UGX": true, "VND": true, "VUV": true, "XAF": true, "XOF": true, "XPF": true,
	}
	if zeroDec[cur] {
		return fmt.Sprintf("%d", cents)
	}
	return fmt.Sprintf("%.2f", float64(cents)/100)
}

func formatTimestamp(ts int64) string {
	if ts == 0 {
		return "N/A"
	}
	// Simple unix timestamp → human readable (UTC)
	return fmt.Sprintf("%d", ts)
}
