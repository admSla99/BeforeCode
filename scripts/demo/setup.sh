#!/usr/bin/env bash
# setup.sh <dir>: create the demo repository for the VHS tapes.
#
# record.sh runs it inside the VHS container, with a Linux bfc on PATH. It
# makes <dir>/remote.git, a bare repository standing in for GitHub, and
# <dir>/shop, a clone of a fictional online shop that uses BeforeCode, with
# plans in every state the README shows:
#
#   Payments via Stripe        in-progress: T-1 completed, T-2 claimed
#   Rate-limit the public API  approved, its Tasks still open
#   Export invoices as PDF     in-review
#   Dark mode for the shop     draft, in its Grill, one Question open
#   Search across orders       draft, only intent.md
#
# The people are made up: Jana (jana@example.com) runs the TUI in the tapes,
# Tom (tom@example.com) is her teammate. The config sets
# approval.required_approvals to 0, so Jana approves her own plans.
set -euo pipefail

dir=${1:?usage: setup.sh <dir>}
rm -rf "$dir"
mkdir -p "$dir"
cd "$dir"

export GIT_CONFIG_NOSYSTEM=1
export HOME=$dir/home
mkdir -p "$HOME"
git config --global init.defaultBranch main
git config --global user.name Jana
git config --global user.email jana@example.com
git config --global advice.detachedHead false
unset CLAUDECODE

# as <name> <command...>: run a command as Tom instead of Jana.
as() {
  local name=$1 email
  email="$(echo "$1" | tr '[:upper:]' '[:lower:]')@example.com"
  shift
  GIT_AUTHOR_NAME=$name GIT_AUTHOR_EMAIL=$email GIT_COMMITTER_NAME=$name GIT_COMMITTER_EMAIL=$email "$@"
}

# agent <command...>: run a command as Jana's Claude Code, as in the Grill.
agent() { CLAUDECODE=1 "$@"; }

# plan <title> <intent.md>: create a plan from an intent and print its Short ID.
plan() {
  local id
  id=$(bfc new --no-edit "$1" | awk 'NR == 1 { print $1 }')
  printf '%s' "$2" | bfc edit "$id" --intent --stdin >/dev/null
  printf '%s' "$id"
}

git init -q --bare "$dir/remote.git"
git clone -q "$dir/remote.git" "$dir/shop" 2>/dev/null
cd "$dir/shop"

mkdir -p cmd/shop internal/payments
cat >README.md <<'EOF'
# Shop

A small online shop: catalogue, cart, checkout and invoices.
EOF
cat >cmd/shop/main.go <<'EOF'
package main

func main() {}
EOF
cat >internal/payments/payments.go <<'EOF'
// Package payments charges customers.
package payments
EOF
printf 'module example.com/shop\n\ngo 1.24\n' >go.mod
git add -A
git commit -q -m "Start the shop"
git push -q origin main 2>/dev/null

bfc init >/dev/null
sed -i 's/required_approvals: [0-9]*/required_approvals: 0/; s/run: auto/run: manual/' .beforecode/config.yaml
git add .beforecode
git commit -q -m "Set up BeforeCode"
git push -q origin main 2>/dev/null

# Search across orders: draft, only intent.md.
plan "Search across orders" '---
title: Search across orders
labels: [orders]
---

## Problem

Support finds an order only by its number. Customers call with a name, an email or a product, and support scrolls through the order list by hand.

## Who it is for

The support team, and customers who wait on the phone.

## How we know it worked

Support finds an order by customer name, email or product in one search box, in under a second.

## Out of scope

Search for customers in the shop itself.
' >/dev/null

# Dark mode for the shop: draft in its Grill.
dark=$(plan "Dark mode for the shop" '---
title: Dark mode for the shop
labels: [ui]
---

## Problem

The shop has only a light theme. Customers who browse in the evening ask for a dark one.

## Who it is for

Customers who prefer dark screens, most of them on mobile.

## How we know it worked

The shop follows the system setting and every page stays readable in both themes.

## Out of scope

A theme editor or custom colours.
')
q1=$(agent bfc ask "$dark" --to jana@example.com --ref intent.md \
  --option "Follow the system setting" --option "A toggle in the header" --option "Both" \
  --recommend "Follow the system setting" \
  -m "Should the shop follow the system setting, offer a toggle, or both?")
q2=$(agent bfc ask "$dark" --to jana@example.com --ref intent.md \
  --option "Yes, darker variants" --option "No, keep them as they are" \
  --recommend "Yes, darker variants" \
  -m "Product photos on a white background look harsh in dark mode. Should we ship darker variants?")
# Both Questions came before the first answer: they are round 1. The next is round 2.
bfc reply "$q1" -m "Follow the system setting. A toggle can come later." >/dev/null
bfc reply "$q2" -m "No, keep them as they are; the photos come from the suppliers." >/dev/null
agent bfc ask "$dark" --to jana@example.com --ref intent.md \
  --option "All pages" --option "Shop pages only, not the admin" \
  --recommend "Shop pages only, not the admin" \
  -m "Does dark mode cover the admin pages too, or only the shop?" >/dev/null

# Export invoices as PDF: in review.
pdf=$(plan "Export invoices as PDF" '---
title: Export invoices as PDF
labels: [invoices]
---

## Problem

Invoices exist only as HTML pages. Customers and accountants ask for a PDF they can file.

## Who it is for

Customers and their accountants.

## How we know it worked

Every invoice page has a "Download PDF" link, and the PDF looks like the page.

## Out of scope

Credit notes and quotes.
')
bfc edit "$pdf" --stdin >/dev/null <<'EOF'
## Context

Invoices are rendered by `internal/invoices` as HTML templates. There is no PDF library in the shop yet.

## Approach

Render the same template to PDF with a headless browser in a worker, cache the file per invoice version, and add a "Download PDF" link to the invoice page.

## Affected areas

- `internal/invoices`
- the invoice page template
- the worker queue

## Out of scope

- Credit notes and quotes.
- Emailing invoices.

## Tasks

- T-1: Render an invoice template to PDF in the worker.
- T-2: Cache the PDF per invoice version.
- T-3: Add the "Download PDF" link to the invoice page.

## Acceptance criteria

- AC-1: Every invoice page links to a PDF of the same invoice.
- AC-2: The PDF shows the same lines, totals and taxes as the page.
- AC-3: A changed invoice gets a new PDF; an unchanged one is served from the cache.
EOF
bfc submit "$pdf" >/dev/null

# Rate-limit the public API: approved, Tasks open.
rate=$(plan "Rate-limit the public API" '---
title: Rate-limit the public API
labels: [api]
---

## Problem

One partner script can send thousands of requests a minute to the public API and slow the shop down for everyone.

## Who it is for

Customers of the shop, and partners who use the API fairly.

## How we know it worked

A client over its limit gets HTTP 429 with a Retry-After header, and the shop stays fast during a burst.

## Out of scope

Billing partners by usage.
')
bfc edit "$rate" --stdin >/dev/null <<'EOF'
## Context

The public API is served by `internal/api`. Every request carries an API key.

## Approach

A token bucket per API key, kept in Redis, checked in a middleware before the handlers.

## Affected areas

- `internal/api` (middleware)
- Redis configuration

## Out of scope

- Billing partners by usage.

## Tasks

- T-1: Add a token bucket per API key in Redis.
- T-2: Check it in a middleware and answer 429 with Retry-After.
- T-3: Document the limits in the API reference.

## Acceptance criteria

- AC-1: A client over its limit gets HTTP 429 with a Retry-After header.
- AC-2: Limits are per API key and configurable.
- AC-3: The API reference lists the limits.
EOF
bfc submit "$rate" >/dev/null
bfc approve "$rate" -m "Looks good." >/dev/null

# Payments via Stripe: in progress.
pay=$(plan "Payments via Stripe" '---
title: Payments via Stripe
labels: [payments]
---

## Problem

Customers can pay only by bank transfer. Orders wait days for the money, and many customers leave at checkout.

## Who it is for

Customers who want to pay by card, and the shop team, who ship sooner.

## How we know it worked

A customer pays by card at checkout, and the order is marked paid within a minute.

## Out of scope

Subscriptions and refunds from the shop.
')
bfc edit "$pay" --stdin >/dev/null <<'EOF'
## Context

Checkout ends in `internal/payments`, which today only shows the bank details. Stripe Checkout hosts the card form, so no card data reaches the shop.

## Approach

Create a Stripe Checkout Session when the customer confirms the order, redirect to it, and mark the order paid from the `checkout.session.completed` webhook. The webhook is the only source of truth for "paid".

## Affected areas

- `internal/payments`
- the checkout page
- configuration: the Stripe keys

## Out of scope

- Subscriptions.
- Refunds from the shop; they stay in the Stripe dashboard.

## Tasks

- T-1: Add the Stripe client and the keys to the configuration.
- T-2: Create a Checkout Session at checkout and redirect to it.
- T-3: Handle the `checkout.session.completed` webhook and mark the order paid.
- T-4: Show the payment status on the order page.

## Acceptance criteria

- AC-1: A customer can pay an order by card through Stripe Checkout.
- AC-2: The order is marked paid only by the verified webhook.
- AC-3: A failed or cancelled payment leaves the order unpaid and the cart intact.
- AC-4: No card data is stored or logged by the shop.
EOF
bfc submit "$pay" >/dev/null
bfc approve "$pay" -m "Approved. Keep refunds out of it." >/dev/null
as Tom bfc claim "$pay" T-1 >/dev/null
as Tom bfc handoff "$pay" T-1 --done --no-checks "demo data, no check ran" >/dev/null <<'EOF'
Stripe client and keys in the configuration.

## Changed
- internal/payments/stripe.go: the client, built from STRIPE_SECRET_KEY.
- config: stripe.secret_key and stripe.webhook_secret.

## Acceptance criteria
- AC-4: covered; the keys are read from the environment and never logged.

## Tests
- go test ./internal/payments: pass.

## Left
none

## Questions
none
EOF
as Tom bfc claim "$pay" T-2 >/dev/null
bfc push >/dev/null
