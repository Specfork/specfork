# Guests

**Status:** Draft · **Prefix:** GST

## Purpose

Treat walk-ins and regulars well, and keep no-shows down.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| WaitlistEntry | restaurant, name, phone, party_size, added_at, quoted_min, status | ids, text, text, int, time, int, enum | yes | status: waiting, notified, seated, left |
| Guest | id, restaurant, name, phone, email, tags, notes, visits, no_shows, marketing_ok | ids, text, text, email, list, text, int, int, bool | yes | tags set by staff, for example VIP, allergy, regular |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| GST-1 | Walk-ins are added to the waitlist with a quoted wait; a text tells them when their table is ready, with a link to see their place in line. | given a waitlisted guest, when the host taps notify, then the guest gets a text |
| GST-2 | Guests notified and not seated within 10 minutes are flagged for the host. | given notified 12 minutes ago, when the list shows, then the guest is flagged |
| GST-3 | Guest profiles are matched by phone or email across bookings and show visit count, notes and tags (allergies, preferences) on every booking. | given an allergy note on a guest, when they book again, then the booking shows it |
| GST-4 | Reservations not seated 15 minutes after their time can be marked no-show, which counts on the guest's profile and keeps any deposit. | given a no-show marked, when saved, then the guest's no-show count is 1 |
| GST-5 | Guests with 2 or more no-shows need a deposit for future bookings, if the restaurant turns that on. | given 2 no-shows, when the guest books, then a deposit is required |
| GST-6 | After the visit, guests can get a thank-you message with a feedback link, if they agreed to messages. | given marketing_ok and a finished booking, when the next morning comes, then a thank-you is sent |
| GST-7 | Reports show covers per shift, no-show rate, average table time and sources of bookings. | given 4 no-shows in 100 bookings, when reported, then the no-show rate is 4 % |

## Examples

- notify → text sent
- notified 12 minutes ago → flagged
- allergy note → on every booking
- 4 of 100 → 4 %
