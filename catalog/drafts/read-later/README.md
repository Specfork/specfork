---
specfork: 1
name: "@specfork/read-later"
summary: Save articles from the browser or phone to read later in a clean, distraction-free reader, with highlights and notes, tags, archive, offline reading, progress sync and text-to-speech.
license: CC-BY-4.0
tags: [reading, articles, bookmarks, offline, personal]
requires:
  "@specfork/auth": "^0.3.0"
---

# Read later

When an article looks interesting but there's no time, one click saves it. The app fetches the
page, keeps only the text and images, and shows it in a calm reader with the user's font and
theme. Highlights and notes stay with the article, tags and the archive keep the list short,
and everything is available offline with reading position synced.

Inspired by apps like Pocket and Instapaper.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [saving.md](specs/saving.md) | SAVE | Saving from browser, phone, email and feeds; extraction |
| [reader.md](specs/reader.md) | READ | Reader view, settings, progress, offline, listening |
| [library.md](specs/library.md) | LIB | List, tags, favourites, archive, search, highlights, export |

People sign in with `@specfork/auth`; the reading list is private.
