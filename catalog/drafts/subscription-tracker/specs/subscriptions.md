# Subscriptions

**Status:** Draft · **Prefix:** SUB

## Purpose

Record each recurring payment once and always know when it is due next.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Subscription | id, user, name, price, currency, cycle, every, start_date, next_date, category, payment_method, url, notes, status | ids, text, Money, text, enum, int, date, date, text, text, url, text, enum | yes | cycle: day, week, month, year; every 1–36; status: active, trial, paused, cancelled |
| Trial | subscription, ends_on, price_after | ids, date, Money | no | — |
| PriceChange | subscription, from_date, price | ids, date, Money | no | — |
| Category | user, name, color | ids, text, color | yes | defaults: entertainment, software, utilities, health, news, other |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SUB-1 | The next payment date is the first date on or after today that is start date plus a whole number of cycles. | given monthly from 31 January, when today is 10 March, then next is 31 March |
| SUB-2 | Monthly cycles starting on the 29th–31st fall on the last day of shorter months. | given monthly from 31 January, when February comes, then the date is 28 or 29 February |
| SUB-3 | A price change from a date applies from that payment on; earlier payments keep the old price. | given 9.99 raised to 11.99 from 1 May, when April's payment is listed, then it shows 9.99 |
| SUB-4 | A trial costs nothing until it ends; then it becomes active at price_after unless cancelled. | given a trial ending 1 June, when 1 June comes, then it is active at its price |
| SUB-5 | Cancelling sets an end date; no payments are counted after it. | given cancelled with end 15 May, when June is projected, then it isn't counted |
| SUB-6 | Common services can be picked from a list that fills name, URL, category and a link to the cancellation page. | given a picked service, when saved, then the cancel link is filled |
| SUB-7 | Subscriptions in other currencies are converted to the user's main currency at the current rate for totals. | given 10 USD at 0.9, when totals are shown in EUR, then it counts 9 EUR |

## Examples

- monthly from 31 Jan, today 10 March → 31 March
- price change from 1 May → April unchanged
- trial ends 1 June → active
- 10 USD at 0.9 → 9 EUR
