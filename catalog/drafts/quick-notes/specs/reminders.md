# Reminders

**Status:** Draft · **Prefix:** REM

## Purpose

Bring a note back at the right time or place.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Reminder | note, kind, at, repeat, place, radius_m, on | ids, enum, time, rule, {name, lat, lng}, int, enum | yes | kind: time, place; radius 100–2,000 m; on: arrive, leave |
| Reminder | done, snoozed_until | bool, time | no | — |
| Defaults | user, morning, afternoon, evening | ids, times | yes | 08:00, 13:00, 18:00 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REM-1 | A time reminder sends a notification at its time in the user's current time zone, showing the note's title and text. | given a reminder at 18:00, when 18:00 comes, then the user gets a notification with the note |
| REM-2 | Quick picks are later today, tomorrow morning and next week (Monday morning), using the user's default times. | given defaults morning 08:00, when "tomorrow" is picked on Tuesday, then it is Wednesday 08:00 |
| REM-3 | Repeats are daily, weekly on chosen days, monthly or yearly, with an optional end date or count; the next one is set when the current one fires. | given weekly on Mon and Thu, when Monday's fires, then the next is Thursday |
| REM-4 | A place reminder fires once when the device arrives at or leaves the place within the radius, if the user allowed location access; otherwise it can't be set. | given location denied, when a place reminder is set, then a notice asks for location access |
| REM-5 | From the notification the user marks it done or snoozes it for 10 minutes, 1 hour or until tomorrow morning. | given snooze 1 hour at 18:00, when 19:00 comes, then it fires again |
| REM-6 | Notes with reminders are listed in a Reminders view, upcoming first, past and not done marked overdue. | given a reminder yesterday not done, when the view loads, then it shows as overdue |
| REM-7 | A reminder on a shared note notifies only the person who set it. | given Ana's reminder on a note shared with Ben, when it fires, then only Ana is notified |

## Examples

- "tomorrow" on Tuesday → Wednesday 08:00
- weekly Mon, Thu → after Monday comes Thursday
- snooze 1 h at 18:00 → 19:00
- shared note, Ana's reminder → Ana only
