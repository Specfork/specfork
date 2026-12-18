# Logging

**Status:** Draft · **Prefix:** LOG

## Purpose

Record each day in a few taps.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| DayLog | date, period, flow, symptoms, moods, temperature_c, discharge, sex, pill_taken, note | date, bool, enum, set, set, number, enum, enum, bool, text | yes | flow: spotting, light, medium, heavy; note ≤ 2,000 chars |
| Symptom | key, label, custom | text, text, bool | yes | built in: cramps, headache, bloating, tender breasts, acne, fatigue, cravings; plus the user's own |
| Cycle | start, end, length_days, period_days | date, date, int, int | yes | computed from period days |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LOG-1 | Marking a day as a period day with flow other than spotting, after at least 2 days without bleeding, starts a new cycle. | given bleeding on 1 March after a gap, when logged, then a cycle starts on 1 March |
| LOG-2 | A cycle's length is the days from its start to the next cycle's start; period length is the run of period days at its start. | given starts on 1 March and 29 March, when computed, then the cycle is 28 days |
| LOG-3 | Spotting alone doesn't start a cycle. | given spotting only on 10 March, when logged, then no new cycle starts |
| LOG-4 | Symptoms and moods come from a list plus the user's own; each day can have any number. | given cramps and tired logged, when the day opens, then both show |
| LOG-5 | Days can be logged or changed in the past; cycles and predictions recompute at once. | given a missed period day added for last month, when saved, then that cycle's length changes |
| LOG-6 | The calendar shows period days, predicted days, fertile window and logged symptoms. | given a logged period, when the month shows, then those days are marked |
| LOG-7 | Basal body temperature can be logged and charted per cycle. | given 20 temperatures in a cycle, when the chart opens, then 20 points show |

## Examples

- bleeding after a gap → new cycle
- 1 March to 29 March → 28 days
- spotting only → no new cycle
- past day added → recomputed
