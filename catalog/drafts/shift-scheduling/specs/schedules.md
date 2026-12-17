# Schedules

**Status:** Draft · **Prefix:** SCHED

## Purpose

Build a fair, legal, affordable schedule and get it to everyone.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Location | id, team, name, timezone, address | ids, text, tz, address | yes | — |
| Role | id, team, name, color | ids, text, color | yes | names set by the business, for example cook or cashier |
| Staff | user, roles, locations, hourly_rate, max_hours_week | ids, ids, ids, Money, number | yes | — |
| Shift | id, location, role, staff, start, end, break_min, notes, published | ids, id, id, id or open, time, time, int, text, bool | yes | — |
| Template | id, location, name, shifts | ids, text, list of {weekday, start, end, role} | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SCHED-1 | Managers create shifts by drag on a week grid per location, by role or by person; a template fills a week at once. | given a template of 20 shifts, when applied to next week, then 20 unassigned shifts are created |
| SCHED-2 | Assigning warns of conflicts: overlapping shifts, time off, unavailability, missing role, over max hours, and less than the minimum rest between shifts (default 11 h). | given Ana off on Friday, when assigned a Friday shift, then a time-off warning shows |
| SCHED-3 | The grid shows scheduled hours and labour cost per day and week (hours × rate) against a set budget. | given 3 shifts of 8 h at 15, when shown, then the day's cost is 360 |
| SCHED-4 | Shifts are drafts until published; publishing notifies each person of their shifts, and later changes to published shifts notify the people affected. | given a shift moved after publishing, when saved, then its holder is notified |
| SCHED-5 | Staff see their own shifts and, if allowed, the whole schedule, on their phone and as a calendar feed. | given Ben's feed, when read, then his published shifts are events |
| SCHED-6 | Shifts use the location's time zone; overnight shifts count toward the day they start. | given a 22:00–06:00 shift, when hours are counted, then they count for the start day |
| SCHED-7 | "Auto-fill" assigns open shifts to available staff with the role, fewest hours first, without creating conflicts. | given 2 available cooks with 20 and 30 hours, when auto-filled, then the cook with 20 gets the shift |

## Examples

- template of 20 → 20 shifts
- Friday off → warning
- 3 × 8 h × 15 → 360
- auto-fill → fewer hours first
