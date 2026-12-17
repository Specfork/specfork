# Timesheets

**Status:** Draft · **Prefix:** TS

## Purpose

Have each person's week checked and closed, so reports and invoices can be trusted.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Timesheet | team, user, week_start, status, submitted_at, approver, decided_at, note | ids, date, enum, time, id, time, text | yes | status: open, submitted, approved, rejected |
| ApprovalSettings | team, enabled, approvers, expected_hours | ids, bool, list, number | no | expected hours per week, for reminders |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TS-1 | The weekly grid shows one row per project and task and one column per day; typing hours in a cell creates or changes an entry for that day. | given 2 typed in Tuesday's cell, when saved, then a 2-hour entry exists for Tuesday |
| TS-2 | Weeks start on the team's first weekday and are per user time zone. | given week start Monday, when the grid opens, then Monday is the first column |
| TS-3 | Submitting a week sends it to the approvers; its entries can't be changed while submitted. | given a submitted week, when an entry is edited, then the error is `entry_locked` |
| TS-4 | Approving locks every entry of the week; rejecting with a note reopens it for the user. | given a rejected week, when the user opens it, then the note shows and entries are editable |
| TS-5 | Users with less than the expected hours by Friday 16:00 get a reminder, and approvers get a reminder of pending sheets every Monday. | given expected 40 and 32 tracked, when Friday 16:00 comes, then the user is reminded |
| TS-6 | Admins can unlock an approved week; the change is logged. | given an unlock, when done, then the log shows who unlocked it |

## Examples

- 2 typed in Tuesday → 2-hour entry
- submitted week → `entry_locked`
- rejected with note → editable again
- 32 of 40 by Friday → reminder
