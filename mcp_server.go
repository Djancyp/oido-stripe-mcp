package main

import (
	"context"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// MCPHandler holds tool handler state.
type MCPHandler struct {
	stripe *StripeClient
}

func NewMCPHandler(s *StripeClient) *MCPHandler {
	return &MCPHandler{stripe: s}
}

// --- Arg types ---

type GetBalanceArgs struct{}

type ListCustomersArgs struct {
	Limit int64  `json:"limit"`
	Email string `json:"email"`
}

type GetCustomerArgs struct {
	ID string `json:"id"`
}

type CreateCustomerArgs struct {
	Email       string `json:"email"`
	Name        string `json:"name"`
	Phone       string `json:"phone"`
	Description string `json:"description"`
}

type ListPaymentIntentsArgs struct {
	Limit    int64  `json:"limit"`
	Customer string `json:"customer"`
}

type GetPaymentIntentArgs struct {
	ID string `json:"id"`
}

type CreatePaymentIntentArgs struct {
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Customer    string `json:"customer"`
	Description string `json:"description"`
}

type ListProductsArgs struct {
	Limit  int64  `json:"limit"`
	Active string `json:"active"`
}

type CreateProductArgs struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type ListPricesArgs struct {
	Limit   int64  `json:"limit"`
	Product string `json:"product"`
	Active  string `json:"active"`
}

type CreatePriceArgs struct {
	Product           string `json:"product"`
	UnitAmount        int64  `json:"unit_amount"`
	Currency          string `json:"currency"`
	RecurringInterval string `json:"recurring_interval"`
}

type ListSubscriptionsArgs struct {
	Limit    int64  `json:"limit"`
	Customer string `json:"customer"`
	Status   string `json:"status"`
}

type CancelSubscriptionArgs struct {
	ID string `json:"id"`
}

type ListInvoicesArgs struct {
	Limit    int64  `json:"limit"`
	Customer string `json:"customer"`
	Status   string `json:"status"`
}

type CreateRefundArgs struct {
	PaymentIntent string `json:"payment_intent"`
	Amount        int64  `json:"amount"`
	Reason        string `json:"reason"`
}

// --- RunMCPServer ---

func RunMCPServer() {
	s, err := NewStripeClient()
	if err != nil {
		log.Printf("Warning: Stripe client init failed: %v", err)
		s = &StripeClient{settings: parseStripeSettings()}
	}

	h := NewMCPHandler(s)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "oido-stripe",
		Version: "1.0.0",
	}, nil)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_get_balance",
		Description: "Get Stripe account balance (available and pending).",
	}, h.HandleGetBalance)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_list_customers",
		Description: "List Stripe customers. Optionally filter by email.",
	}, h.HandleListCustomers)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_get_customer",
		Description: "Get a Stripe customer by ID.",
	}, h.HandleGetCustomer)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_create_customer",
		Description: "Create a new Stripe customer. Requires STRIPE_ALLOW_CREATE=true.",
	}, h.HandleCreateCustomer)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_list_payment_intents",
		Description: "List Stripe payment intents. Optionally filter by customer ID.",
	}, h.HandleListPaymentIntents)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_get_payment_intent",
		Description: "Get a Stripe payment intent by ID.",
	}, h.HandleGetPaymentIntent)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_create_payment_intent",
		Description: "Create a Stripe payment intent. Amount in smallest currency unit (e.g. cents). Requires STRIPE_ALLOW_CREATE=true.",
	}, h.HandleCreatePaymentIntent)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_list_products",
		Description: "List Stripe products. Optionally filter by active status.",
	}, h.HandleListProducts)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_create_product",
		Description: "Create a Stripe product. Requires STRIPE_ALLOW_CREATE=true.",
	}, h.HandleCreateProduct)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_list_prices",
		Description: "List Stripe prices. Optionally filter by product ID.",
	}, h.HandleListPrices)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_create_price",
		Description: "Create a Stripe price for a product. Amount in smallest currency unit. recurring_interval: day/week/month/year (omit for one-time). Requires STRIPE_ALLOW_CREATE=true.",
	}, h.HandleCreatePrice)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_list_subscriptions",
		Description: "List Stripe subscriptions. Filter by customer or status (active/canceled/past_due/trialing/unpaid/incomplete).",
	}, h.HandleListSubscriptions)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_cancel_subscription",
		Description: "Cancel a Stripe subscription immediately. Requires STRIPE_ALLOW_CANCEL=true.",
	}, h.HandleCancelSubscription)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_list_invoices",
		Description: "List Stripe invoices. Optionally filter by customer or status (draft/open/paid/uncollectible/void).",
	}, h.HandleListInvoices)

	mcp.AddTool(server, &mcp.Tool{
		Name:        "st_create_refund",
		Description: "Create a refund for a payment intent. Amount in smallest currency unit (omit to refund full amount). Requires STRIPE_ALLOW_REFUND=true.",
	}, h.HandleCreateRefund)

	ctx := context.Background()
	log.Println("Oido Stripe MCP Server starting on stdio...")
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		log.Fatalf("MCP server error: %v", err)
	}
}

// --- Handlers ---

func errResult(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
		IsError: true,
	}
}

func okResult(text string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}
}

func (h *MCPHandler) HandleGetBalance(ctx context.Context, _ *mcp.CallToolRequest, _ GetBalanceArgs) (*mcp.CallToolResult, any, error) {
	res, err := h.stripe.GetBalance(ctx)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleListCustomers(ctx context.Context, _ *mcp.CallToolRequest, args ListCustomersArgs) (*mcp.CallToolResult, any, error) {
	res, err := h.stripe.ListCustomers(ctx, args.Limit, args.Email)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleGetCustomer(ctx context.Context, _ *mcp.CallToolRequest, args GetCustomerArgs) (*mcp.CallToolResult, any, error) {
	if args.ID == "" {
		return errResult("Error: id is required"), nil, nil
	}
	res, err := h.stripe.GetCustomer(ctx, args.ID)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleCreateCustomer(ctx context.Context, _ *mcp.CallToolRequest, args CreateCustomerArgs) (*mcp.CallToolResult, any, error) {
	res, err := h.stripe.CreateCustomer(ctx, args.Email, args.Name, args.Phone, args.Description)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleListPaymentIntents(ctx context.Context, _ *mcp.CallToolRequest, args ListPaymentIntentsArgs) (*mcp.CallToolResult, any, error) {
	res, err := h.stripe.ListPaymentIntents(ctx, args.Limit, args.Customer)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleGetPaymentIntent(ctx context.Context, _ *mcp.CallToolRequest, args GetPaymentIntentArgs) (*mcp.CallToolResult, any, error) {
	if args.ID == "" {
		return errResult("Error: id is required"), nil, nil
	}
	res, err := h.stripe.GetPaymentIntent(ctx, args.ID)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleCreatePaymentIntent(ctx context.Context, _ *mcp.CallToolRequest, args CreatePaymentIntentArgs) (*mcp.CallToolResult, any, error) {
	if args.Amount <= 0 {
		return errResult("Error: amount must be > 0"), nil, nil
	}
	if args.Currency == "" {
		return errResult("Error: currency is required"), nil, nil
	}
	res, err := h.stripe.CreatePaymentIntent(ctx, args.Amount, args.Currency, args.Customer, args.Description)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleListProducts(ctx context.Context, _ *mcp.CallToolRequest, args ListProductsArgs) (*mcp.CallToolResult, any, error) {
	var activePtr *bool
	if args.Active == "true" {
		t := true
		activePtr = &t
	} else if args.Active == "false" {
		f := false
		activePtr = &f
	}
	res, err := h.stripe.ListProducts(ctx, args.Limit, activePtr)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleCreateProduct(ctx context.Context, _ *mcp.CallToolRequest, args CreateProductArgs) (*mcp.CallToolResult, any, error) {
	if args.Name == "" {
		return errResult("Error: name is required"), nil, nil
	}
	res, err := h.stripe.CreateProduct(ctx, args.Name, args.Description)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleListPrices(ctx context.Context, _ *mcp.CallToolRequest, args ListPricesArgs) (*mcp.CallToolResult, any, error) {
	var activePtr *bool
	if args.Active == "true" {
		t := true
		activePtr = &t
	} else if args.Active == "false" {
		f := false
		activePtr = &f
	}
	res, err := h.stripe.ListPrices(ctx, args.Limit, args.Product, activePtr)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleCreatePrice(ctx context.Context, _ *mcp.CallToolRequest, args CreatePriceArgs) (*mcp.CallToolResult, any, error) {
	if args.Product == "" {
		return errResult("Error: product is required"), nil, nil
	}
	if args.UnitAmount <= 0 {
		return errResult("Error: unit_amount must be > 0"), nil, nil
	}
	if args.Currency == "" {
		return errResult("Error: currency is required"), nil, nil
	}
	res, err := h.stripe.CreatePrice(ctx, args.Product, args.UnitAmount, args.Currency, args.RecurringInterval)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleListSubscriptions(ctx context.Context, _ *mcp.CallToolRequest, args ListSubscriptionsArgs) (*mcp.CallToolResult, any, error) {
	res, err := h.stripe.ListSubscriptions(ctx, args.Limit, args.Customer, args.Status)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleCancelSubscription(ctx context.Context, _ *mcp.CallToolRequest, args CancelSubscriptionArgs) (*mcp.CallToolResult, any, error) {
	if args.ID == "" {
		return errResult("Error: id is required"), nil, nil
	}
	res, err := h.stripe.CancelSubscription(ctx, args.ID)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleListInvoices(ctx context.Context, _ *mcp.CallToolRequest, args ListInvoicesArgs) (*mcp.CallToolResult, any, error) {
	res, err := h.stripe.ListInvoices(ctx, args.Limit, args.Customer, args.Status)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}

func (h *MCPHandler) HandleCreateRefund(ctx context.Context, _ *mcp.CallToolRequest, args CreateRefundArgs) (*mcp.CallToolResult, any, error) {
	if args.PaymentIntent == "" {
		return errResult("Error: payment_intent is required"), nil, nil
	}
	res, err := h.stripe.CreateRefund(ctx, args.PaymentIntent, args.Amount, args.Reason)
	if err != nil {
		return errResult(fmt.Sprintf("Error: %v", err)), nil, nil
	}
	return okResult(res), nil, nil
}
