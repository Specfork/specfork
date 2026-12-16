# API

**Status:** Draft · **Prefix:** API

## Purpose

Other tools read and write records over HTTP and hear about changes.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Request | base, table | ids or names | yes | in the path `/v1/bases/{base}/tables/{table}/records` |
| List params | page_size, cursor, view, filter, sort, fields | int, text, id, formula, list, list | no | page_size 1–100, default 100 |
| Record JSON | id, created_at, fields | text, time, object | yes | fields by name, values by type |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| API-1 | Requests authenticate with an API key (`@specfork/auth:AUTH-14`) acting as its creator; access follows the creator's team role ([TBL-9](tables.md)). | given a key of a viewer, when it creates a record, then the response is 403 |
| API-2 | List returns records with a `cursor` for the next page; `view` applies that view's filter and sort; `filter` takes a formula that must be true; `fields` limits returned fields. | given 250 records, when I list with page_size 100, then 100 records and a cursor are returned |
| API-3 | Create, update (merge fields) and replace (clear missing fields) accept up to 10 records per request; the request fails as a whole if any record fails checks, with the index and field. | given 10 records where the 3rd has a bad email, when created, then nothing is written and the error names record 2 and the field |
| API-4 | Delete accepts up to 10 record ids per request. | given 11 ids, when deleted, then the response is 422 `too_many_records` |
| API-5 | Each base accepts 5 requests per second; more get 429 with `Retry-After: 1`. | given 6 requests in one second, when sent, then the 6th gets 429 |
| API-6 | Link values are lists of record ids; attachments are written by URL and copied into storage, fetched only from public addresses. | given an attachment URL on a private address, when written, then the error is `blocked_address` |
| API-7 | Record changes emit `@specfork/webhooks` events `record.created`, `record.updated` (with changed field names), `record.deleted`, filterable by `table_ids`; a paste or import sends one event per record. | given a subscription for table T, when a record in T changes field Status, then `record.updated` is sent listing "Status" |
| API-8 | Field and table names in paths and bodies match case-sensitively; ids always work. | given a field "Status", when I write "status", then the error is `unknown_field` |

## Examples

- 250 records, page_size 100 → 100 + cursor
- 10 records, 3rd bad → nothing written, error at index 2
- 6 requests in 1 s → 6th 429, Retry-After 1
- write field "status" for "Status" → `unknown_field`
