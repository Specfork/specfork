# Household

**Status:** Draft · **Prefix:** HH

## Purpose

Put the whole family on one calendar, with the right people reminded.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Household | id, name, timezone, members | ids, text, tz, list | yes | ≤ 15 members |
| Member | household, user, name, color, role, birthday | ids, id or none, text, color, enum, date | yes | role: parent, member, child (managed) |
| Event | id, household, title, start, end, all_day, attendees, recurrence, location, notes | ids, text, time, time, bool, ids, RRULE, text, text | yes | — |
| Reminder | event, member, minutes_before | ids, int | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| HH-1 | Events belong to one or more members and show in their colors; an event for everyone shows in the household color. | given an event for Ana and Ben, when shown, then it carries both colors |
| HH-2 | The calendar filters by member, so each person can see only their own or everyone's events. | given filter Ben, when the week shows, then only Ben's events appear |
| HH-3 | Reminders go to the members the event belongs to, at the chosen times. | given a dentist event for Ben with a 1-hour reminder, when 1 hour before comes, then Ben is reminded |
| HH-4 | Children's managed profiles have no login; parents see and change their events and lists. | given a child profile, when a parent adds an event for the child, then it shows in the child's color |
| HH-5 | Members with "member" role add and change events; only parents remove members or change roles. | given a teen member, when they remove a parent, then the error is `forbidden` |
| HH-6 | A weekly agenda email on Sunday evening lists the coming week's events and meals for members who want it. | given agenda on, when Sunday 18:00 comes, then the week's events are emailed |
| HH-7 | External calendars (school, work) can be subscribed to and shown for a member. | given a school calendar feed for Ben, when it refreshes, then its events show in Ben's color |
| HH-8 | Birthdays of members repeat every year on the calendar. | given Ana's birthday 4 June, when next June shows, then 4 June has her birthday |

## Examples

- event for Ana and Ben → both colors
- filter Ben → Ben's only
- teen removes parent → `forbidden`
- Sunday agenda → week emailed
