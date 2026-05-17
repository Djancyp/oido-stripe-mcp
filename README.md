# oido-stripe

MCP plugin for Stripe. Read and manage customers, payments, products, prices, subscriptions, invoices, and refunds directly from your AI assistant.

## Features

- **Read-only by default** — safe to connect with just an API key
- **Granular write permissions** — enable create/refund/cancel individually via env vars
- **14 MCP tools** covering the full Stripe resource lifecycle
- **7 slash commands** for common workflows
- **Static binary** — no runtime dependencies, CGO disabled

## Installation

```bash
make build
```

Then register `oido-stripe-mcp` as an MCP server or install via the Oido extension system.

## Configuration

| Variable | Required | Default | Description |
|---|---|---|---|
| `STRIPE_API_KEY` | yes | — | Restricted key (`rk_test_...` / `rk_live_...`) **recommended**, or Secret key (`sk_test_...` / `sk_live_...`) |
| `STRIPE_ALLOW_CREATE` | no | `false` | Allow creating customers, products, prices, payment intents |
| `STRIPE_ALLOW_REFUND` | no | `false` | Allow creating refunds |
| `STRIPE_ALLOW_CANCEL` | no | `false` | Allow canceling subscriptions |

## Tools

| Tool | Description | Permission |
|---|---|---|
| `st_get_balance` | Account balance (available + pending) | — |
| `st_list_customers` | List customers, filter by email | — |
| `st_get_customer` | Get customer by ID | — |
| `st_create_customer` | Create a customer | `STRIPE_ALLOW_CREATE` |
| `st_list_payment_intents` | List payments, filter by customer | — |
| `st_get_payment_intent` | Get payment intent by ID | — |
| `st_create_payment_intent` | Create a payment intent | `STRIPE_ALLOW_CREATE` |
| `st_list_products` | List products, filter by active | — |
| `st_create_product` | Create a product | `STRIPE_ALLOW_CREATE` |
| `st_list_prices` | List prices, filter by product | — |
| `st_create_price` | Create a price (one-time or recurring) | `STRIPE_ALLOW_CREATE` |
| `st_list_subscriptions` | List subscriptions, filter by customer/status | — |
| `st_cancel_subscription` | Cancel a subscription | `STRIPE_ALLOW_CANCEL` |
| `st_list_invoices` | List invoices, filter by customer/status | — |
| `st_create_refund` | Refund a payment intent | `STRIPE_ALLOW_REFUND` |

## Commands

| Command | Description |
|---|---|
| `/get-balance` | Show account balance |
| `/list-customers` | List customers (optional email + limit) |
| `/list-payments` | List payment intents (optional customer + limit) |
| `/list-subscriptions` | List subscriptions (optional customer, status, limit) |
| `/list-invoices` | List invoices (optional customer, status, limit) |
| `/list-products` | List products and prices (optional active filter) |
| `/create-refund` | Refund a payment intent |

## Usage Examples

```
# Read balance
"What's our current Stripe balance?"

# Find a customer
"Find the customer with email alice@example.com"

# Check payments
"Show me the last 10 payments for customer cus_ABC123"

# Manage subscriptions
"List all active subscriptions"

# Create a product + price
"Create a Pro Plan product at $29/month"

# Refund
"Refund payment pi_XYZ for fraud"
```

## Amount Format

All amounts are in the **smallest currency unit** (e.g. cents for USD):
- $10.00 → `1000`
- €5.50 → `550`

Zero-decimal currencies (JPY, KRW, etc.) use the face value directly.

## Development

```bash
make build   # build binary
make dist    # build + zip for distribution
make clean   # remove binary and dist/
```

## Tech Stack

- Go 1.26+ with `CGO_ENABLED=0` (fully static)
- [`stripe-go/v82`](https://github.com/stripe/stripe-go) — official Stripe SDK
- [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk) — MCP server
