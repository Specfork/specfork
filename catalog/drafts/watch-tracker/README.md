---
specfork: 1
name: "@specfork/watch-tracker"
summary: Log films and TV episodes you watched with ratings and reviews, keep a watchlist, see the next episode of every show and what airs soon, make lists, and get yearly stats.
license: CC-BY-4.0
tags: [movies, tv, tracking, reviews, personal]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Watch tracker

Film and TV fans keep a diary of what they watched. Films get a date, rating and review; shows
are followed episode by episode, so the app always knows the next one and when new episodes
air. A watchlist keeps what to watch next, lists collect favourites to share, and stats sum
up the year.

Inspired by apps like Letterboxd, Trakt and TV Time.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [diary.md](specs/diary.md) | LOG | Titles, watched logs, ratings, reviews, rewatches, import |
| [shows.md](specs/shows.md) | SHOW | Following shows, episode progress, up next, airing calendar, watchlist |
| [lists.md](specs/lists.md) | LIST | Lists, following people, stats, privacy |

Viewers sign in with `@specfork/auth`; title data comes from an open film and TV database.
