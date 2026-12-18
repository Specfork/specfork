# Holdings

**Status:** Draft · **Prefix:** HOLD

## Purpose

Know exactly what is held in each account, built from the transactions that made it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Account | id, user, name, kind, currency, institution, sync | ids, text, enum, text, text, enum | yes | kind: brokerage, retirement, bank, crypto, property, loan, other; sync: manual, import, connected |
| Instrument | id, symbol, exchange, isin, name, type, currency | ids, text, text, text, text, enum, text | yes | type: stock, fund, etf, bond, crypto, cash, other |
| Transaction | id, account, instrument, kind, date, quantity, price, fees, amount, currency | ids, enum, date, number, Money, Money, Money, text | yes | kind: buy, sell, dividend, interest, deposit, withdrawal, split, transfer_in, transfer_out, fee |
| Holding | account, instrument, quantity, cost_basis | ids, number, Money | yes | computed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| HOLD-1 | Holdings are computed from transactions in date order: buys and transfers in add quantity, sells and transfers out remove it; a sell of more than held is refused with `insufficient_quantity`. | given 10 held, when a sell of 12 is added, then the error is `insufficient_quantity` |
| HOLD-2 | Splits multiply quantity and divide the cost per unit, keeping total cost the same. | given 10 at 100 and a 2:1 split, when applied, then 20 at 50 |
| HOLD-3 | Cost basis uses the account's method (average cost or first in, first out); a sell records its realised gain. | given buys 10 at 100 and 10 at 120 with FIFO, when 10 are sold at 130, then the gain is 300 |
| HOLD-4 | Transactions import from CSV with column mapping and from common broker export formats; duplicates (same account, date, instrument, kind, quantity, amount) are skipped. | given the same CSV imported twice, when done, then nothing is duplicated |
| HOLD-5 | Connected accounts sync through an aggregation provider the user authorises, read-only, once a day and on demand. | given a connected account, when synced, then new transactions appear |
| HOLD-6 | Instruments are matched by ISIN or symbol and exchange; unknown ones are created as custom instruments priced by hand. | given an unlisted fund, when imported, then a custom instrument is created |
| HOLD-7 | Cash balances per account follow deposits, withdrawals, buys, sells, dividends and fees. | given 1,000 deposited and a buy of 600 with fee 5, when computed, then cash is 395 |

## Examples

- sell 12 of 10 → `insufficient_quantity`
- 10 at 100, split 2:1 → 20 at 50
- FIFO, 10 sold at 130 → gain 300
- 1,000 − 600 − 5 → cash 395
