---
specfork: 1
name: "@specfork/linked-notes"
summary: Local-first Markdown notes in a folder on disk, linked with wiki links, with backlinks, tags, daily notes and templates, a graph view, full-text search and optional encrypted sync.
license: CC-BY-4.0
tags: [notes, knowledge-base, markdown, local-first, personal]
requires:
  "@specfork/auth": "^0.3.0"
---

# Linked notes

A personal knowledge base kept as plain Markdown files in a folder (a vault) the user owns.
Notes link to each other with `[[wiki links]]`; every note shows what links to it, tags and
properties group notes, and a daily note collects the day's thoughts. A graph draws the links,
search finds anything, and an optional end-to-end encrypted sync keeps devices in step.

Inspired by apps like Obsidian and Roam Research.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [vault.md](specs/vault.md) | VLT | Vault folder, notes as files, properties, attachments, outside edits |
| [links.md](specs/links.md) | LINK | Wiki links, headings and blocks, embeds, backlinks, renames |
| [daily.md](specs/daily.md) | DAY | Daily notes, templates, tags |
| [find.md](specs/find.md) | FIND | Search, quick switcher, graph view |
| [sync.md](specs/sync.md) | SYNC | Optional encrypted sync between devices |

The app works fully offline without an account; `@specfork/auth` is needed only for sync.
