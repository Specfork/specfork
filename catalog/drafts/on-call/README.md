---
specfork: 1
name: "@specfork/on-call"
summary: On-call schedules with rotations and overrides, escalation policies, alerts from monitoring tools with deduplication, acknowledging by phone, and incident timelines with responders and status updates.
license: CC-BY-4.0
tags: [devops, on-call, incidents, alerting, sre]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# On-call

When a monitor fires at 3 a.m., the right engineer must be woken, and someone else if they
don't answer. Teams define who is on call when, through rotations and overrides; escalation
policies say who is paged next and after how long. Alerts from monitoring tools come in,
duplicates are merged, and the responder acknowledges from their phone. Serious alerts become
incidents with a timeline, responders and updates.

Inspired by apps like PagerDuty and Opsgenie.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [schedules.md](specs/schedules.md) | SCH | Rotations, layers, handoffs, overrides, time zones |
| [escalation.md](specs/escalation.md) | ESC | Escalation policies, notification rules per person, contact methods |
| [alerts.md](specs/alerts.md) | ALRT | Integrations, deduplication, acknowledge, resolve, maintenance windows |
| [incidents.md](specs/incidents.md) | INC | Incidents, severity, responders, timeline, updates, reviews |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
