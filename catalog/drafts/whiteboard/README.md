---
specfork: 1
name: "@specfork/whiteboard"
summary: Endless shared canvas with sticky notes, shapes, connectors, frames, images and pen, live cursors, comments, voting, templates, history and export.
license: CC-BY-4.0
tags: [saas, whiteboard, collaboration]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Whiteboard

A team brainstorms and maps ideas on boards: an endless canvas where everyone adds sticky
notes, shapes joined by connectors, text, images and pen strokes, groups them in frames, and
sees each other's cursors live. Comments and votes help decide; templates give a head start,
history allows rolling back, and boards or frames export as images or PDF.

Inspired by apps like Miro and FigJam.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [boards.md](specs/boards.md) | BRD | Boards, sharing, templates, trash, export |
| [objects.md](specs/objects.md) | OBJ | Object types, geometry, connectors, frames, groups, locking, layering |
| [collaboration.md](specs/collaboration.md) | COL | Live editing, cursors, comments, voting, timer, history |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`. Coordinates
are canvas units; 1 unit = 1 screen pixel at 100% zoom.
