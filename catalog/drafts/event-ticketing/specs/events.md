# Events

**Status:** Draft · **Prefix:** EVT

## Purpose

Describe an event once and publish a page people can find and share.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Event | id, team, title, slug, description, image, category, timezone, status, visibility | ids, text, text, rich text, image, enum, tz, enum, enum | yes | status: draft, published, cancelled, ended; visibility: public, unlisted |
| Session | event, start, end | ids, time, time | yes | one or many (series or multi-day) |
| Venue | event, name, address, lat, lng, online_url | ids, text, address, number, number, url | yes | online events have a URL instead of an address |
| Organizer | team, name, logo, about | ids, text, image, text | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EVT-1 | An event page shows title, image, dates in the event's time zone, venue with a map or "online", description, organizer and ticket choices. | given a published event, when its page opens, then dates show with the time zone |
| EVT-2 | Draft events are visible only to the team, with a preview link; unlisted events are reachable by link but not listed or indexed. | given an unlisted event, when the organizer's public page loads, then it isn't listed |
| EVT-3 | Online events show their join URL only to ticket holders, in the ticket email and order page. | given an online event, when a visitor without a ticket views it, then no join URL shows |
| EVT-4 | A series has several sessions; tickets are sold per session, each with its own capacity. | given 3 sessions, when a buyer picks one, then only that session's tickets are offered |
| EVT-5 | Cancelling an event emails every ticket holder and refunds all orders in full. | given 50 orders, when the event is cancelled, then 50 refunds start and holders are emailed |
| EVT-6 | Changing the date or venue of a published event emails ticket holders with the change. | given the venue changed, when saved, then holders get an email with the new venue |
| EVT-7 | Event pages include structured event data and an add-to-calendar file. | given an event page, when fetched, then it includes event data with start time and location |

## Examples

- unlisted → not on organizer page
- online event, no ticket → no join URL
- cancelled with 50 orders → 50 refunds
- venue changed → holders emailed
