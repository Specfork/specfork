# Timetable

**Status:** Draft · **Prefix:** TT

## Purpose

Publish when each class runs, who teaches it and how many can come.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ClassType | id, studio, name, description, duration_min, level, color | ids, text, text, int, enum, color | yes | — |
| Session | id, class_type, start, room, instructor, capacity, booked, waitlist_size, status | ids, id, time, id, id, int, int, int, enum | yes | status: scheduled, cancelled |
| Recurrence | class_type, rule, room, instructor, capacity, until | ids, RRULE, id, id, int, date | no | — |
| Room | id, studio, name, capacity | ids, text, int | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TT-1 | Recurring rules create sessions 8 weeks ahead; editing the rule changes future sessions without bookings, and asks for those with bookings. | given a weekly rule, when 8 weeks pass, then sessions always exist 8 weeks ahead |
| TT-2 | A session's capacity can't exceed its room's capacity. | given room capacity 20, when a session is set to 25, then it is refused |
| TT-3 | The public timetable shows sessions by day with time, class, instructor, places left and a book button, filterable by class, instructor and level. | given 3 places left, when shown, then it says 3 left |
| TT-4 | An instructor can't be in two sessions at once; assigning a conflicting one is refused. | given Ana teaching at 18:00, when assigned another 18:00 session, then it is refused |
| TT-5 | Substituting the instructor notifies booked members. | given a substitute set, when saved, then booked members are told |
| TT-6 | Cancelling a session refunds credits to everyone booked and notifies them. | given 12 booked, when the session is cancelled, then 12 credits return and 12 are told |
| TT-7 | The timetable can be embedded in the studio's website. | given the embed code on a page, when loaded, then the timetable shows with booking |

## Examples

- 8 weeks always ahead
- 25 in a room of 20 → refused
- instructor double-booked → refused
- cancelled with 12 booked → 12 credits back
