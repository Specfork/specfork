---
specfork: 1
name: "@specfork/error-tracking"
summary: Collect errors from web, mobile and server apps, group them into issues with readable stack traces, tie them to releases and users, and alert on new and returning problems until resolved.
license: CC-BY-4.0
tags: [developer-tools, errors, monitoring, debugging, observability]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Error tracking

Apps send every unhandled error (and handled ones they choose) with a stack trace and context.
Identical errors are grouped into one issue with counts, affected users and releases.
Developers see exactly where it happened, get alerted when something new appears or an old
issue comes back, assign it, and mark it resolved in a release.

Inspired by apps like Bugsnag and Rollbar.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [events.md](specs/events.md) | EVT | Ingest keys, event format, context, breadcrumbs, scrubbing, quotas |
| [issues.md](specs/issues.md) | ISS | Grouping, issue states, assignment, search, merging |
| [releases.md](specs/releases.md) | REL | Releases, symbol and source map files, resolved in release, regressions |
| [alerts.md](specs/alerts.md) | ALRT | Alert rules, spikes, notification routing, integrations |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
