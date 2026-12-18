# Projects

**Status:** Draft · **Prefix:** PRJ

## Purpose

Organise time by who it is for and what it is worth.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Client | id, team, name, currency, archived | ids, text, text, bool | yes | — |
| Project | id, team, client, name, color, billable, members, archived | ids, text, color, bool, list, bool | yes | name unique per client |
| Task | id, project, name, billable, estimate_h | ids, text, bool, number | no | — |
| Rate | scope, amount, currency, from | workspace or project or member or task, Money, text, date | no | — |
| Budget | project, kind, amount, reset, alert_percent | ids, enum, number, enum, int | no | kind: hours, money; reset: never, monthly |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PRJ-1 | Only project members (or everyone, if the project is public in the team) can track time to a project. | given Ben not a member of a private project, when he picks it, then it isn't offered |
| PRJ-2 | The hourly rate of an entry is the most specific one: task, then member on the project, then project, then member, then workspace; the rate in effect on the entry date applies. | given workspace 50 and project 80, when Ana tracks 2 h on it, then the amount is 160 |
| PRJ-3 | Changing a rate from a date changes amounts of entries from that date on; earlier entries keep the old rate. | given a rate change from 1 June, when May is reported, then May uses the old rate |
| PRJ-4 | Budgets show used and remaining hours or money; at alert_percent the project managers are notified once per period. | given a 100 h budget at 80 %, when 80 h are reached, then managers are notified |
| PRJ-5 | Monthly budgets reset on the 1st; overall budgets never reset. | given a monthly budget, when 1 July comes, then used starts at 0 |
| PRJ-6 | Archived clients and projects can't get new entries but keep their history in reports. | given an archived project, when time is tracked to it, then it isn't offered |
| PRJ-7 | Admins manage clients, projects, rates and budgets; project managers manage their projects; members see rates only if allowed. | given a member without rate access, when a report opens, then amounts are hidden |

## Examples

- workspace 50, project 80, 2 h → 160
- rate change 1 June → May unchanged
- 80 of 100 h → alert
- archived project → not offered
