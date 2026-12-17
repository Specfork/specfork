# Memories

**Status:** Draft · **Prefix:** MEM

## Purpose

Bring back old entries at the right moment and help the writing habit.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ReminderSetting | user, times, days, prompt | ids, list, set, bool | no | — |
| Prompt | id, text, category | ids, text, enum | yes | a built-in set plus the user's own |
| Streak | user, current, longest, last_entry_date | ids, int, int, date | yes | computed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MEM-1 | "On this day" shows entries written on today's date in earlier years. | given entries on 5 May 2025 and 2026, when 5 May 2027 comes, then both are shown |
| MEM-2 | A calendar view marks days with entries; a map view shows entries by place; a media view shows all photos. | given entries in 3 cities, when the map opens, then 3 clusters show |
| MEM-3 | Reminders at chosen times and days invite the user to write, optionally with a random prompt. | given a reminder at 21:00 with prompts, when 21:00 comes, then a notification shows a prompt |
| MEM-4 | The streak counts consecutive days with at least one entry, by the user's local date. | given entries on 3 days in a row, when today has one too, then the streak is 4 |
| MEM-5 | A daily "on this day" notification is sent only when there are memories for today. | given no past entries today, when the morning comes, then no notification is sent |

## Examples

- 5 May in 2025, 2026 → both shown on 5 May 2027
- 3 cities → 3 clusters
- 21:00 with prompts → prompt notification
- 4 days in a row → streak 4
