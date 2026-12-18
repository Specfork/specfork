# Booking

**Status:** Draft · **Prefix:** BOOK

## Purpose

Offer only times the kitchen and tables can handle, and confirm them instantly.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Shift | restaurant, name, weekdays, start, last_seating, slot_min, max_covers_per_slot | ids, text, set, time, time, int, int | yes | slot 15 or 30 min |
| Reservation | id, restaurant, guest, party_size, time, duration_min, table, status, notes, deposit, source | ids, id, int, time, int, ids, enum, text, id, enum | yes | status: booked, confirmed, seated, finished, cancelled, no_show |
| DepositRule | restaurant, from_party_size, days, amount_per_guest, refundable_until_hours | ids, int, set, Money, int | no | — |
| Closure | restaurant, date, shifts | ids, date, ids | no | holidays, private events |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BOOK-1 | Times offered for a party size are slots within a shift where a table or allowed table combination fits for the whole duration and the slot's cover limit isn't passed. | given only a 2-seat table free at 19:00, when 4 guests search, then 19:00 isn't offered |
| BOOK-2 | Duration defaults by party size (2: 90 min, 3–4: 105 min, 5+: 120 min) and can be changed per shift. | given a party of 4, when booked, then the table is held 105 minutes |
| BOOK-3 | Guests book with name, phone, email and notes; a confirmation goes by email and text with a link to change or cancel. | given a booking, when made, then the guest gets a confirmation with a manage link |
| BOOK-4 | Where a deposit rule applies, the deposit is taken at booking through `@specfork/payments`; it is refunded on cancellation before the limit and kept for later cancellations and no-shows. | given a deposit of 20 per guest for 6, when cancelled 2 days ahead with a 24 h limit, then 120 is refunded |
| BOOK-5 | Guests change time or party size through the manage link if a slot is available; otherwise they keep the old booking. | given no table for 6 at the new time, when changing, then the booking stays as it was |
| BOOK-6 | Reminders are sent 24 hours before, asking to confirm; confirmed bookings show as such to staff. | given a confirmation tapped, when staff look, then the booking is confirmed |
| BOOK-7 | Closures block online booking on their dates and shifts. | given a closure on 24 December, when guests search that date, then no times are offered |
| BOOK-8 | A booking widget embeds in the restaurant's website. | given the widget on a page, when used, then bookings are made the same way |

## Examples

- 4 guests, only a 2-seat table → not offered
- party of 4 → 105 minutes
- 6 × 20 deposit cancelled in time → 120 refunded
- closure → no times
