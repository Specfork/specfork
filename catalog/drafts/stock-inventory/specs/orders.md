# Orders

**Status:** Draft · **Prefix:** ORD

## Purpose

Buy before running out, sell from what is there, and know what the stock is worth.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Supplier | id, team, name, email, lead_time_days, currency | ids, text, email, int, text | yes | — |
| PurchaseOrder | id, supplier, number, lines, status, expected_on | ids, id, text, list of {item, qty, unit_cost, received}, enum, date | yes | status: draft, sent, partial, received, cancelled |
| SalesOrder | id, customer, number, lines, status, location | ids, text, text, list, enum, id | yes | status: draft, confirmed, picked, shipped, cancelled |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ORD-1 | When available stock of an item falls to or below its reorder point, the team is notified and a draft purchase order line with reorder_qty is suggested for its supplier. | given reorder point 10 and stock falling to 9, when it happens, then a notification and a draft line appear |
| ORD-2 | Purchase orders are emailed to suppliers as PDF; receiving all or part creates receipt moves and updates the status. | given 50 ordered and 30 received, when saved, then on hand grows by 30 and the order is partial |
| ORD-3 | Confirming a sales order reserves its stock; shipping it creates sale moves and releases the reservation. | given a confirmed order of 4, when the item is viewed, then 4 are reserved |
| ORD-4 | Reports show stock on hand and value per location, slow movers (no move in 90 days), and moves over a range, exportable as CSV. | given an item without moves for 100 days, when slow movers run, then it is listed |
| ORD-5 | Stock levels and moves are available through an API and webhooks so shops and accounting tools stay in sync. | given a sale move, when created, then a `stock.changed` event is sent |
| ORD-6 | Cancelling a sales order releases its reservations; cancelling a purchase order with nothing received closes it. | given a confirmed order cancelled, when saved, then the reserved 4 are released |

## Examples

- stock 9 at reorder point 10 → alert + draft line
- 30 of 50 received → partial, +30
- confirmed order of 4 → 4 reserved
- no move in 100 days → slow mover
