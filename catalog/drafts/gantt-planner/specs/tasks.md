# Tasks

**Status:** Draft · **Prefix:** TASK

## Purpose

Break a project into tasks with dates that respect working days.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Project | id, team, name, start, calendar, status | ids, text, date, id, enum | yes | — |
| Calendar | id, team, working_days, hours_per_day, holidays | ids, set, number, list | yes | default Mon–Fri, 8 h |
| Task | id, project, parent, wbs, name, start, finish, duration_days, milestone, assignees, notes, position | ids, id, text, text, date, date, number, bool, ids, text, index | yes | ≤ 10,000 per project |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TASK-1 | Tasks nest into summary tasks (phases); a summary task's start and finish span its children and its duration is computed. | given children from 3 to 10 March, when shown, then the summary spans 3–10 March |
| TASK-2 | Outline numbers (1, 1.1, 1.2) follow the tree and renumber when tasks move or are indented. | given task 1.2 indented under 1.1, when saved, then it becomes 1.1.1 |
| TASK-3 | Duration counts working days of the project calendar; finish = start + duration in working days, skipping weekends and holidays. | given start Friday and 3 days on Mon–Fri, when computed, then finish is Tuesday |
| TASK-4 | Milestones have zero duration and show as diamonds. | given a milestone, when shown, then it is a diamond on its date |
| TASK-5 | Dragging a bar moves the task; dragging its end changes the duration; both keep working-day rules. | given a bar dragged onto a Saturday, when dropped, then it snaps to Monday |
| TASK-6 | The grid beside the chart shows editable columns (name, start, finish, duration, assignees, progress) and can be sorted and filtered without changing the plan order. | given a filter on Ana, when applied, then only Ana's tasks show |
| TASK-7 | Zoom shows days, weeks, months or quarters; today is marked with a line. | given zoom months, when shown, then each column is a month |

## Examples

- children 3–10 March → summary 3–10 March
- 1.2 indented → 1.1.1
- Friday + 3 days → Tuesday
- dropped on Saturday → Monday
