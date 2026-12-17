# Incidents

**Status:** Draft · **Prefix:** INC

## Purpose

Tell customers what is wrong, what is being done, and when it is fixed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Incident | id, page, title, impact, components, started_at, resolved_at, status | ids, text, enum, map component→state, time, time, enum | yes | impact: none, minor, major, critical; status: investigating, identified, monitoring, resolved |
| Update | incident, status, body, at, notify | ids, enum, Markdown, time, bool | yes | body ≤ 10,000 chars |
| Template | page, name, title, body | ids, text, text, text | no | — |
| Postmortem | incident, body, published_at | ids, Markdown, time | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| INC-1 | Creating an incident sets its components' states and posts the first update; subscribers of those components are notified unless notify is off. | given an incident on API with major outage, when created, then API shows major outage and its subscribers are notified |
| INC-2 | Each update has a status and text, shown newest first with its time; the incident's status is that of its latest update. | given updates investigating then identified, when shown, then the incident is identified |
| INC-3 | Resolving sets resolved_at and returns its components to operational unless another active incident or maintenance still affects them. | given two incidents on API, when one resolves, then API keeps the other's state |
| INC-4 | Updates can be edited for typos; edits don't notify again and show "edited". | given an update edited, when saved, then no notification is sent |
| INC-5 | Templates fill the title and body of new incidents and updates. | given a template "Database slowness", when used, then the title and body are filled |
| INC-6 | Incidents can be backfilled (created with a past time, already resolved) without notifying anyone. | given a backfilled incident from yesterday, when saved, then it shows in history and no one is notified |
| INC-7 | A postmortem can be attached to a resolved incident and published, notifying subscribers once. | given a postmortem published, when saved, then subscribers get one email |
| INC-8 | Incident events (created, updated, resolved) go out as webhook events. | given an update, when posted, then `incident.updated` is delivered |

## Examples

- incident on API → API state set, subscribers notified
- investigating → identified → shows identified
- one of two incidents resolved → other still applies
- backfilled → no notifications
