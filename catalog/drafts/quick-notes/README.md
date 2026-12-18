---
specfork: 1
name: "@specfork/quick-notes"
summary: Jot down short notes and checklists as cards, with colours, labels, pins, images, time and place reminders, sharing with others, an archive, trash and instant search.
license: CC-BY-4.0
tags: [notes, checklists, reminders, personal, productivity]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Quick notes

The fastest way to get something down: a short note or a checklist, shown as a card in a grid.
Cards get a colour, labels and a pin; a reminder brings one back at a time or a place. Notes
are shared with family or friends and edited together, and anything finished goes to the
archive. Search finds a note as you type.

Inspired by apps like Google Keep and Apple Notes.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [notes.md](specs/notes.md) | NOTE | Notes and checklists, images, drawings, offline edits |
| [organize.md](specs/organize.md) | ORG | Grid, pins, colours, labels, archive, trash, search |
| [reminders.md](specs/reminders.md) | REM | Time and place reminders, repeats |
| [sharing.md](specs/sharing.md) | SHR | Sharing with people, live edits, copies |

People sign in with `@specfork/auth`; notes are private to their owner unless shared.
