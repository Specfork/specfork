# Reminders

**Status:** Draft · **Prefix:** REM

## Purpose

Remind people before events, the way they want, without spam.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Reminder | event, user, minutes_before, method | ids, int, enum | yes | method: notification, email; ≤ 5 per event per user |
| Agenda | user, enabled, at | ids, bool, time | no | daily email of the day's events |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REM-1 | Each reminder fires at start minus its minutes in the event's time; all-day event reminders fire relative to 09:00 local on the day before by default. | given a reminder 10 minutes before a 14:00 event, when 13:50 comes, then it fires |
| REM-2 | Reminders are per user: a guest's reminders don't affect the organizer's. | given Ana sets a 1-day reminder, when it fires, then only Ana gets it |
| REM-3 | New events take the calendar's default reminders unless changed. | given a default of 30 minutes, when an event is created, then it has a 30-minute reminder |
| REM-4 | Declined events don't send reminders. | given Ben declined, when the reminder time comes, then Ben gets nothing |
| REM-5 | A daily agenda email lists the day's events at the chosen time in the user's time zone. | given agenda at 07:00 with 3 events, when 07:00 comes, then one email lists 3 events |
| REM-6 | Reminders snooze for 5, 10 or 15 minutes from the notification. | given snooze 5 minutes, when chosen, then it fires again after 5 |

## Examples

- 10 min before 14:00 → 13:50
- Ana's reminder → Ana only
- declined → no reminder
- agenda at 07:00 → one email
