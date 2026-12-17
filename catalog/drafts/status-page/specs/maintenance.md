# Maintenance

**Status:** Draft · **Prefix:** MNT

## Purpose

Announce planned work ahead of time and have the page follow it on its own.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Maintenance | id, page, title, body, components, starts_at, ends_at, auto_start, auto_end, status | ids, text, Markdown, list, time, time, bool, bool, enum | yes | status: scheduled, in_progress, completed |
| Reminder | maintenance, before_minutes | ids, int | no | default 60 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MNT-1 | Scheduling maintenance notifies subscribers of its components with start and end time; it shows on the page under "scheduled maintenance". | given maintenance next Sunday, when scheduled, then subscribers are notified |
| MNT-2 | With auto_start, components go to `maintenance` at starts_at; with auto_end, they go back to operational at ends_at and the maintenance is completed. | given auto start and end 02:00–03:00, when 03:00 comes, then components are operational |
| MNT-3 | A reminder is sent the set number of minutes before the start. | given reminder 60, when 01:00 comes for a 02:00 start, then subscribers get a reminder |
| MNT-4 | Maintenance time is excluded from uptime ([PAGE-3](page.md)). | given 1 hour of maintenance, when uptime is computed, then that hour isn't counted |
| MNT-5 | Maintenance can be extended or ended early with an update, notifying subscribers. | given ended early, when saved, then components return to operational and subscribers are told |
| MNT-6 | Recurring maintenance (weekly or monthly) creates each window 7 days ahead. | given weekly on Sunday, when a week passes, then the next Sunday's window exists |

## Examples

- auto 02:00–03:00 → operational at 03:00
- reminder 60 → sent at 01:00
- 1 hour maintenance → not in uptime
- ended early → operational, subscribers told
