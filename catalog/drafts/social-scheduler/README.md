---
specfork: 1
name: "@specfork/social-scheduler"
summary: Plan and publish posts to several social media accounts from one place, with a content calendar, posting queues with time slots, approvals, and stats per post and account.
license: CC-BY-4.0
tags: [social-media, marketing, scheduling, content-calendar]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Social scheduler

A team connects its social media accounts and writes posts once, adjusting them per network.
Posts are scheduled at a time or dropped into a queue that fills preset time slots. A calendar
shows what goes out when, drafts can need approval, the app publishes on time, and stats show
how each post did.

Inspired by apps like Hootsuite and Buffer.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [channels.md](specs/channels.md) | CHAN | Connected accounts, network rules, reconnecting |
| [posts.md](specs/posts.md) | POST | Composer, media, queue and slots, calendar, publishing |
| [approvals.md](specs/approvals.md) | APR | Drafts, review, comments, roles |
| [stats.md](specs/stats.md) | STAT | Post and account stats, best times, reports |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
