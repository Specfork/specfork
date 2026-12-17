---
specfork: 1
name: "@specfork/invoicing"
summary: Keep clients and items, send quotes that turn into invoices, add taxes and discounts, bill on a schedule with recurring invoices, take online payments, send reminders and track what is owed.
license: CC-BY-4.0
tags: [invoicing, billing, finance, small-business, freelancers]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
---

# Invoicing

Freelancers and small businesses send professional invoices without accounting software.
They keep a list of clients and items, send a quote, turn it into an invoice when accepted,
and let the client pay online. Recurring invoices go out by themselves, reminders chase late
payers, and reports show what is outstanding.

Inspired by apps like FreshBooks and Zoho Invoice.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [clients.md](specs/clients.md) | CLI | Business profile, clients, items, taxes, client portal |
| [invoices.md](specs/invoices.md) | INV | Quotes, invoices, numbering, totals, PDF, sending |
| [recurring.md](specs/recurring.md) | REC | Recurring invoices, reminders, late fees |
| [payments.md](specs/payments.md) | PAYT | Online and manual payments, partial payments, credit notes, reports |

A business is a team (`@specfork/teams`); people sign in with `@specfork/auth`. Online payment
goes through `@specfork/payments`.
