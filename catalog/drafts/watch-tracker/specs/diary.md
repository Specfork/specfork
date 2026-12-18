# Diary

**Status:** Draft · **Prefix:** LOG

## Purpose

Record what was watched, when, and what the viewer thought.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Title | id, kind, name, year, runtime_min, genres, poster, external_ids | ids, enum, text, int, int, list, image, map | yes | kind: film, show, season, episode |
| Log | id, user, title, watched_on, rating, liked, review, spoiler, rewatch, tags | ids, id, date, 0.5–5, bool, text, bool, bool, list | yes | review ≤ 10,000 chars |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LOG-1 | Search finds films and shows by name and year from the title database; logging a title adds it to the diary on the chosen date (today by default). | given a film logged without a date, when saved, then its date is today |
| LOG-2 | Watching a title again is logged as a rewatch, keeping earlier logs. | given a second log of a film, when saved, then the diary has both, the second marked rewatch |
| LOG-3 | Ratings are in half stars and optional; a "like" is separate from the rating. | given a log liked without a rating, when saved, then it shows a heart and no stars |
| LOG-4 | Reviews marked as spoilers are hidden behind a click for other people. | given a spoiler review, when another user views, then it is hidden until clicked |
| LOG-5 | The diary lists logs by month with posters, filterable by year, rating and tag. | given a 2027 filter, when the diary opens, then only 2027 logs show |
| LOG-6 | Watch history imports from CSV exports of other trackers, matching titles by external id, then name and year. | given 200 rows with 195 matched, when imported, then 195 logs exist and 5 are listed to fix |
| LOG-7 | Logging a film removes it from the watchlist. | given a film on the watchlist, when logged, then it leaves the watchlist |

## Examples

- no date → today
- second log → rewatch
- spoiler → hidden until clicked
- logged film → off watchlist
