# Tracking

**Status:** Draft · **Prefix:** TRK

## Purpose

Compare the plan with reality, see who is overloaded, and share the plan.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Progress | task, percent, actual_start, actual_finish | ids, 0–100, date, date | no | — |
| Baseline | project, name, saved_at, tasks | ids, text, time, list of {task, start, finish} | no | ≤ 10 |
| Resource | id, team, name, kind, capacity_hours_day, calendar | ids, text, enum, number, id | yes | kind: person, equipment |
| Allocation | task, resource, percent | ids, id, 0–100 | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TRK-1 | Progress is set per task in percent; summary progress is the duration-weighted average of its children. | given children of 2 days at 100 % and 6 days at 0 %, when computed, then the summary is 25 % |
| TRK-2 | Saving a baseline stores every task's dates; the chart can show baseline bars under current bars and the variance in days. | given a task now finishing 3 days after its baseline, when shown, then variance is +3 |
| TRK-3 | Tasks behind schedule (progress below the share of duration passed) are highlighted. | given half of the duration passed and 20 % done, when shown, then the task is behind |
| TRK-4 | The resource view shows hours per resource per day from allocations, and days over capacity in red. | given Ana at 100 % on two tasks the same day, when shown, then that day is over capacity |
| TRK-5 | Assignees are notified when tasks are assigned to them and 1 day before their tasks start. | given a task starting tomorrow, when the check runs, then its assignee is notified |
| TRK-6 | Projects are shared with team members to view or edit, and by a read-only link. | given a read-only link, when opened, then the chart shows and nothing can be changed |
| TRK-7 | Projects export to PDF (chart over chosen pages), CSV, and a common project file format, and import from that format and CSV keeping tasks, links and dates. | given an import of 200 tasks with links, when done, then 200 tasks and their links exist |

## Examples

- 2 days done + 6 days not → 25 %
- 3 days after baseline → +3
- half passed, 20 % done → behind
- Ana 200 % on one day → over capacity
