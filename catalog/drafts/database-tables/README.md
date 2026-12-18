---
specfork: 1
name: "@specfork/database-tables"
summary: Spreadsheet-like databases with typed fields, links between tables, lookups, rollups and formulas, grid, kanban, calendar, gallery and form views, CSV import and a REST API.
license: CC-BY-4.0
tags: [saas, database, no-code]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/webhooks": "^0.3.0"
---

# Database tables

A team builds small databases without writing code. A base holds tables; each table has
typed fields and records edited like a spreadsheet. Records link to records in other tables,
and lookups, rollups and formulas compute values from them. Views show the same records as a
grid, kanban board, calendar, gallery or a public form, and an API and webhooks let other
tools read and write the data.

Inspired by apps like Airtable and Smartsheet.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [tables.md](specs/tables.md) | TBL | Bases, tables, field types, primary field, type conversion |
| [records.md](specs/records.md) | REC | Records, validation, links, lookups, rollups, comments, history, CSV |
| [views.md](specs/views.md) | VIEW | View types, filters, sorts, grouping, forms, shared views |
| [formulas.md](specs/formulas.md) | FX | Formula language, functions, errors, recalculation |
| [api.md](specs/api.md) | API | REST API, limits, events |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
