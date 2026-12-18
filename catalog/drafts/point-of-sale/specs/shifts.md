# Shifts

**Status:** Draft · **Prefix:** SHIFT

## Purpose

Know who sold what, and make sure the cash adds up at the end of the day.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| StaffPin | team, user, pin_hash, role | ids, hash, enum | yes | 4–6 digits; role: cashier, manager, owner |
| Drawer | location, register, opened_by, opening_float, opened_at, closed_by, counted, expected, difference, closed_at | ids, id, id, Money, time, id, Money, Money, Money, time | yes | — |
| CashMovement | drawer, kind, amount, reason, by | ids, enum, Money, text, id | no | kind: pay_in, pay_out |
| DailyReport | location, date, gross, discounts, refunds, net, tax, by_tender, by_category, by_staff | ids, date, Money × 6, maps of Money | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHIFT-1 | Staff switch on the register with their PIN; every sale, refund and discount records who did it. | given Ana signed in by PIN, when she sells, then the sale shows Ana |
| SHIFT-2 | A drawer opens with a counted float; expected cash = float + cash sales − cash refunds + pay-ins − pay-outs. | given float 100, cash sales 250 and a pay-out of 20, when expected is computed, then it is 330 |
| SHIFT-3 | Closing the drawer asks for the counted cash and records the difference; differences over a set amount notify the owner. | given expected 330 and counted 320 with a 5 threshold, when closed, then the owner is notified |
| SHIFT-4 | The end-of-day report shows gross sales, discounts, refunds, net, tax, and totals per tender, category, item and staff member. | given a day's sales, when the report runs, then the tender totals add up to net plus tax |
| SHIFT-5 | Items with stock tracking lose stock on sale and gain it on restocked refunds; low stock warns the manager. | given stock 3 and a low-stock level of 3, when 1 is sold, then the manager is warned |
| SHIFT-6 | Reports export as CSV and are emailed to the owner each night if chosen. | given nightly email on, when the day closes, then the owner gets the report |

## Examples

- 100 + 250 − 20 → expected 330
- counted 320, threshold 5 → owner notified
- stock 3, 1 sold → low-stock warning
- nightly email → report sent
