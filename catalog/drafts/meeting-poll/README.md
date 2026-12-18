---
specfork: 1
name: "@specfork/meeting-poll"
summary: Propose several dates and times for a meeting; invitees vote yes, if need be or no without an account, see the best options, and the organizer picks the final time and sends calendar invites.
license: CC-BY-4.0
tags: [scheduling, polls, meetings, calendar, collaboration]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Meeting poll

Finding a time that suits a group: the organizer offers a few options, shares one link, and
everyone marks which options work for them. The grid shows the best options at a glance; the
organizer closes the poll, picks the time, and everyone gets the final date in their calendar.
Unlike `@specfork/scheduling`, nobody publishes their availability; people vote on the options
given.

Inspired by apps like Doodle and When2meet.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [polls.md](specs/polls.md) | POLL | Creating polls, options, time zones, settings, sharing |
| [votes.md](specs/votes.md) | VOTE | Voting without an account, editing votes, comments, results grid |
| [decision.md](specs/decision.md) | DEC | Closing, final option, invites, reminders, deletion |

Organizers sign in with `@specfork/auth` (or verify an email); participants need only the link.
