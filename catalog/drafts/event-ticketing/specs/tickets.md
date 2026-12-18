# Tickets

**Status:** Draft · **Prefix:** TIX

## Purpose

Offer the right tickets at the right prices and never sell more than the room holds.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| TicketType | id, event, name, price, quantity, sold, sales_start, sales_end, min_per_order, max_per_order, hidden | ids, text, Money, int, int, time, time, int, int, bool | yes | price 0 = free; max per order ≤ 50 |
| Capacity | session, total | ids, int | yes | shared by all ticket types of the session |
| PromoCode | event, code, kind, value, ticket_types, uses_limit, used, starts, ends | ids, text, enum, number, ids, int, int, time, time | no | kind: percent, fixed, reveal_hidden |
| Question | event, label, type, required, per | ids, text, enum, bool, enum | no | per: order, attendee |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TIX-1 | A ticket type is on sale between its sales start and end and while both its quantity and the session capacity have room; otherwise it shows "sold out" or "on sale from …". | given capacity 100 with 100 sold across types, when a type with quantity left is viewed, then it shows sold out |
| TIX-2 | Tickets are held for 15 minutes while the buyer checks out; unpaid holds are released. | given 2 tickets held, when 15 minutes pass unpaid, then they return to sale |
| TIX-3 | Two buyers can never take the last ticket at once: holds are taken atomically and the second buyer sees sold out. | given 1 ticket left and two simultaneous holds, when processed, then one succeeds and one gets sold out |
| TIX-4 | Promo codes lower prices on chosen ticket types within their dates and limits, or reveal hidden ticket types. | given code CREW revealing hidden type "Crew", when applied, then Crew tickets appear |
| TIX-5 | Order and attendee questions (name, email, dietary needs, t-shirt size) are asked at checkout per order or per ticket. | given per-attendee name for 3 tickets, when checking out, then 3 names are asked |
| TIX-6 | Fees are shown before payment, either added to the price or absorbed by the organizer. | given fees passed on, when checking out, then the fee is a separate line |
| TIX-7 | A waitlist opens when sold out; released tickets are offered to the waitlist in order for 24 hours each. | given a refund on a sold-out event, when processed, then the first on the waitlist gets an offer |

## Examples

- capacity reached → sold out
- 15 min unpaid → released
- last ticket, two buyers → one wins
- CREW code → hidden type shown
