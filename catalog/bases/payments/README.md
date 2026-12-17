---
specfork: 1
name: "@specfork/payments"
summary: Take one-off and recurring card payments through a payment provider, with prices in minor units, hosted checkout, refunds, retries for failed renewals and provider events.
license: CC-BY-4.0
tags: [payments, billing, checkout, subscriptions]
requires:
  "@specfork/auth": "^0.3.0"
---

# Payments

A base spec for apps that charge money. The app never sees card numbers: a payment
provider hosts the checkout and holds payment methods, and tells the app what happened
through signed events. Apps that sell things (stores, tickets, memberships, courses)
require this spec instead of describing payments themselves.

| Area | Prefix | Covers |
|---|---|---|
| [checkout.md](specs/checkout.md) | PAY | Money amounts, checkout, payments, refunds, provider events |
| [recurring.md](specs/recurring.md) | RCUR | Recurring prices, renewals, failed payments, cancelling, customer portal |

Which provider is used is the app's choice; this spec only fixes the behaviour the app relies on.
