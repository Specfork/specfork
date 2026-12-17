# Time clock

**Status:** Draft · **Prefix:** CLK

## Purpose

Record the hours really worked and hand them to payroll.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Punch | staff, shift, kind, at, location_check, device, photo | ids, id, enum, time, enum, text, image | yes | kind: in, out, break_start, break_end; location_check: inside, outside, none |
| Timesheet | staff, period, entries, regular_h, overtime_h, status | ids, range, list, number, number, enum | yes | status: open, approved, exported |
| ClockSettings | location, radius_m, early_minutes, require_photo | ids, int, int, bool | yes | radius 50–1,000; early 0–60 |
| OvertimeRule | team, daily_after_h, weekly_after_h | ids, number, number | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CLK-1 | Staff clock in from their phone or a shared kiosk with a PIN; clocking in more than early_minutes before the shift is refused. | given early 10 minutes and a shift at 09:00, when clocking in at 08:40, then it is refused |
| CLK-2 | With a radius set, phone clock-ins outside it are flagged for the manager (or refused, as set). | given radius 200 m and a clock-in 2 km away, when punched, then it is flagged |
| CLK-3 | Breaks are punched or deducted automatically for shifts over a set length. | given auto-deduct 30 minutes for shifts over 6 h, when an 8 h shift ends, then 30 minutes are deducted |
| CLK-4 | Timesheets compare scheduled and worked hours per shift and flag late starts, early leaves and missed punches. | given a missing clock-out, when the timesheet loads, then the shift is flagged |
| CLK-5 | Overtime is computed by the team's rules (hours past the daily or weekly limit). | given weekly after 40 and 44 worked, when computed, then 4 hours are overtime |
| CLK-6 | Managers edit and approve timesheets; approved ones export as CSV or to payroll systems. | given approved timesheets, when exported, then each person's regular and overtime hours are listed |

## Examples

- 08:40 for a 09:00 shift with 10 min → refused
- 2 km outside 200 m → flagged
- 8 h shift → −30 minutes
- 44 hours, weekly after 40 → 4 overtime
