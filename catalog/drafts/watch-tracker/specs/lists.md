# Lists and stats

**Status:** Draft · **Prefix:** LIST

## Purpose

Share favourites, follow people with good taste, and look back on what was watched.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| List | id, owner, name, description, titles, ranked, public | ids, text, text, list, bool, bool | yes | ≤ 5,000 titles |
| Follow | follower, followee | ids | no | — |
| Stats | user, year, films, episodes, hours, by_genre, by_decade, top_rated | ids, int, int, int, number, map, map, list | yes | computed |
| Privacy | user, profile, diary | ids, enum, enum | yes | public, followers, private |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LIST-1 | Lists hold films and shows, optionally ranked, with notes per entry; public lists can be liked and copied. | given a ranked list, when shown, then entries are numbered |
| LIST-2 | Following someone shows their logs and reviews in the feed, subject to their privacy settings. | given Ben's diary followers-only, when Ana (follower) looks, then she sees it |
| LIST-3 | Yearly stats count films, episodes and hours watched, top genres and decades, and the highest-rated titles. | given 3 films of 120 minutes, when stats compute, then hours are 6 |
| LIST-4 | Stats count each log, so rewatches count again. | given a film watched twice in 2027, when counted, then films is 2 |
| LIST-5 | The whole diary, watchlist, ratings and lists export as CSV. | given an export, when opened, then every log is a row |

## Examples

- ranked list → numbered
- 3 × 120 min → 6 hours
- watched twice → counts 2
- export → one row per log
