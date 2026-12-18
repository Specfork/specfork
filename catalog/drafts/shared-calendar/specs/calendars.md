# Calendars

**Status:** Draft · **Prefix:** CAL

## Purpose

Keep several calendars, share them with the right detail, and see them anywhere.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Calendar | id, owner, name, color, timezone, default_reminders | ids, text, color, tz, list | yes | ≤ 100 per user |
| CalendarShare | calendar, principal, role | ids, user or team or public, enum | yes | role: free_busy, read, edit, manage |
| Subscription | user, url, name, refresh_min | ids, url, text, int | no | external feeds, read-only; refresh 15–1,440 |
| ViewSettings | user, view, week_start, show_weekends, working_hours | ids, enum, weekday, bool, range | yes | view: day, week, month, agenda, year |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CAL-1 | The user's calendars and those shared with them show together, each in its color, and can be hidden one by one. | given calendar Work hidden, when the week shows, then Work's events aren't drawn |
| CAL-2 | Sharing roles: free_busy shows only busy blocks, read shows details, edit changes events, manage also changes sharing. | given Ben with free_busy, when he views Ana's calendar, then he sees "busy" blocks only |
| CAL-3 | Private events show as busy to everyone but the owner and those with manage, even in shared calendars. | given a private event, when Ben (read) looks, then it shows as busy without details |
| CAL-4 | A calendar can be published as a public read-only feed URL, and external feeds can be subscribed to and refresh on their interval. | given a subscribed holiday feed, when it refreshes, then new holidays appear |
| CAL-5 | Calendars sync with phone and desktop apps through standard calendar sync, both ways, with changes visible within 1 minute. | given an event created on the phone, when synced, then it shows on the web in ≤ 1 minute |
| CAL-6 | Calendars import and export as standard calendar files. | given an export of 50 events, when imported elsewhere, then 50 events exist |
| CAL-7 | Day, week, month, agenda and year views use the user's week start and time zone and shade outside working hours. | given week start Monday, when the week view shows, then Monday is first |

## Examples

- Work hidden → not drawn
- free_busy viewer → "busy" only
- private event → busy without details
- phone event → on the web in ≤ 1 minute
