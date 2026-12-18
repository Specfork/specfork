---
specfork: 1
name: "@specfork/bi-dashboards"
summary: Connect SQL databases, ask questions with a point-and-click query builder or SQL, turn results into charts, arrange them on dashboards with filters, and share or email them on a schedule.
license: CC-BY-4.0
tags: [analytics, business-intelligence, dashboards, sql, reporting]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# BI dashboards

A team connects its databases read-only. Anyone can ask a question by picking a table, filters,
groupings and measures, or write SQL; the answer shows as a table or chart and can be saved.
Saved questions go onto dashboards with shared filters, and dashboards are shared, embedded,
or emailed on a schedule, with alerts when a number crosses a line.

Inspired by apps like Tableau, Power BI and Looker.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [sources.md](specs/sources.md) | SRC | Database connections, schema sync, field metadata, data access |
| [questions.md](specs/questions.md) | QRY | Query builder, SQL editor, parameters, caching, limits |
| [charts.md](specs/charts.md) | VIZ | Chart types, axes and series, formatting, drill-through |
| [dashboards.md](specs/dashboards.md) | DASH | Layout, dashboard filters, collections, sharing, embedding |
| [delivery.md](specs/delivery.md) | DLV | Scheduled emails, alerts on results |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
