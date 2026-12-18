---
specfork: 1
name: "@specfork/collaborative-docs"
summary: Rich-text documents edited together in real time, with comments, suggestion mode, version history, sharing by people or link, offline editing, and import and export of common document formats.
license: CC-BY-4.0
tags: [documents, word-processing, collaboration, real-time, office]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Collaborative docs

A word processor in the browser that several people type in at once. Documents have headings,
lists, tables, images and page layout for printing. Reviewers comment and suggest changes that
the author accepts or rejects, every change is kept in the history, and documents are shared
with people or by link and exported to the usual formats.

Inspired by apps like Google Docs and Word for the web.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [editor.md](specs/editor.md) | EDIT | Text formatting, styles, lists, tables, images, page setup, find and replace |
| [collaboration.md](specs/collaboration.md) | COLLAB | Real-time co-editing, presence, offline edits |
| [review.md](specs/review.md) | REV | Comments, mentions, suggestion mode, version history |
| [sharing.md](specs/sharing.md) | SHARE | Access roles, link sharing, folders, import and export |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
