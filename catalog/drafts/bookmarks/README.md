---
specfork: 1
name: "@specfork/bookmarks"
summary: Save links from any browser or phone with tags and nested collections, keep archived copies of the pages, find them with full-text search, and catch dead links and duplicates.
license: CC-BY-4.0
tags: [bookmarks, links, archive, organization, personal]
requires:
  "@specfork/auth": "^0.3.0"
---

# Bookmarks

A bookmark manager that works across browsers and devices. Each saved link gets its title,
description, preview image and a stored copy of the page, so it can be found and read even if
the site changes or disappears. Collections and tags organise them, search looks through page
text, and regular checks find dead links and duplicates.

Inspired by apps like Raindrop.io and Pinboard.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [saving.md](specs/saving.md) | SAVE | Saving, metadata, page archives, collections, tags, sharing |
| [finding.md](specs/finding.md) | FIND | Views, search, filters, dead links, duplicates, import and export |

People sign in with `@specfork/auth`; bookmarks are private unless a collection is shared.
