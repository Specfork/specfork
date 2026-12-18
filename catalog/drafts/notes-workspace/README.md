---
specfork: 1
name: "@specfork/notes-workspace"
summary: Team workspace of nested pages built from blocks, with inline databases and views, templates, page sharing, live co-editing, comments and page history.
license: CC-BY-4.0
tags: [saas, notes, wiki, collaboration]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Notes workspace

A team keeps its notes, docs and lightweight databases in one workspace. Every page is a
tree of blocks (text, headings, lists, to-dos, toggles, images, embedded pages), pages nest
inside pages, and a page can be a database whose rows are pages with typed properties,
shown as a table, board, calendar, list or gallery. Pages are shared with members, guests or
a public link, edited by several people at once, commented on, and every change can be
rolled back from the page history.

Inspired by apps like Notion and Coda.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [pages.md](specs/pages.md) | PAGE | Page tree, fields, move, duplicate, templates, favorites, trash |
| [blocks.md](specs/blocks.md) | BLK | Block types, rich text, nesting, reorder, convert, Markdown export |
| [databases.md](specs/databases.md) | DB | Properties, rows as pages, views, filters, sorts, grouping |
| [sharing.md](specs/sharing.md) | SHR | Workspace roles, page access, guests, public links |
| [collaboration.md](specs/collaboration.md) | COL | Live co-editing, presence, comments, mentions, page history |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`. All times are
stored in UTC.
