# Invitations

**Status:** Draft · **Prefix:** INV

## Purpose

Invite people, find a time they are free, and keep everyone's copy in step.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Attendee | event, email, user, role, response, comment | ids, email, id, enum, enum, text | yes | role: required, optional, resource; response: needs_action, accepted, tentative, declined |
| Organizer | event, user | ids | yes | — |
| Room | id, team, name, capacity, auto_accept | ids, text, int, bool | no | a resource calendar |
| GuestRights | event, modify, invite_others, see_guests | ids, bool, bool, bool | yes | false, true, true |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| INV-1 | Adding guests sends each a standard invitation by email (or into their calendar if they use this app) with accept, maybe and decline. | given 3 guests, when saved, then 3 invitations go out |
| INV-2 | Replies from email or the app update the organizer's attendee list; the organizer can see counts per answer. | given Ben declines from his email client, when the reply arrives, then Ben shows as declined |
| INV-3 | Changes to time or place send updates to guests; changes to only the description can be saved without notifying. | given the time changed, when saved, then guests get an update |
| INV-4 | The "find a time" view shows guests' free and busy blocks (for those who share at least free_busy) and suggests the next 3 times everyone required is free in working hours. | given Ana and Ben free Tuesday 10:00, when suggested, then Tuesday 10:00 is among the 3 |
| INV-5 | Rooms are booked by adding them as guests; a room with auto-accept accepts if free and declines if busy. | given a room busy at 10:00, when added to a 10:00 event, then it declines |
| INV-6 | Guests can propose a new time, which the organizer accepts or ignores. | given Ben proposes 11:00, when the organizer accepts, then the event moves to 11:00 and guests are updated |
| INV-7 | Cancelling an event with guests sends cancellations and removes it from their calendars. | given a cancelled event, when sent, then guests' copies are removed |

## Examples

- 3 guests → 3 invitations
- Ben declines from email → declined
- busy room → declines
- Ben proposes 11:00, accepted → moved
