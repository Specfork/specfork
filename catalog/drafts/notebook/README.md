---
specfork: 1
name: "@specfork/notebook"
summary: Notebooks of rich notes with attachments, tags and to-dos, a web clipper, search that reads text inside images and PDFs, sharing, and offline sync across devices.
license: CC-BY-4.0
tags: [notes, notebooks, web-clipper, ocr, productivity]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Notebook

A place to keep everything: typed notes, scanned documents, photos of whiteboards, saved web
pages and PDFs. Notes live in notebooks and carry tags; a browser clipper saves pages as clean
notes; search looks inside images and attachments too. Notes work offline and sync across
devices, and notebooks can be shared.

Inspired by apps like Evernote and Microsoft OneNote.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [notes.md](specs/notes.md) | NOTE | Rich notes, attachments, to-dos, templates, note links |
| [organize.md](specs/organize.md) | ORG | Notebooks, stacks, tags, shortcuts, sharing, trash |
| [capture.md](specs/capture.md) | CAP | Web clipper, email in, document scanning |
| [search.md](specs/search.md) | SRCH | Search syntax, text in images and PDFs, saved searches |
| [sync.md](specs/sync.md) | SYNC | Offline use, sync, conflicts, export |

People sign in with `@specfork/auth`.
