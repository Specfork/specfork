# Checks

**Status:** Draft · **Prefix:** CHK

## Purpose

Results of each check, when an outage is real, and the numbers people look at.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| CheckResult | monitor, at, ok, response_ms, detail | id, time, bool, int, text | yes | detail ≤ 500 chars |
| Monitor | state | enum | yes | unknown, up, down, paused |
| Incident | id, monitor, started_at, ended_at, cause | ids, time, time, text | started_at, cause yes | — |
| DailyStat | monitor, date, up_s, down_s, excluded_s, avg_ms, p95_ms | id, date, ints | yes | kept 2 years |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHK-1 | A new monitor's state is `unknown` until its first check. | given a new monitor, when listed before any check, then its state is unknown |
| CHK-2 | An up monitor turns `down` only after `confirm_failures` failed checks in a row; extra confirmation checks run every 30 s instead of waiting for the interval. | given confirm 2 and interval 300, when a check fails at 10:00, then a second check runs at 10:00:30 |
| CHK-3 | Turning down opens an incident starting at the first failed check of the run, with that check's detail as cause; one successful check closes it. | given failures at 10:00 and 10:00:30, when the monitor turns down, then the incident starts at 10:00 |
| CHK-4 | Only one incident per monitor is open at a time. | given an open incident, when more checks fail, then no new incident is opened |
| CHK-5 | Uptime % over a period = up time / (period − paused time − maintenance time), to 3 decimals; down time runs from incident start to end. | given 30 days with a 43.2-minute incident and nothing excluded, when computed, then uptime is 99.900% |
| CHK-6 | Response-time charts show the average and 95th percentile per hour for the last 24 h and per day beyond, from successful checks only. | given checks of 100, 120 and a failed one, when the hour's average is computed, then it is 110 ms |
| CHK-7 | The monitor list shows state, uptime for 24 h, 7 d and 30 d, and the last response time, sorted down first, then by name. | given monitors A (up) and B (down), when listed, then B is first |
| CHK-8 | Raw check results are kept 90 days; daily stats 2 years; incidents for the monitor's lifetime. | given a raw result 91 days old, when cleanup runs, then it is deleted and its day's stat remains |
| CHK-9 | Uptime and incidents export as CSV for a chosen period. | given 3 incidents in March, when I export March, then the CSV has 3 incident rows |

## Examples

- confirm 2: fail 10:00, fail 10:00:30 → down, incident from 10:00
- 30 days, 43.2 min down → 99.900%
- avg of [100, 120] ms, failed check ignored → 110 ms
- list A up, B down → [B, A]
