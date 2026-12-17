# Records

**Status:** Draft · **Prefix:** REC

## Purpose

Show progress: best efforts, segment times and training totals.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| BestEffort | athlete, sport, distance, time_s, activity, date | ids, enum, enum, int, id, date | yes | distances: 400 m, 1 km, 1 mile, 5 km, 10 km, half marathon, marathon |
| Segment | id, creator, name, sport, polyline, distance_m, grade, private | ids, text, enum, line, number, percent, bool | yes | 200 m – 50 km |
| Effort | segment, activity, athlete, elapsed_s, date, rank | ids, int, date, int | yes | — |
| Totals | athlete, sport, week, distance_m, time_s, elevation_m, count | ids, enum, week, number, int, number, int | yes | computed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REC-1 | Each run is searched for its fastest continuous stretch of each best-effort distance; a new fastest is a personal record and is announced on the activity. | given a 10 km run with a 4:30 fastest km, when it beats the old 4:40, then a new 1 km record shows |
| REC-2 | Segments are created from part of an activity; an activity matches a segment when its track stays within 25 m of the segment's start, end and route. | given a ride following a segment, when processed, then an effort with its time is recorded |
| REC-3 | Segment leaderboards rank each athlete's best effort, with filters for this year, followed athletes, age and weight groups (if shared). | given 3 efforts by Ana, when the leaderboard shows, then only her fastest counts |
| REC-4 | Activities flagged as wrong type (a car ride logged as a run) are removed from leaderboards. | given an activity flagged, when the leaderboard reloads, then its efforts are gone |
| REC-5 | Weekly and yearly totals show distance, time, elevation and count per sport. | given 3 runs of 10 km this week, when totals show, then the week reads 30 km |
| REC-6 | Private activities and private segments never appear on public leaderboards. | given a private activity, when the leaderboard loads, then its effort isn't listed |

## Examples

- 4:30 km beats 4:40 → new record
- 3 efforts by Ana → best one counts
- 3 × 10 km → 30 km this week
- private activity → not on leaderboard
