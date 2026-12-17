# Templates

**Status:** Draft · **Prefix:** TPL

## Purpose

Send the same kind of document again and again with almost no setup.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Template | id, team, name, documents, roles, fields, message | ids, text, list, list, list, text | yes | roles have names ("Client"), not people |
| BulkSend | template, rows, status | ids, CSV, enum | no | ≤ 1,000 rows |
| PublicForm | template, slug, enabled, limit | ids, text, bool, int | no | a page where anyone starts and signs |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TPL-1 | A template stores documents, roles, fields and the message; using it asks for a name and email per role and sends. | given roles Client and Manager, when used, then a person is asked for each role |
| TPL-2 | Fields can have prefilled values the sender enters when using the template, shown read-only to signers. | given prefilled field "Fee", when the sender enters 500, then signers see 500 read-only |
| TPL-3 | Bulk send creates one envelope per CSV row with that row's names, emails and prefilled values. | given a CSV of 50 rows, when bulk sent, then 50 envelopes are created |
| TPL-4 | A public signing page lets anyone fill their name and email and sign a template, up to a limit, with the team's fixed signers following. | given a public form with limit 100, when the 101st person opens it, then it says it is closed |
| TPL-5 | Editing a template doesn't change envelopes already sent from it. | given an envelope sent, when the template changes, then the envelope is unchanged |
| TPL-6 | Templates are shared with the whole team or kept private to their creator. | given a private template, when Ben lists templates, then he doesn't see it |

## Examples

- roles Client, Manager → asks for 2 people
- CSV of 50 → 50 envelopes
- 101st on a limit of 100 → closed
- template edited → sent envelopes unchanged
