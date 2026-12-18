# Issues

**Status:** Draft · **Prefix:** ISS

## Purpose

Turn thousands of events into a short list of distinct problems to work on.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Issue | id, project, fingerprint, title, culprit, level, status, first_seen, last_seen, count, users, assignee | ids, hash, text, text, enum, enum, time, time, int, int, id | yes | status: unresolved, resolved, resolved_in_release, ignored |
| Ignore | issue, until | ids, time or count or users | no | for example until 100 more events |
| Comment | issue, author, text, at | ids, text, time | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ISS-1 | Events are grouped by fingerprint: the exception type plus the in-app frames (file and function, not line numbers), or the message with numbers and ids removed when there is no stack. | given the same error from line 10 and, after an edit, line 12, when grouped, then both go to one issue |
| ISS-2 | SDKs may send their own fingerprint, which overrides the default grouping. | given a custom fingerprint ["db-timeout"], when two different stacks send it, then they are one issue |
| ISS-3 | An issue shows its latest event with the stack trace (in-app frames highlighted, source lines around each), breadcrumbs, tags and a chart of events over time. | given an issue, when opened, then the latest event's stack trace shows with in-app frames marked |
| ISS-4 | Tag summaries show the share of events per value (browser, release, environment, user) for the issue. | given 80 % of events on one browser, when shown, then it reads 80 % |
| ISS-5 | Issues can be resolved, ignored forever or until a count, time or number of users, and reopened. | given ignored until 100 more events, when the 100th arrives, then it is unresolved again |
| ISS-6 | Assigning an issue to a person or team notifies them. | given Ana assigned, when saved, then Ana is notified |
| ISS-7 | Search filters issues by status, level, assignee, release, environment, first and last seen, and tags (`browser:firefox`). | given is:unresolved release:1.4.0, when searched, then only those issues show |
| ISS-8 | Issues can be merged; later events of either go to the merged issue. | given A merged into B, when A's fingerprint arrives, then it counts on B |

## Examples

- same error, line 10 → 12 → one issue
- custom fingerprint → one issue
- ignored until 100 more → reopens at 100
- A merged into B → A's events on B
