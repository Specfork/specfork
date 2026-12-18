---
specfork: 1
name: "@specfork/accounting"
summary: Double-entry bookkeeping for small businesses with a chart of accounts, journals, bank feeds and reconciliation, sales invoices and supplier bills, VAT returns and financial statements.
license: CC-BY-4.0
tags: [accounting, bookkeeping, finance, small-business, tax]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
---

# Accounting

A small business keeps its books without being an accountant. Every sale, bill, payment and
bank line becomes a balanced journal entry behind the scenes. Bank statements come in and are
matched to what was recorded, sales tax adds up for the return, and the profit and loss,
balance sheet and other reports are always current. An accountant can join to review and
close periods.

Inspired by apps like QuickBooks and Xero.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [ledger.md](specs/ledger.md) | LED | Chart of accounts, journal entries, periods, currencies |
| [sales-purchases.md](specs/sales-purchases.md) | SP | Contacts, sales invoices, bills, payments, credit notes |
| [banking.md](specs/banking.md) | BANK | Bank accounts, statement import, matching, rules, reconciliation |
| [tax.md](specs/tax.md) | TAX | Tax rates, tax on transactions, tax returns |
| [reports.md](specs/reports.md) | RPT | Profit and loss, balance sheet, trial balance, ledgers, ageing |

An organisation is a team (`@specfork/teams`): owners, staff and an invited accountant sign in with `@specfork/auth`.
