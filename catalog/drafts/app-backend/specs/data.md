# Data

**Status:** Draft · **Prefix:** DATA

## Purpose

Store an app's records in collections that clients query directly.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Project | id, team, name, region, public_key | ids, text, text, text | yes | public key identifies the project; it grants nothing alone |
| Collection | project, name, schema | ids, text, list of fields or none | yes | name `[a-z][a-z0-9_]{0,63}`; schema optional |
| Field | name, type, required, unique, default | text, enum, bool, bool, value | no | text, number, bool, date, json, list, relation, file |
| Record | collection, id, data, created_at, updated_at, created_by | ids, json, time, time, id | yes | ≤ 1 MB per record |
| Index | collection, fields, unique | ids, list, bool | no | ≤ 50 per collection |
| ServiceKey | project, name, secret, scopes | ids, text, hash, list | no | bypasses rules; server use only |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DATA-1 | Clients create, read, update and delete records over HTTPS with the project's public key and the end user's token; every request goes through the rules ([RULE](rules.md)). | given no rule allowing reads, when a client lists a collection, then the error is `permission_denied` |
| DATA-2 | Collections with a schema reject records whose fields are missing, of the wrong type or break a unique index, naming the field. | given a required field title missing, when a record is created, then the error names title |
| DATA-3 | Queries filter with ==, !=, <, <=, >, >=, in, contains on fields, sort by up to 3 fields, and page with a cursor of at most 1,000 records. | given status == "open" sorted by created desc, when queried, then open records newest first come back |
| DATA-4 | A query that needs an index that doesn't exist fails with `index_required` and a link that creates it. | given a filter on a and sort on b without an index, when queried, then the error is index_required with a create link |
| DATA-5 | Updates can set single fields, increment numbers and add to or remove from lists without reading first; with `if_updated_at` the update fails with `conflict` if the record changed. | given two clients incrementing likes by 1, when both run, then likes grows by 2 |
| DATA-6 | Batches of up to 500 writes are applied all or nothing. | given a batch where the last write breaks a rule, when sent, then none of the writes apply |
| DATA-7 | Relation fields return the related record's id, or the related record itself when `expand` asks for it and rules allow it. | given expand=author, when a post is read, then the author record is included |
| DATA-8 | Service keys skip rules and are meant for servers; they are shown once and can be revoked. | given a revoked service key, when used, then the error is `invalid_key` |
| DATA-9 | The project can be exported to and imported from JSON per collection, and backed up daily with 7 days kept. | given yesterday's backup, when restored to a new project, then its records match yesterday's |

## Examples

- no read rule → `permission_denied`
- two increments by 1 → +2
- batch with one bad write → nothing applied
- missing index → `index_required` + link
