---
specfork: 1
name: "@specfork/trip-planner"
summary: Plan trips with dates and a day-by-day itinerary on a map, forward booking emails to fill it in, share and edit with travel companions, keep a trip budget, and use it all offline.
license: CC-BY-4.0
tags: [travel, trips, itinerary, maps, planning]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Trip planner

Travellers put a whole trip in one place. Flights, trains, hotels and reservations come in by
forwarding the confirmation emails; places to see are added to days and shown on a map with
travel times between them. Companions plan together, a shared budget tracks spending, and the
itinerary works offline on the road.

Inspired by apps like TripIt and Wanderlog.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [itinerary.md](specs/itinerary.md) | ITIN | Trips, days, places, notes, map, route times, offline |
| [bookings.md](specs/bookings.md) | BOOK | Forwarded emails, booking types, time zones, change alerts, calendar |
| [together.md](specs/together.md) | TOG | Companions, editing together, budget and expenses, sharing |

Travellers sign in with `@specfork/auth`.
