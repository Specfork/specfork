---
specfork: 1
name: "@specfork/slide-deck"
summary: Build presentations from slides with layouts and themes, text, images, shapes and charts, edit them together, present with speaker notes and a presenter view, and share or export them.
license: CC-BY-4.0
tags: [presentations, slides, office, collaboration]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Slide deck

Teams make presentations in the browser. A deck has a theme with layouts, colors and fonts;
slides hold text, images, shapes, tables and charts. Several people edit and comment at once.
The presenter shows slides full screen with notes and a timer on their own screen, and the
deck is shared by link or exported to the usual formats.

Inspired by apps like Google Slides, Microsoft PowerPoint and Pitch.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [slides.md](specs/slides.md) | SLD | Decks, themes, layouts, slides, elements, transitions and animations |
| [present.md](specs/present.md) | PRES | Present mode, presenter view, notes, remote audience |
| [collaborate.md](specs/collaborate.md) | COL | Co-editing, comments, sharing, versions, import and export |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
