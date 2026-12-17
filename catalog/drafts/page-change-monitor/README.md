---
specfork: 1
name: "@specfork/page-change-monitor"
summary: Watch web pages, or just a chosen part of them, for changes on a schedule, compare text or screenshots, ignore noise, and send an alert showing exactly what changed.
license: CC-BY-4.0
tags: [monitoring, web, alerts, change-detection, automation]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Page change monitor

People watch pages that matter to them (a price, a job board, a government notice, a
competitor's pricing page) without checking by hand. They pick the page and optionally the
part of it, choose how often to check, and get an alert with the difference highlighted when
it changes. Each watch keeps a history of versions.

Inspired by apps like Visualping and Distill.io.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [watches.md](specs/watches.md) | WATCH | Pages, parts of pages, schedules, rendering, steps before checking |
| [changes.md](specs/changes.md) | DIFF | Text and visual comparison, noise filters, conditions, history |
| [alerts.md](specs/alerts.md) | ALRT | Alert channels, content of alerts, pausing, errors |

People sign in with `@specfork/auth`.
