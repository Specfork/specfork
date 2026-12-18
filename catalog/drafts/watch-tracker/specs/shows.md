# Shows

**Status:** Draft · **Prefix:** SHOW

## Purpose

Always know which episode is next and when new ones air.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Follow | user, show, status | ids, enum | yes | status: watching, paused, finished, dropped |
| EpisodeWatch | user, episode, watched_at | ids, time | yes | — |
| Episode | show, season, number, name, air_date, runtime_min | ids, int, int, text, date, int | yes | — |
| Watchlist | user, title, added_at | ids, time | no | films and shows |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHOW-1 | Marking an episode watched can also mark all earlier episodes watched, after asking. | given S2E5 marked with earlier ones, when confirmed, then S1 and S2E1–4 are watched |
| SHOW-2 | "Up next" lists each followed show with its next unwatched aired episode, ordered by when the user last watched the show. | given S2E5 watched, when up next shows, then S2E6 is listed |
| SHOW-3 | The calendar shows upcoming episodes of followed shows by air date in the user's time zone. | given an episode airing Friday, when the calendar opens, then it is on Friday |
| SHOW-4 | Users are notified on the day a new episode of a followed show airs, unless the show is paused. | given a paused show, when an episode airs, then no notification is sent |
| SHOW-5 | Shows become finished when every aired episode is watched and the show has ended; they return to watching if new episodes air. | given a show renewed after being finished, when a new episode airs, then it is watching again |
| SHOW-6 | Progress per show shows watched ÷ aired episodes and total watch time. | given 30 of 40 episodes, when shown, then 75 % |
| SHOW-7 | The watchlist sorts by date added, release date or runtime, and shows where the title can be streamed when that data exists. | given sort by runtime, when listed, then the shortest is first |

## Examples

- S2E5 with earlier → all earlier watched
- after S2E5 → up next S2E6
- paused show → no notification
- 30 of 40 → 75 %
