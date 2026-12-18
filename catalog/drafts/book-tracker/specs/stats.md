# Stats

**Status:** Draft · **Prefix:** STAT

## Purpose

Show readers how their reading is going and what they like.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Goal | user, year, books | ids, int, int | no | 1–1,000 |
| YearStats | user, year, books, pages, by_month, by_genre, by_format, average_rating, longest, shortest | ids, int, int, int, map, map, map, number, id, id | yes | computed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| STAT-1 | The goal counts books with finished_at in that year; the page shows read and goal, and says on track when read ≥ goal × day of year ÷ days in year, rounded down, and behind otherwise. | given a goal of 24 and 6 read by 31 March (day 90), when shown, then it says on track (24 × 90 ÷ 365 rounds down to 5) |
| STAT-2 | Stats show books and pages per month, genres, formats, average rating, and longest and shortest book for a year or all time. | given 3 books of 200, 300 and 400 pages in May, when shown, then May has 900 pages |
| STAT-3 | Did-not-finish books don't count toward goals or page totals. | given a DNF book, when stats compute, then it isn't counted |
| STAT-4 | A year-in-review page sums up the year and can be shared as an image or link. | given the year ends, when the review opens, then it shows the year's books |
| STAT-5 | Rereads count toward the goal again in the year they are finished. | given a book reread in 2027, when 2027 stats compute, then it counts |

## Examples

- 6 by end of March for 24 → on track
- 200 + 300 + 400 in May → 900 pages
- DNF → not counted
- reread → counts again
