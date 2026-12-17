# Entries

**Status:** Draft · **Prefix:** ENT

## Purpose

Capture time worked with as little effort as possible, accurately.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Entry | id, team, user, project, task, description, start, end, duration_s, billable, tags | ids, text, time, time, int, bool, list | yes | end empty while running; ≤ 24 h per entry |
| Entry | locked, invoiced | bool, bool | yes | set by approval or invoicing |
| Rounding | team, minutes, direction | ids, enum, enum | no | 1, 5, 6, 10, 15, 30; up, down, nearest; reports only |
| IdleSettings | user, after_min | ids, int | no | 5–60 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ENT-1 | A user has at most one running timer; starting another stops the running one at that moment. | given a timer running since 09:00, when another starts at 10:00, then the first ends at 10:00 |
| ENT-2 | Manual entries take start and end, or a date and duration ("1:30", "1.5h", "90m"). | given "1.5h" on 3 May, when saved, then the duration is 90 minutes |
| ENT-3 | Entries of one user may not overlap unless the team allows it; an overlapping entry is refused with the clashing entry. | given 09:00–10:00 exists, when 09:30–10:30 is added, then the error names the first entry |
| ENT-4 | A timer left running past midnight is split into one entry per day at the user's local midnight when stopped. | given 22:00 to 01:00, when stopped, then entries 22:00–24:00 and 00:00–01:00 exist |
| ENT-5 | With idle detection, after the set minutes of no input the app asks to keep, discard or split off the idle time. | given idle 10 min, when the user returns after 25, then they are asked about the 25 minutes |
| ENT-6 | Billable defaults from the project and can be changed per entry. | given a billable project, when an entry is added, then it is billable |
| ENT-7 | Locked or invoiced entries can't be edited or deleted, except by admins who unlock them. | given an approved entry, when its owner edits it, then the error is `entry_locked` |
| ENT-8 | Rounding changes how durations show in reports and invoices, never the stored times. | given 7 minutes and rounding up to 15, when reported, then it shows 15 and stores 7 |
| ENT-9 | A browser extension and phone and desktop apps start and stop the same timer, which shows the same on all within 5 s. | given a timer started on the phone, when the web app is open, then it shows running within 5 s |

## Examples

- second timer at 10:00 → first ends 10:00
- "1.5h" → 90 minutes
- 22:00–01:00 → split at midnight
- 7 min rounded up to 15 → shown 15, stored 7
