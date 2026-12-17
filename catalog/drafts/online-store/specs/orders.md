# Orders

**Status:** Draft · **Prefix:** ORD

## Purpose

Get paid orders to customers and handle what happens after.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Order | id, store, number, customer, email, lines, totals, currency, payment_status, fulfilment_status | ids, int, id, email, list, json, text, enum, enum | yes | number counts up from 1001; payment: paid, partly_refunded, refunded; fulfilment: unfulfilled, partial, fulfilled |
| Order | note, tags, cancelled_at, cancel_reason | text, list, time, enum | no | — |
| Fulfilment | order, location, lines, carrier, tracking_number, tracking_url, shipped_at | ids, list, text, text, url, time | yes | — |
| Return | order, lines, reason, status, label | ids, list, text, enum, file | no | status: requested, approved, received, closed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ORD-1 | A confirmed payment creates the order with the next number, commits stock, sends the customer a confirmation and notifies staff. | given the last order 1041, when an order is created, then it is 1042 and the customer is emailed |
| ORD-2 | Staff fulfil all or some lines from a location with a carrier and tracking number; the customer gets a shipping email with the tracking link. | given 2 of 3 lines fulfilled, when saved, then the order is partial and the customer gets tracking |
| ORD-3 | Refunds pick lines and quantities (and shipping), optionally restock them, and go through `@specfork/payments:PAY-8`; the order's payment status follows. | given 1 of 2 lines refunded with restock, when done, then stock grows by 1 and the order is partly_refunded |
| ORD-4 | Cancelling an unfulfilled order refunds it in full, restocks every line and emails the customer. | given an unfulfilled order cancelled, when done, then it is refunded and stock returns |
| ORD-5 | Customers request returns within the store's window (default 30 days after delivery) from their order page; staff approve, optionally attach a label, mark received, and refund. | given delivery 40 days ago and a 30-day window, when a return is asked, then it is refused |
| ORD-6 | Order list filters by payment, fulfilment, date, tag and search on number, email and name, and exports CSV. | given "unfulfilled" filter, when listed, then only unfulfilled orders show |
| ORD-7 | Every change on an order (payment, fulfilment, refund, note, email sent) is in its timeline with staff name and time. | given a refund, when the timeline loads, then it shows the refund and who made it |
| ORD-8 | Order events (created, paid, fulfilled, refunded, cancelled) are sent as webhook events. | given a fulfilment, when saved, then `order.fulfilled` is delivered |
| ORD-9 | Staff can create orders by hand (phone sales) and send the customer an invoice link to pay. | given a draft order, when the invoice is sent, then the customer gets a payment link |

## Examples

- order after 1041 → 1042
- 2 of 3 lines shipped → partial
- refund 1 line with restock → stock +1, partly_refunded
- return at day 40 of 30 → refused
