# Events

**Status:** Draft · **Prefix:** EVT

## Purpose

Take in events from apps and servers, reliably and cheaply, and keep the data clean.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Project | id, team, name, ingest_key, timezone | ids, text, text, tz | yes | ingest key is public, write-only |
| Event | project, name, distinct_id, time, insert_id, properties | ids, text, text, time, text, map | yes | name ≤ 255; ≤ 255 properties; value ≤ 8 KB |
| Event | received_at, library, ip_country | time, text, text | yes | set on receipt; IP not stored |
| EventDefinition | project, name, description, status, owner | ids, text, text, enum, id | no | status: live, hidden, dropped |
| PropertyDefinition | project, name, type | ids, text, enum | no | string, number, boolean, datetime, list |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EVT-1 | The ingest endpoint takes batches of up to 2,000 events (≤ 1 MB) with the project's ingest key and answers 200 with counts of accepted and rejected events. | given a batch of 10 with one missing a name, when sent, then the answer is accepted 9, rejected 1 |
| EVT-2 | Events with the same `insert_id` and distinct_id within 7 days are stored once. | given the same event sent twice, when counted, then it counts 1 |
| EVT-3 | Events are queryable within 60 s of receipt. | given an event sent now, when a trend for today runs 60 s later, then it is counted |
| EVT-4 | Event times up to 5 years in the past are accepted (imports); times more than 1 hour in the future are set to the receipt time. | given time tomorrow, when received, then it is stored with the receipt time |
| EVT-5 | The client library queues events offline, sends them in batches every 10 s or at 50 events, and retries on failure with backoff. | given the device offline for an hour, when back online, then the queued events are sent |
| EVT-6 | Super properties set once in the client are added to every later event; default properties (OS, browser, app version, screen size, country) are added automatically. | given super property plan = pro, when any event is sent, then it carries plan = pro |
| EVT-7 | IP addresses are used to look up the country and city and then discarded. | given an event from a known IP, when stored, then country is set and no IP field exists |
| EVT-8 | Admins describe events and properties, mark them hidden (kept but out of menus) or dropped (no longer stored from now on). | given event "debug_click" dropped, when sent again, then it is rejected as dropped |
| EVT-9 | A property's type is fixed by its first values; values that don't fit are kept as text and flagged on the definition. | given a number property receiving "abc", when stored, then the definition shows a type warning |

## Examples

- batch of 10, one without a name → 9 accepted, 1 rejected
- same insert_id twice → counted once
- time tomorrow → receipt time
- dropped event → rejected
