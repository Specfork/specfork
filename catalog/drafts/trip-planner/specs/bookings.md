# Bookings

**Status:** Draft · **Prefix:** BOOK

## Purpose

Turn confirmation emails into a tidy itinerary, with times right in every time zone.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Booking | id, trip, kind, provider, confirmation, start, start_tz, end, end_tz, from, to, details, attachments | ids, enum, text, text, time, tz, time, tz, place, place, json, files | yes | kind: flight, train, bus, ferry, car, lodging, restaurant, activity |
| ForwardAddress | user, email | ids, email | yes | personal inbound address |
| Alert | booking, kind, message, at | ids, enum, text, time | no | kind: gate_change, delay, cancellation, check_in_open |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BOOK-1 | Forwarding a confirmation email to the user's address reads the booking (structured data in the email first, then text) and adds it to the trip whose dates cover it, or creates a trip. | given a hotel confirmation for dates inside a trip, when forwarded, then the stay appears on those days |
| BOOK-2 | Unreadable emails are kept in an inbox for the user to fill in by hand. | given an email without booking data, when received, then it waits in the inbox |
| BOOK-3 | Each booking keeps local times with their time zones: a flight leaving 10:00 in Lisbon and landing 14:00 in Berlin shows those local times and a 3-hour duration. | given that flight, when shown, then duration is 3 h |
| BOOK-4 | Lodging spans its nights on each day of the stay, with check-in and check-out on the first and last day. | given 3 nights from Monday, when shown, then check-in Monday and check-out Thursday |
| BOOK-5 | Flight status updates (delays, gate changes, cancellations) notify the traveller, where a flight status source is available. | given a 40-minute delay, when known, then the traveller is notified |
| BOOK-6 | Bookings keep their attachments (tickets, PDFs) available offline. | given a boarding pass PDF, when offline, then it opens |
| BOOK-7 | Trips publish a private calendar feed with all bookings and timed items. | given a feed subscribed, when a booking is added, then it shows in the calendar app |

## Examples

- hotel email → stay on its days
- Lisbon 10:00 → Berlin 14:00 → 3 h
- 3 nights from Monday → check-out Thursday
- 40-minute delay → notified
