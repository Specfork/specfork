# Review

**Status:** Draft · **Prefix:** SRS

## Purpose

Show each card again right before it would be forgotten, with a daily workload the user can handle.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| CardState | user, card, state, ease, interval_days, due, reps, lapses | ids, enum, number, number, date, int, int | yes | state: new, learning, review, relearning; ease starts 2.5, min 1.3 |
| Rating | value | enum | yes | again, hard, good, easy |
| Limits | user, deck, new_per_day, reviews_per_day | ids, int, int | yes | default 20 and 200 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SRS-1 | New cards go through learning steps of 1 and 10 minutes; "good" on the last step makes them review cards due in 1 day, "easy" in 4 days. | given a new card answered good twice, when scheduled, then it is due tomorrow |
| SRS-2 | For review cards, "good" multiplies the interval by ease; "hard" by 1.2 and lowers ease by 0.15; "easy" by ease × 1.3 and raises ease by 0.15; intervals grow by at least 1 day. | given interval 10 and ease 2.5, when rated good, then the next interval is 25 days |
| SRS-3 | "Again" on a review card lowers ease by 0.2, counts a lapse, and sends it through relearning (10 minutes), after which its interval is half the old one. | given interval 20, when rated again and then relearned, then the next interval is 10 days |
| SRS-4 | Each day shows due reviews first, then new cards up to the deck's daily limits; overdue cards come before cards due today. | given 300 due and a limit of 200, when today's session starts, then 200 reviews are offered |
| SRS-5 | Days roll over at 04:00 in the user's time zone so late-night study counts for the day. | given a review at 01:00, when counted, then it counts for the previous day |
| SRS-6 | Stats show cards due over the next 30 days, reviews per day, retention (share of review cards answered right) and streak. | given 90 of 100 reviews right, when stats show, then retention is 90 % |
| SRS-7 | An optional daily reminder at a chosen time tells the user how many cards are due. | given 35 due and a reminder at 19:00, when 19:00 comes, then the reminder says 35 |

## Examples

- new card good twice → due tomorrow
- interval 10 × ease 2.5 → 25 days
- again on 20 → relearn → 10 days
- 300 due, limit 200 → 200 today
