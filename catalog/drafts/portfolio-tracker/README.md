---
specfork: 1
name: "@specfork/portfolio-tracker"
summary: Track investments and other assets across accounts from transactions and prices, with net worth over time, asset allocation, dividends, and performance that accounts for deposits and withdrawals.
license: CC-BY-4.0
tags: [finance, investing, portfolio, net-worth, personal]
requires:
  "@specfork/auth": "^0.3.0"
---

# Portfolio tracker

Investors see everything they own in one place: brokerage accounts, retirement plans, cash,
crypto, property and loans. Holdings are computed from transactions (buys, sells, dividends,
splits), valued with daily prices, and converted to one currency. The app shows net worth over
time, allocation by asset class, region and currency, dividend income, and true returns that
aren't fooled by money moving in and out.

Inspired by apps like Empower, Kubera and Sharesight.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [holdings.md](specs/holdings.md) | HOLD | Accounts, instruments, transactions, imports, cost basis |
| [valuation.md](specs/valuation.md) | VAL | Prices, currencies, manual assets, net worth history |
| [performance.md](specs/performance.md) | PERF | Returns, dividends, allocation, reports |

People sign in with `@specfork/auth`; the app only reads data and never trades.
