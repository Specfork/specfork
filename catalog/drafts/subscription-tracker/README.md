---
specfork: 1
name: "@specfork/subscription-tracker"
summary: Keep a list of recurring subscriptions and bills, see what they cost per month and year in one currency, get reminders before renewals and trial ends, and track cancellations.
license: CC-BY-4.0
tags: [finance, subscriptions, budgeting, reminders, personal]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Subscription tracker

Streaming, software, gym, phone plan: small recurring payments add up. People list their
subscriptions with price, cycle and next payment date, and see the monthly and yearly total
by category. Reminders arrive before renewals and before free trials turn paid, and cancelled
subscriptions show what was saved.

Inspired by apps like Rocket Money.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [subscriptions.md](specs/subscriptions.md) | SUB | Subscriptions, cycles, next dates, categories, currencies, cancellations |
| [insights.md](specs/insights.md) | INS | Totals, upcoming payments, reminders, savings, export |

People sign in with `@specfork/auth`; budgets as a whole are `@specfork/budget`.
