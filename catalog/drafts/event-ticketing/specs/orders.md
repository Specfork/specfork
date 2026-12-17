# Orders

**Status:** Draft · **Prefix:** ORD

## Purpose

Take the order, deliver the tickets, and handle changes and refunds.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Order | id, event, buyer_name, buyer_email, items, total, status, payment, answers, created_at | ids, text, email, list, Money, enum, id, map, time | yes | status: pending, paid, refunded, partly_refunded, cancelled |
| Ticket | id, order, type, session, attendee_name, attendee_email, code, status | ids, text, email, text, enum | yes | code ≥ 128 random bits; status: valid, checked_in, void |
| RefundPolicy | event, kind, until | ids, enum, time | yes | kind: none, until_date, always |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ORD-1 | Paid orders (`@specfork/payments:PAY-4`) issue one ticket per seat and email the buyer an order confirmation with each ticket as a QR code and PDF. | given 3 tickets paid, when the payment is confirmed, then one email holds 3 QR tickets |
| ORD-2 | Free orders skip payment and issue tickets at once. | given a free ticket, when ordered, then the ticket is emailed without payment |
| ORD-3 | Buyers see their order on a page linked from the email, where they can resend tickets and change attendee names until the event starts. | given an attendee name changed, when saved, then a new ticket PDF is sent |
| ORD-4 | Buyers request refunds within the policy; organizers refund all or some tickets; refunded tickets are voided and return to sale. | given 1 of 2 tickets refunded, when done, then that ticket is void and one seat returns |
| ORD-5 | The attendee list shows every ticket with name, type, answers and check-in status, filterable and exportable as CSV. | given 200 tickets, when exported, then the CSV has 200 rows |
| ORD-6 | Organizers email all attendees or those of a ticket type from the app. | given a message to VIP holders, when sent, then only VIP holders get it |
| ORD-7 | Sales stats show tickets sold and revenue per type over time, and payouts after fees. | given 10 tickets at 20 with 1 fee each passed on, when shown, then revenue is 200 |
| ORD-8 | Order events (created, refunded) and check-ins go out as webhook events. | given a paid order, when confirmed, then `order.paid` is delivered |

## Examples

- 3 paid → 3 QR tickets in one email
- free → issued at once
- 1 of 2 refunded → one void, one seat back
- 200 tickets → 200-row CSV
