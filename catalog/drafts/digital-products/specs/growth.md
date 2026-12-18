# Growth

**Status:** Draft · **Prefix:** GRO

## Purpose

Help sellers sell more and see how they are doing.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Affiliate | id, seller, user, code, commission_percent, products | ids, id, text, 1–75, ids | no | — |
| Commission | affiliate, sale, amount, status | ids, Money, enum | yes | status: pending, payable, paid, void |
| Broadcast | seller, audience, subject, body, sent_at | ids, filter, text, text, time | no | audience: all buyers, product buyers |
| Payout | seller, amount, period, status | ids, Money, range, enum | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| GRO-1 | An affiliate link credits the affiliate with that visitor's purchases for 30 days, remembered in the visitor's browser and tied to their email at checkout; the affiliate earns their commission on those sales. | given 30 % on a 20 sale through Ana's link, when paid, then Ana earns 6 |
| GRO-2 | Commissions stay pending for 30 days (the refund window) and become payable after; refunds void them. | given a sale refunded on day 10, when processed, then the commission is void |
| GRO-3 | Sales stats show revenue, sales, page views and conversion per product over a range. | given 200 views and 10 sales, when shown, then conversion is 5 % |
| GRO-4 | Sellers email all buyers or buyers of a product; buyers who opted out of marketing are skipped. | given 2 of 50 buyers opted out, when sent, then 48 get it |
| GRO-5 | Payouts go to the seller every week for the net of sales minus fees, refunds and commissions. | given 100 sales, 10 fees, 5 refunds and 6 commissions, when the payout runs, then it is 79 |
| GRO-6 | Sales export as CSV with tax and country for bookkeeping. | given a month of 40 sales, when exported, then 40 rows are written |

## Examples

- 30 % of 20 → 6
- refund on day 10 → commission void
- 10 sales / 200 views → 5 %
- 100 − 10 − 5 − 6 → 79
