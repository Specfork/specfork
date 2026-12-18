---
specfork: 1
name: "@specfork/restaurant-reservations"
summary: Let guests book a table online by party size and time, manage the floor plan and seating during service, run a waitlist for walk-ins, take deposits against no-shows, and remember guest preferences.
license: CC-BY-4.0
tags: [restaurants, reservations, hospitality, booking, waitlist]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
---

# Restaurant reservations

A restaurant takes bookings on its website at times it can really serve. The host stand sees
the night on a floor plan, seats guests, combines tables for big parties, and adds walk-ins to
a waitlist that texts them when a table is ready. Deposits for busy nights cut no-shows, and
guest notes remember allergies and favourite tables.

Inspired by apps like OpenTable and Resy.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [booking.md](specs/booking.md) | BOOK | Opening hours, availability, online booking, deposits, changes and cancellations |
| [floor.md](specs/floor.md) | FLR | Tables, floor plan, seating, table status, turn times |
| [guests.md](specs/guests.md) | GST | Waitlist, guest profiles, messages, no-shows, reports |

The restaurant's staff are a team (`@specfork/teams`); deposits go through `@specfork/payments`; guests book without an account.
