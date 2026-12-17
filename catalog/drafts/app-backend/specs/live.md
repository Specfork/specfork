# Live

**Status:** Draft · **Prefix:** LIVE

## Purpose

Keep app screens up to date as data changes, even across flaky connections.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Subscription | client, collection, record or query, since | ids, text, id or query, cursor | yes | ≤ 100 per client |
| ChangeEvent | collection, record, kind, data, at, seq | ids, enum, json, time, int | yes | kind: created, updated, deleted |
| LocalCache | client, records, pending_writes | ids, list, list | no | kept on the device |
| Hook | project, collection, events, target | ids, text, set, url | no | delivered per `@specfork/webhooks` |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LIVE-1 | A client subscribes to a record or a query and gets created, updated and deleted events within 1 s of the change. | given a subscription to open tasks, when a task is created, then the client gets it within 1 s |
| LIVE-2 | Events are sent only for records the subscriber may read under the rules at that moment. | given a record changed to another owner, when updated, then the old owner gets a deleted event for it |
| LIVE-3 | After a reconnect the client resumes from its last sequence number and gets missed events; if too old (more than 24 h), it gets a fresh result instead. | given 30 s offline, when reconnected, then missed events arrive in order |
| LIVE-4 | Client libraries keep a local cache: reads work offline from the cache and writes are queued, shown at once, and sent when back online. | given offline, when a record is created, then it shows at once and is sent on reconnect |
| LIVE-5 | A queued write that the server denies is rolled back on the client and reported to the app. | given an offline write breaking a rule, when sent, then the client removes it and raises an error |
| LIVE-6 | Change hooks send record events to a URL with the before and after data, for server-side work. | given a hook on orders created, when an order is created, then the hook receives it |

## Examples

- task created → subscriber gets it ≤ 1 s
- owner changed → old owner gets deleted
- 30 s offline → missed events replayed
- offline write denied → rolled back
