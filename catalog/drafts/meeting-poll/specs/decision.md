# Decision

**Status:** Draft · **Prefix:** DEC

## Purpose

Close the poll, fix the time, and get it into everyone's calendar.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Final | poll, option, decided_at, message | ids, id, time, text | no | — |
| Reminder | poll, sent_at, to | ids, time, list | no | at most one per day |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DEC-1 | The organizer picks one option as final; the poll becomes finalized and shows the chosen time to everyone. | given option Tuesday 10:00 picked, when saved, then the poll shows Tuesday 10:00 as final |
| DEC-2 | Participants with an email get the final time with a calendar file (with time zone, location and description). | given 4 participants with emails, when finalized, then 4 emails with calendar files are sent |
| DEC-3 | The organizer can remind participants who haven't voted, once a day at most. | given a reminder sent today, when sent again, then it is refused until tomorrow |
| DEC-4 | A finalized poll can be reopened, which clears the final option and tells participants. | given a reopened poll, when saved, then participants are told the time is open again |
| DEC-5 | Polls are deleted 30 days after their last option passes, or at once by the organizer. | given last option 31 days ago, when cleanup runs, then the poll is deleted |

## Examples

- Tuesday 10:00 picked → final shown
- 4 emails → 4 calendar files
- second reminder today → refused
- 31 days after last option → deleted
