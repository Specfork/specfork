---
specfork: 1
name: "@specfork/internal-tools"
summary: Build admin panels and internal apps by dragging tables, forms, charts and buttons onto a canvas and wiring them to database queries and APIs, with environments, releases, roles and an audit log.
license: CC-BY-4.0
tags: [low-code, internal-tools, admin-panel, developer-tools]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
---

# Internal tools

Developers and operations people build the screens their colleagues need (refund an order,
approve a user, edit a price) without writing a front end. They connect resources such as
databases and HTTP APIs, write queries, and bind components to the results with small
expressions. Apps are versioned and released, run against staging or production data, and
every action is logged.

Inspired by apps like Retool.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [resources.md](specs/resources.md) | RES | Database and API connections, environments, credentials |
| [queries.md](specs/queries.md) | QRY | Queries, triggers, transformers, expressions, events |
| [apps.md](specs/apps.md) | APP | Canvas, components, layout, state, pages |
| [governance.md](specs/governance.md) | GOV | Access, releases, audit log |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
