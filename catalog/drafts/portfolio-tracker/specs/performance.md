# Performance

**Status:** Draft · **Prefix:** PERF

## Purpose

Show real returns, income and how the money is spread.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ReturnQuery | scope, from, to, method | portfolio or account or instrument, date, date, enum | yes | method: time_weighted, money_weighted |
| Classification | instrument, asset_class, region, sector | ids, enum, enum, text | no | user may override |
| Target | user, asset_class, percent | ids, enum, 0–100 | no | sum 100 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PERF-1 | Time-weighted return chains daily returns, so deposits and withdrawals don't count as gains or losses. | given 1,000 that grows 10 % and then a 1,000 deposit with no change, when computed, then the return is 10 % |
| PERF-2 | Money-weighted return (internal rate of return) uses the dates and sizes of cash flows, annualised for periods over one year. | given 1,000 in at the start and 1,100 at the end of one year, when computed, then it is 10 % |
| PERF-3 | Returns split into capital gain, dividends and interest, and currency effect, per holding and in total. | given a foreign stock flat in its currency and +5 % in the base currency, when shown, then the currency effect is 5 % |
| PERF-4 | Dividends and interest show per month and per instrument, with the trailing 12-month total. | given 4 quarterly dividends of 25, when shown, then trailing 12 months is 100 |
| PERF-5 | Allocation shows the share of value by asset class, region, currency, sector and account, and the drift from target percentages. | given target 60 % stocks and 70 % held, when shown, then drift is +10 points |
| PERF-6 | Reports export as CSV and PDF, including realised gains per tax year. | given a tax year, when exported, then each sale and its gain are listed |

## Examples

- +10 % then a deposit → 10 % time-weighted
- 1,000 → 1,100 in a year → 10 % money-weighted
- 4 × 25 dividends → 100 trailing
- 70 % stocks vs 60 % target → +10
