# Jobs

**Status:** Draft · **Prefix:** JOB

## Purpose

Plan who goes where and when, and keep clients in the loop.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Job | id, client, property, number, title, lines, kind, schedule, status | ids, id, id, text, text, list, enum, rule, enum | yes | kind: one_off, recurring; status: active, completed, archived |
| Visit | id, job, start, end, technicians, status, arrival_window | ids, id, time, time, ids, enum, range | yes | status: scheduled, en_route, in_progress, done, cancelled |
| Technician | user, skills, color, home_base | ids, list, color, address | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| JOB-1 | Recurring jobs create visits by rule (every 2 weeks on Tuesday, monthly) for the next 12 months, keeping them up to date as the rule changes. | given every 2 weeks, when created, then 26 visits exist |
| JOB-2 | The dispatch calendar shows visits per technician by day and week; dragging moves or reassigns a visit and notifies the technician. | given a visit dragged to Ben, when dropped, then Ben is notified |
| JOB-3 | Assigning a technician who already has a visit at that time warns of the overlap. | given Ben busy 10–12, when assigned a 11:00 visit, then a warning shows |
| JOB-4 | A day's visits for a technician can be ordered by the shortest driving route from their home base. | given 5 visits, when optimised, then they are ordered by the shortest route |
| JOB-5 | Clients get a confirmation when a visit is booked, a reminder the day before, and an "on my way" message with the arrival estimate when the technician sets en route. | given en route set, when tapped, then the client gets an on-my-way message |
| JOB-6 | Unscheduled work and overdue visits are listed for the office to plan. | given a job without visits, when the list loads, then it is under unscheduled |

## Examples

- every 2 weeks → 26 visits
- dragged to Ben → Ben notified
- overlap → warning
- en route → client messaged
