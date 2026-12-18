---
specfork: 1
name: "@specfork/community-forum"
summary: A member community with spaces for posts and discussions, comments and reactions, events, a member directory, levels for active members, moderation, and free or paid access.
license: CC-BY-4.0
tags: [community, forum, creators, membership, events]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/payments": "^0.1.0"
  "@specfork/notifications": "^0.1.0"
---

# Community forum

A creator, brand or course runs its own community. Members post in topic spaces, comment and
react, join live events, and find each other in a directory. Active members level up, and
the most useful posts rise. Access can be free, by invitation, or paid, and hosts moderate
with simple tools.

Inspired by apps like Circle and Skool.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [spaces.md](specs/spaces.md) | SPC | Spaces, posts, comments, reactions, feed, pinned posts |
| [members.md](specs/members.md) | MEM | Joining, paid access, profiles, directory, levels, roles, moderation |
| [events.md](specs/events.md) | EVT | Events, RSVPs, reminders, calendar |

Members sign in with `@specfork/auth`; paid access uses `@specfork/payments`.
