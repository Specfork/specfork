---
specfork: 1
name: "@specfork/design-canvas"
summary: Collaborative vector design files with pages, frames and layers, auto layout, reusable components with variants, shared libraries, clickable prototypes, comments and live co-editing.
license: CC-BY-4.0
tags: [design, ui-design, vector, prototyping, collaboration]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Design canvas

Designers draw interfaces in a shared file: pages hold frames, frames hold shapes, text and
images in a layer tree. Auto layout stacks children and resizes with content; components
make parts reusable, with variants and overrides, and libraries share them across files.
Frames link into prototypes to click through, and everyone edits and comments at once.

Inspired by apps like Figma.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [files.md](specs/files.md) | DOC | Files, pages, layers, shapes, text, export, version history |
| [layout.md](specs/layout.md) | LAY | Constraints, auto layout, grids |
| [components.md](specs/components.md) | CMP | Components, instances, overrides, variants, libraries, styles |
| [prototypes.md](specs/prototypes.md) | PROTO | Links between frames, triggers, transitions, presenting |
| [collaboration.md](specs/collaboration.md) | COL | Live co-editing, cursors, comments, sharing |

A file belongs to a team project (`@specfork/teams`); people sign in with `@specfork/auth`.
All coordinates are in canvas pixels, origin top left.
