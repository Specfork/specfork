---
specfork: 1
name: "@specfork/shared-calendar"
summary: Personal and shared calendars with events, recurrence and time zones, invitations and replies, free and busy lookup, reminders, and standard calendar feeds and sync for other apps.
license: CC-BY-4.0
tags: [calendar, scheduling, events, collaboration, caldav]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Shared calendar

Everyone has calendars of their own and can share them or see the team's. Events repeat on
rules, cross time zones correctly, and invite other people, who reply yes, maybe or no from
the email or the app. Free and busy times help pick a slot, reminders arrive before events,
and phones and desktop apps sync through the standard calendar protocols. Booking pages for
outsiders are `@specfork/scheduling`.

Inspired by apps like Google Calendar and Outlook Calendar.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [calendars.md](specs/calendars.md) | CAL | Calendars, sharing and roles, subscriptions, views, sync |
| [events.md](specs/events.md) | EVT | Events, all-day and timed, time zones, recurrence and exceptions |
| [invitations.md](specs/invitations.md) | INV | Guests, replies, updates, free and busy, rooms |
| [reminders.md](specs/reminders.md) | REM | Reminders, daily agenda, notification channels |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
