---
specfork: 1
name: "@specfork/expenses"
summary: Employees snap receipts that are read automatically, add mileage and per diems, group expenses into reports, and get them approved against spending policies and reimbursed.
license: CC-BY-4.0
tags: [finance, expenses, receipts, approvals, reimbursement]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Expenses

Employees who spend company money take a photo of the receipt; the app reads merchant, date,
amount and tax. Mileage and daily allowances are added in a few taps. Expenses go into a
report that follows an approval chain, policies flag what breaks the rules, and finance
reimburses approved reports and exports them to the books.

Inspired by apps like Expensify and Zoho Expense.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [capture.md](specs/capture.md) | CAP | Receipts, reading receipts, expenses, mileage, per diem, currencies |
| [reports.md](specs/reports.md) | RPT | Reports, approval chains, policies and violations |
| [payout.md](specs/payout.md) | PAY | Reimbursement, accounting export, analytics |

A company is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
