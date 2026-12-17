---
specfork: 1
name: "@specfork/shared-expenses"
summary: Share costs in groups of friends, flatmates or travellers with equal, exact, percentage or share-based splits, running balances, simplified debts, settling up and several currencies.
license: CC-BY-4.0
tags: [finance, expenses, groups, travel, personal]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Shared expenses

Flatmates, couples and travel groups add what each person paid and how it should be split.
The app keeps a running balance of who owes whom, suggests the fewest payments that settle
everything, records repayments, and handles expenses in several currencies.

Inspired by apps like Splitwise.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [expenses.md](specs/expenses.md) | EXP | Groups, members, expenses, split methods, recurring, receipts |
| [balances.md](specs/balances.md) | BAL | Balances, simplified debts, settling up, currencies, export |

People sign in with `@specfork/auth`; friends without an account can be added by name or email.
