---
specfork: 1
name: "@specfork/class-booking"
summary: Studios and gyms publish a class timetable; members book places with class packs or memberships, join waitlists, cancel within the rules, and check in at the front desk.
license: CC-BY-4.0
tags: [fitness, booking, studios, memberships, classes]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
---

# Class booking

Yoga studios, gyms and dance schools run group classes. They publish a timetable of classes
with instructors, rooms and places. Members buy a class pack or membership and book places
from their phone; full classes have a waitlist that moves up on its own. Cancellation rules
and late fees protect the studio, and the front desk checks people in. One-to-one
appointments are `@specfork/scheduling`.

Inspired by apps like Mindbody and Glofox.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [timetable.md](specs/timetable.md) | TT | Class types, sessions, instructors, rooms, capacity, substitutions |
| [bookings.md](specs/bookings.md) | BOOK | Booking, waitlist, cancellations, late fees, no-shows, check-in |
| [passes.md](specs/passes.md) | PASS | Class packs, memberships, intro offers, credits, payments, reports |

A studio is a team (`@specfork/teams`); members sign in with `@specfork/auth`; money goes through `@specfork/payments`.
