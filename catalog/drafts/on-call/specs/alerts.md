# Alerts

**Status:** Draft · **Prefix:** ALRT

## Purpose

Take alerts from any tool, merge duplicates, and track them until handled.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Service | id, team, name, policy, urgency_rule, integrations | ids, text, id, json, list | yes | — |
| Integration | service, kind, key | ids, enum, secret | yes | kind: generic events API, email, common monitoring tool formats |
| Alert | id, service, dedup_key, summary, severity, source, details, status, created_at, acked_by, resolved_at, count | ids, text, text, enum, text, json, enum, time, id, time, int | yes | severity: critical, error, warning, info; status: triggered, acknowledged, resolved |
| MaintenanceWindow | service, start, end | ids, time, time | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ALRT-1 | An integration key accepts trigger, acknowledge and resolve events; trigger creates an alert, unless an open alert with the same dedup key exists, which then counts up. | given an open alert with key db-1, when another trigger with db-1 arrives, then its count becomes 2 and no one is paged again |
| ALRT-2 | A resolve event with a dedup key resolves the open alert with that key. | given open alert db-1, when resolve db-1 arrives, then it is resolved and escalation stops |
| ALRT-3 | Acknowledging stops escalation for that alert; if it isn't resolved within the service's re-trigger time (default 4 h), it is triggered again. | given acked 4 hours ago and still open, when the timer ends, then it is triggered and paged again |
| ALRT-4 | Severity maps to urgency per service (critical and error high, warning and info low by default). | given a warning, when it arrives, then it is low urgency |
| ALRT-5 | During a maintenance window, alerts for the service are recorded but nobody is notified. | given a window now, when an alert arrives, then no one is paged |
| ALRT-6 | Emails to the integration address become alerts, with rules to read summary and dedup key from the subject. | given an email "DOWN: web-1", when received, then an alert with key web-1 is created |
| ALRT-7 | Alert changes go out as webhook events, and alerts can be reassigned, snoozed for a time, or merged. | given snooze 1 hour, when chosen, then it triggers again after 1 hour if still open |

## Examples

- second trigger db-1 → count 2, no page
- resolve db-1 → resolved
- acked 4 h, still open → re-triggered
- maintenance window → no page
