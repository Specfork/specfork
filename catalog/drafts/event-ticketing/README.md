---
specfork: 1
name: "@specfork/event-ticketing"
summary: Publish event pages, sell ticket types with quotas, sale windows and promo codes, issue e-tickets with QR codes, and check people in at the door with a phone, plus attendee lists and payouts.
license: CC-BY-4.0
tags: [events, tickets, checkout, check-in, organizers]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Event ticketing

Organizers put an event online (a concert, a meetup, a conference) with a page, ticket types
and prices. Attendees buy without an account and get e-tickets with QR codes by email. At the
door, staff scan tickets with a phone, even offline. Organizers see sales and attendees as
they come in.

Inspired by apps like Eventbrite.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [events.md](specs/events.md) | EVT | Event pages, dates and sessions, venues, online events, publishing |
| [tickets.md](specs/tickets.md) | TIX | Ticket types, capacity, sale windows, promo codes, attendee questions |
| [orders.md](specs/orders.md) | ORD | Checkout, e-tickets, transfers, refunds, attendee list |
| [checkin.md](specs/checkin.md) | CHK | Scanning, offline check-in, gates, live counts |

Organizers are teams (`@specfork/teams`) signing in with `@specfork/auth`; payments go through `@specfork/payments`.
