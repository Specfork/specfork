# Events

**Status:** Draft · **Prefix:** EVT

## Purpose

Take in error reports with enough context to fix them, and nothing that shouldn't be kept.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Project | id, team, name, platform, ingest_key | ids, text, enum, text | yes | ingest key is write-only |
| Event | id, project, received_at, timestamp, level, exception, message, release, environment | ids, time, time, enum, list of {type, value, frames}, text, text, text | yes | ≤ 1 MB; level: fatal, error, warning, info |
| Frame | file, function, line, column, in_app, context_lines | text, text, int, int, bool, list | no | ≤ 250 frames |
| Context | user {id, email}, tags, device, os, runtime, request, breadcrumbs | maps, list | no | breadcrumbs ≤ 100 |
| Scrubbing | project, fields, patterns | ids, list, list | yes | default: password, secret, token, authorization, card numbers |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EVT-1 | The ingest endpoint takes events with the project's key and answers within 100 ms; events are processed asynchronously and visible within 30 s. | given an event sent, when 30 s pass, then it shows in its issue |
| EVT-2 | SDKs catch unhandled exceptions and promise rejections, add device, OS and runtime, and send them with breadcrumbs (recent logs, clicks, navigations, network calls). | given an unhandled error after 3 clicks, when sent, then the event has 3 click breadcrumbs |
| EVT-3 | Values of fields named like the scrubbing list, and strings matching the patterns, are replaced by `[Filtered]` before storing. | given a request header Authorization, when stored, then its value is [Filtered] |
| EVT-4 | IP addresses are not stored unless the project turns it on. | given the default, when an event arrives, then no IP is stored |
| EVT-5 | Each project has a monthly event quota; beyond it events are dropped with 429 and counted as dropped; per-issue rate limits keep one noisy issue from using it up. | given the quota reached, when an event arrives, then the response is 429 |
| EVT-6 | Inbound filters drop events from chosen releases, environments, browser extensions, bots or matching messages before they count against the quota. | given filter message contains "ResizeObserver", when such an event arrives, then it is dropped and not counted |
| EVT-7 | Events are kept 90 days; issue counts are kept as long as the issue exists. | given a 91-day-old event, when cleanup runs, then it is deleted and the issue's total stays |

## Examples

- Authorization header → [Filtered]
- quota reached → 429
- "ResizeObserver" filter → dropped, not counted
- 91-day-old event → deleted
