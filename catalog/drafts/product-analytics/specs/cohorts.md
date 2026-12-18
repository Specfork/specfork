# Cohorts

**Status:** Draft · **Prefix:** COH

## Purpose

Define groups of users by what they did or who they are, and use them everywhere.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Cohort | id, project, name, kind, definition, size, computed_at | ids, text, enum, json, int, time | yes | kind: dynamic, static |
| Condition | kind, event or property, operator, value, count, within | enum, text, enum, value, range, duration | yes | kind: did_event, did_not_event, has_property, in_cohort |
| Export | cohort, target, schedule | ids, enum, enum | no | target: CSV, webhook; schedule: once, daily |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| COH-1 | A dynamic cohort combines conditions with and/or, such as "did Purchase at least 3 times in the last 30 days and plan = pro". | given that definition, when computed, then only users meeting both are members |
| COH-2 | Dynamic cohorts recompute when used in a report and at least daily; the member count and time computed show on the cohort. | given a cohort computed yesterday, when a report uses it, then it is recomputed first |
| COH-3 | A static cohort is a fixed list of users, saved from a report click (RPT-4) or uploaded as CSV of user ids. | given a CSV of 100 ids of which 90 exist, when uploaded, then the cohort has 90 users and 10 are reported unknown |
| COH-4 | Cohorts are usable as filters and breakdowns in every report, and as conditions in other cohorts, without loops. | given cohort A using B, when B is edited to use A, then the error is `cohort_loop` |
| COH-5 | A cohort exports its users with chosen profile properties as CSV, or sends them daily to a webhook as added and removed since the last send. | given 5 users joined since yesterday, when the daily send runs, then 5 are sent as added |
| COH-6 | Deleting a cohort used by saved reports asks to confirm and lists those reports. | given a cohort used by 2 reports, when deleted, then the confirm lists those 2 |

## Examples

- Purchase ≥ 3 in 30 days and plan = pro → members meet both
- CSV of 100 ids, 90 known → 90 members, 10 unknown
- A uses B, B made to use A → `cohort_loop`
- 5 new members → 5 added in daily send
