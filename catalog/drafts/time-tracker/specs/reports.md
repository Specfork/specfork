# Reports

**Status:** Draft · **Prefix:** RPT

## Purpose

Show where time went and what it is worth, for billing and planning.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ReportQuery | range, group_by, filters, rounding, show_amounts | range, list, map, bool, bool | yes | group_by up to 2 of client, project, task, user, tag, day |
| SavedReport | id, team, name, query, share_token | ids, text, json, text | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RPT-1 | The summary report totals hours, billable hours and amounts by up to two groupings with a chart per day or week. | given group by project then user, when run, then each project shows its users' hours |
| RPT-2 | The detailed report lists every entry with date, user, project, task, description, duration and amount. | given 3 entries in range, when run, then 3 rows show |
| RPT-3 | Amounts = rounded hours × the entry's rate, summed per currency; mixed currencies are shown separately. | given 2.5 h at 60 EUR, when run, then the amount is 150 EUR |
| RPT-4 | Filters cover users, clients, projects, tasks, tags, billable and invoiced. | given billable only, when run, then non-billable entries are left out |
| RPT-5 | Reports export as CSV, spreadsheet and PDF, and can be shared read-only by link. | given a shared report link, when opened, then the report shows without sign-in |
| RPT-6 | Selected billable entries can be marked invoiced (with an invoice reference), which locks them. | given 10 entries marked invoiced, when edited, then the error is `entry_locked` |

## Examples

- by project then user → nested totals
- 2.5 h at 60 EUR → 150 EUR
- billable only → others hidden
- marked invoiced → locked
