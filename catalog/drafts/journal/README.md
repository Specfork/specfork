---
specfork: 1
name: "@specfork/journal"
summary: A private journal of dated entries with photos, place and weather, tags and several journals, on-this-day memories, writing prompts and streaks, end-to-end encrypted sync, app lock and export.
license: CC-BY-4.0
tags: [journal, diary, writing, privacy, personal]
requires:
  "@specfork/auth": "^0.3.0"
---

# Journal

People keep a diary on their phone and computer. Each entry has a date, text, photos, and the
place and weather added on its own. Journals separate parts of life (travel, dreams, work),
tags and search find old entries, and "on this day" brings back memories from past years.
Entries are encrypted end to end, the app locks with biometrics, and everything exports.

Inspired by apps like Day One.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [entries.md](specs/entries.md) | ENT | Entries, media, place and weather, journals, tags, templates, search |
| [memories.md](specs/memories.md) | MEM | On this day, calendar and map views, prompts, reminders, streaks |
| [privacy.md](specs/privacy.md) | SEC | End-to-end encrypted sync, app lock, export, printing |

People sign in with `@specfork/auth` for sync; the app also works offline without an account.
