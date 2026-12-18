# Bookings

**Status:** Draft · **Prefix:** BOOK

## Purpose

Fill classes fairly and keep empty places to a minimum.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Booking | session, member, pass, status, booked_at, cancelled_at, checked_in_at | ids, id, id, enum, time, time, time | yes | status: booked, waitlisted, cancelled, late_cancelled, no_show, attended |
| Policy | studio, booking_opens_days, cancel_until_hours, late_fee, no_show_fee, waitlist_auto_until_hours | ids, int, int, Money, Money, int | yes | defaults 14, 12, 0, 0, 2 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BOOK-1 | Members book a session up to booking_opens_days ahead if they hold a valid pass with credit; booking uses one credit. | given a 10-class pack with 3 left, when a session is booked, then 2 are left |
| BOOK-2 | A member can't book two overlapping sessions or the same session twice. | given Ana booked at 18:00, when she books another 18:00 session, then it is refused |
| BOOK-3 | Full sessions offer the waitlist; when a place frees up more than waitlist_auto_until_hours before start, the first waitlisted member is booked and notified. | given a cancellation 5 hours before, when the place frees, then the first on the waitlist is booked |
| BOOK-4 | Inside the last waitlist_auto_until_hours, freed places are offered to all waitlisted members at once; the first to accept gets it. | given a cancellation 1 hour before, when the place frees, then all waitlisted members are offered it |
| BOOK-5 | Cancelling before cancel_until_hours returns the credit; later counts as a late cancel, keeps the credit used and charges any late fee. | given cancel 6 hours before with a 12-hour limit, when cancelled, then the credit is lost |
| BOOK-6 | The front desk checks members in by name or by scanning the member's code; members not checked in by the end are marked no-show and charged any no-show fee. | given Ben not checked in, when the class ends, then he is a no-show |
| BOOK-7 | Members get a reminder 2 hours before their class. | given a class at 18:00, when 16:00 comes, then the member is reminded |

## Examples

- pack 3 left → 2 after booking
- cancellation 5 h before → first waitlisted booked
- cancellation 1 h before → offered to all
- cancel 6 h before, limit 12 → credit lost
