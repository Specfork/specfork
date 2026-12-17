---
specfork: 1
name: "@specfork/subscription-billing"
summary: Billing for subscription businesses with plans, add-ons and coupons, trials, proration on changes, usage-based charges, invoices and credit notes, failed-payment recovery and a customer portal.
license: CC-BY-4.0
tags: [billing, subscriptions, saas, invoicing, payments]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Subscription billing

A software company bills its customers on plans with add-ons, per-seat and usage-based
prices. Customers start trials, upgrade and downgrade mid-period with fair proration, and pay
invoices automatically. Failed payments are retried and chased, and customers manage their
plan and invoices in a self-service portal. This is a full billing engine; apps that only need
a simple recurring price use `@specfork/payments` directly.

Inspired by apps like Chargebee and Recurly.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [catalog.md](specs/catalog.md) | PLAN | Products, plans, price models, add-ons, coupons |
| [subscriptions.md](specs/subscriptions.md) | SUBS | Subscriptions, trials, changes and proration, usage, cancellation |
| [invoices.md](specs/invoices.md) | INV | Invoices, taxes, credit notes, payments, revenue reports |
| [recovery.md](specs/recovery.md) | REC | Retries, reminder emails, customer portal, events |

The billing team is a `@specfork/teams` team; card payments go through `@specfork/payments`.
