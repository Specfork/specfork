# Events

**Status:** Draft · **Prefix:** EVT

## Purpose

Put events at the right time for everyone, once or on a rule.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Event | id, calendar, title, start, end, timezone, all_day, location, description, visibility, show_as, color | ids, text, time, time, tz, bool, text, rich text, enum, enum, color | yes | visibility: default, public, private; show_as: busy, free |
| Recurrence | event, rule, exdates, rdates | ids, RRULE, list, list | no | standard recurrence rules |
| Exception | event, original_start, changes or cancelled | ids, time, json or bool | no | one occurrence changed or removed |
| Attachment | event, file or url | ids, file or url | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EVT-1 | Events are created by drag on the grid, by a form, or by quick add in plain text ("Lunch with Ana Friday 1pm"). | given "Lunch with Ana Friday 1pm", when added, then an event "Lunch with Ana" is on Friday at 13:00 |
| EVT-2 | Timed events keep their own time zone and show converted for each viewer; all-day events stay on the same date everywhere. | given 10:00 Europe/Berlin, when viewed in New York in summer, then it shows 04:00 |
| EVT-3 | Recurrence follows standard rules: daily, weekly on chosen days, monthly by date or by weekday position (second Tuesday, last Friday), yearly, with an end date or count. | given monthly on the last Friday, when expanded for 3 months, then each is that month's last Friday |
| EVT-4 | A recurring event keeps its local time across daylight saving changes. | given weekly 09:00 Berlin, when clocks change, then it is still 09:00 Berlin |
| EVT-5 | Editing one occurrence asks: this event, this and following, or all events; "this and following" splits the series. | given "this and following" from the 5th occurrence, when saved, then the series ends at the 4th and a new one starts |
| EVT-6 | Dragging an event moves it; dragging its edge changes its length; overlapping events are drawn side by side. | given two overlapping events, when shown, then they sit side by side |
| EVT-7 | Events can be copied to another calendar or duplicated; deleting a recurring event asks the same three choices. | given "delete this event" on one occurrence, when done, then only that one is gone |

## Examples

- "Lunch with Ana Friday 1pm" → Friday 13:00
- 10:00 Berlin in New York (summer) → 04:00
- last Friday monthly → each month's last Friday
- this and following → series split
