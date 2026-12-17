# Incidents

**Status:** Draft · **Prefix:** INC

## Purpose

Coordinate a serious outage: who is working on it, what has happened, and what is said outside.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Incident | id, number, team, title, severity, status, commander, responders, alerts, started_at, resolved_at | ids, int, text, enum, enum, id, list, list, time, time | yes | severity: SEV1–SEV4; status: investigating, identified, monitoring, resolved |
| TimelineEntry | incident, kind, text, author, at | ids, enum, text, id, time | yes | kind: note, status_change, page, alert, update |
| StatusUpdate | incident, audience, text, at | ids, enum, text, time | no | audience: responders, stakeholders |
| Review | incident, summary, causes, actions, published_at | ids, text, text, list, time | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| INC-1 | An incident is declared from an alert or by hand, with severity and an incident commander; its number counts up per team. | given incident 41 last, when declared, then it is 42 |
| INC-2 | Responders are added by person or by escalation policy and are paged; each one's acknowledgement is shown. | given a policy added as responder, when added, then its first level is paged |
| INC-3 | Every status change, page, alert, note and update lands on the timeline with time and author. | given status changed to identified, when the timeline loads, then the change is listed |
| INC-4 | Status updates go to stakeholders (subscribed people who aren't responders) by email and push, at least every 30 minutes for SEV1 with a reminder to the commander. | given SEV1 and no update for 30 minutes, when the time passes, then the commander is reminded |
| INC-5 | Resolving an incident resolves its alerts and records the duration. | given an incident with 3 alerts, when resolved, then all 3 are resolved |
| INC-6 | A review is drafted from the timeline after resolution, with action items that become tasks with owners. | given a resolved incident, when the review is started, then the timeline is filled in |
| INC-7 | Reports show alerts and incidents per service, time to acknowledge and to resolve, and pages out of hours per person. | given 10 incidents, when reported, then mean time to resolve is shown |

## Examples

- after 41 → 42
- policy as responder → level 1 paged
- SEV1 30 min without update → reminder
- 3 alerts → resolved with the incident
