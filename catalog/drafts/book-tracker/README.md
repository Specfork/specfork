---
specfork: 1
name: "@specfork/book-tracker"
summary: Track books you want to read, are reading and have read, log reading progress, rate and review books, set a yearly reading goal, see reading stats, and follow friends' reading.
license: CC-BY-4.0
tags: [books, reading, tracking, reviews, personal]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Book tracker

Readers keep a record of their reading life. They find a book by title, author or ISBN, put it
on a shelf (want to read, reading, read), log progress by page or percent, and rate and review
it when done. A yearly goal and stats show how much and what kinds of books they read, and
following friends shows what they are reading and recommend.

Inspired by apps like Goodreads and StoryGraph.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [shelves.md](specs/shelves.md) | SHELF | Book catalog, editions, shelves, progress, ratings, reviews, import |
| [stats.md](specs/stats.md) | STAT | Reading goals, statistics, year in review |
| [social.md](specs/social.md) | SOC | Following, activity feed, lists, privacy |

Readers sign in with `@specfork/auth`.
