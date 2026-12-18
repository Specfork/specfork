---
specfork: 1
name: "@specfork/status-page"
summary: A public status page with components and their current state, incidents with timed updates, scheduled maintenance, uptime history, and email, text and webhook notifications for subscribers.
license: CC-BY-4.0
tags: [status-page, incidents, devops, communication, uptime]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/webhooks": "^0.3.0"
---

# Status page

When something breaks, customers want to know before they ask. A team publishes a page listing
its services (components) with their state, posts incidents with updates as they work on
them, announces maintenance ahead of time, and keeps a history people can look back on.
Subscribers get every update by email, text message or webhook.

Inspired by apps like Atlassian Statuspage and Instatus.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [page.md](specs/page.md) | PAGE | Page, components, groups, states, uptime history, custom domain, private pages |
| [incidents.md](specs/incidents.md) | INC | Incidents, updates, impact, templates, postmortems |
| [maintenance.md](specs/maintenance.md) | MNT | Scheduled maintenance, automatic start and end |
| [subscribers.md](specs/subscribers.md) | SUBS | Email, text, webhook and feed subscriptions per component |

A page belongs to a team (`@specfork/teams`); its staff sign in with `@specfork/auth`.
Component states can also be set by monitors through the API.
