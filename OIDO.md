# Oido Stripe Extension

Control Stripe via MCP: read and manage customers, payments, products, prices, subscriptions, invoices, and refunds.

## Available Tools

### `st_get_balance`
Get Stripe account balance (available and pending amounts per currency).

### `st_list_customers`
List Stripe customers.

**Parameters:**
- `limit` (number, optional): Max results (default: 20)
- `email` (string, optional): Filter by email address

### `st_get_customer`
Get a Stripe customer by ID.

**Parameters:**
- `id` (string, required): Customer ID (cus_...)

### `st_create_customer`
Create a new Stripe customer. Requires `STRIPE_ALLOW_CREATE=true`.

**Parameters:**
- `email` (string, optional)
- `name` (string, optional)
- `phone` (string, optional)
- `description` (string, optional)

### `st_list_payment_intents`
List Stripe payment intents.

**Parameters:**
- `limit` (number, optional): Max results (default: 20)
- `customer` (string, optional): Filter by customer ID

### `st_get_payment_intent`
Get a Stripe payment intent by ID.

**Parameters:**
- `id` (string, required): Payment Intent ID (pi_...)

### `st_create_payment_intent`
Create a Stripe payment intent. Requires `STRIPE_ALLOW_CREATE=true`.

**Parameters:**
- `amount` (number, required): Amount in smallest currency unit (e.g. cents for USD)
- `currency` (string, required): ISO currency code (e.g. usd)
- `customer` (string, optional): Customer ID
- `description` (string, optional)

### `st_list_products`
List Stripe products.

**Parameters:**
- `limit` (number, optional): Max results (default: 20)
- `active` (string, optional): `"true"` or `"false"` to filter by active status

### `st_create_product`
Create a Stripe product. Requires `STRIPE_ALLOW_CREATE=true`.

**Parameters:**
- `name` (string, required)
- `description` (string, optional)

### `st_list_prices`
List Stripe prices.

**Parameters:**
- `limit` (number, optional): Max results (default: 20)
- `product` (string, optional): Filter by product ID
- `active` (string, optional): `"true"` or `"false"`

### `st_create_price`
Create a Stripe price for a product. Requires `STRIPE_ALLOW_CREATE=true`.

**Parameters:**
- `product` (string, required): Product ID
- `unit_amount` (number, required): Amount in smallest currency unit
- `currency` (string, required): ISO currency code
- `recurring_interval` (string, optional): `day`, `week`, `month`, or `year` (omit for one-time)

### `st_list_subscriptions`
List Stripe subscriptions.

**Parameters:**
- `limit` (number, optional): Max results (default: 20)
- `customer` (string, optional): Filter by customer ID
- `status` (string, optional): `active`, `canceled`, `past_due`, `trialing`, `unpaid`, `incomplete`

### `st_cancel_subscription`
Cancel a Stripe subscription immediately. Requires `STRIPE_ALLOW_CANCEL=true`.

**Parameters:**
- `id` (string, required): Subscription ID (sub_...)

### `st_list_invoices`
List Stripe invoices.

**Parameters:**
- `limit` (number, optional): Max results (default: 20)
- `customer` (string, optional): Filter by customer ID
- `status` (string, optional): `draft`, `open`, `paid`, `uncollectible`, `void`

### `st_create_refund`
Create a refund for a payment intent. Requires `STRIPE_ALLOW_REFUND=true`.

**Parameters:**
- `payment_intent` (string, required): Payment Intent ID
- `amount` (number, optional): Amount to refund in smallest currency unit (omit for full refund)
- `reason` (string, optional): `duplicate`, `fraudulent`, or `requested_by_customer`

## When to Use

- User asks about Stripe balance, revenue, or payments
- User wants to look up a customer or their subscriptions
- User wants to create a customer, product, price, or payment
- User wants to cancel a subscription or issue a refund
- User asks to list or search Stripe resources

## Notes

- **Read-only by default**: only list/get operations work without extra config
- **Write permissions**: set env vars to enable mutating operations
- **Prefer Restricted Keys**: `rk_test_...` / `rk_live_...` limit permissions to only what's needed; Secret Keys (`sk_...`) grant full access
- **Amounts**: always in smallest currency unit (cents for USD, pence for GBP, etc.)

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `STRIPE_API_KEY` | *(required)* | Stripe secret key |
| `STRIPE_ALLOW_CREATE` | `false` | Allow creating resources |
| `STRIPE_ALLOW_REFUND` | `false` | Allow creating refunds |
| `STRIPE_ALLOW_CANCEL` | `false` | Allow canceling subscriptions |
