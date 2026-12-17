# Events

**Status:** Draft · **Prefix:** EVT

## Purpose

Bring members together live, online or in person.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Event | id, community, space, title, description, start, end, timezone, location or link, capacity, visibility | ids, text, rich text, time, time, tz, text or url, int, enum | yes | — |
| Rsvp | event, member, status, at | ids, enum, time | yes | status: going, not_going, waitlist |
| Recurrence | event, rule | ids, RRULE | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EVT-1 | Events show in the community calendar and their space, in each member's time zone. | given an event at 18:00 Berlin, when a London member views it in winter, then it shows 17:00 |
| EVT-2 | Members RSVP; at capacity, new RSVPs join a waitlist that moves up when someone cancels. | given capacity 20 full, when one cancels, then the first on the waitlist is going |
| EVT-3 | Going members get reminders 1 day and 1 hour before, with the link or address; the online link is shown only to going members. | given Ana going, when 1 hour before comes, then she gets the link |
| EVT-4 | Members add events to their own calendars with a calendar file. | given the add-to-calendar button, when used, then a calendar file downloads |
| EVT-5 | Recurring events create each occurrence with separate RSVPs. | given a weekly event, when two weeks show, then each has its own RSVPs |
| EVT-6 | After the event, hosts can attach a recording, visible to members who can see the event. | given a recording attached, when a member opens the event, then it plays |

## Examples

- 18:00 Berlin → 17:00 London (winter)
- full + cancellation → waitlist moves up
- 1 hour before → link sent
- weekly → separate RSVPs
