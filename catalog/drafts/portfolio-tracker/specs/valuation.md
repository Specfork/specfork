# Valuation

**Status:** Draft · **Prefix:** VAL

## Purpose

Put a current value on everything and show how net worth changes over time.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Price | instrument, date, close, currency, source | ids, date, number, text, enum | yes | source: provider, manual |
| FxRate | from, to, date, rate | text, text, date, number | yes | daily |
| ManualValue | account, date, value | ids, date, Money | no | property, cars, loans |
| Snapshot | user, date, net_worth, assets, liabilities, by_account | ids, date, Money, Money, Money, map | yes | daily |
| Settings | user, base_currency | ids, text | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| VAL-1 | Holdings are valued at the latest close price; on days without a price (weekends, holidays), the last earlier price is used. | given no price on Saturday, when valued, then Friday's close is used |
| VAL-2 | Values convert to the user's base currency at that day's rate. | given 100 USD and a rate of 0.9 to EUR, when valued in EUR, then it is 90 EUR |
| VAL-3 | Manual assets and liabilities hold the latest value entered; loans count as negative. | given a house at 300,000 and a mortgage at 200,000, when summed, then they add 100,000 to net worth |
| VAL-4 | A daily snapshot records net worth, assets and liabilities; the chart shows them over 1 month to all time. | given 365 snapshots, when "1 year" is shown, then 365 points are drawn |
| VAL-5 | History is rebuilt from transactions and historical prices when past transactions are added or changed. | given a buy added for last year, when saved, then last year's snapshots change |
| VAL-6 | Prices older than 3 trading days for an instrument are flagged stale on its holding. | given no price for 5 days, when shown, then the holding is marked stale |

## Examples

- Saturday → Friday's close
- 100 USD at 0.9 → 90 EUR
- house 300,000 − mortgage 200,000 → +100,000
- 5 days without price → stale
