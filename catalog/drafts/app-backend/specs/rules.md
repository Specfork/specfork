# Rules

**Status:** Draft · **Prefix:** RULE

## Purpose

Decide in one place who may read and write each record and file.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| RuleSet | project, version, rules, published_by, at | ids, int, list, id, time | yes | earlier versions kept |
| Rule | target, actions, condition | collection or bucket path, set, expression | yes | actions: list, read, create, update, delete |
| Context | auth, record, new_data, request | objects | yes | auth null when signed out |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RULE-1 | Everything is denied unless a rule allows it; a request is allowed if any rule for its target and action evaluates true. | given no rules, when any client request is made, then it is denied |
| RULE-2 | Conditions can use the signed-in user (`auth.id`, `auth.claims`), the stored record (`record`), the incoming data (`new_data`), and read other records by id with `get()`, at most 10 reads per request. | given rule "update if record.owner == auth.id", when Ben updates Ana's record, then it is denied |
| RULE-3 | List queries are allowed only if the rule holds for every record the query could return; otherwise the whole query is denied rather than filtered. | given rule "read if record.owner == auth.id", when a client lists without filtering by owner, then it is denied |
| RULE-4 | Create and update conditions can check incoming values (types, ranges, which fields change). | given "update if only 'title' changes", when a client also changes owner, then it is denied |
| RULE-5 | Rules are tested in the console against sample requests before publishing; publishing makes them live within 60 s. | given a simulated read as Ben, when run, then it shows allowed or denied and which rule decided |
| RULE-6 | A rule that errors (missing field, failed `get()`) counts as false. | given a rule reading a field that doesn't exist, when evaluated, then the request is denied |
| RULE-7 | Every rule set is versioned; rolling back publishes an earlier version as a new one. | given versions 1–3, when rolled back to 2, then version 4 equals version 2 |

## Examples

- no rules → denied
- Ben updates Ana's record with owner rule → denied
- list without owner filter → denied
- rollback to 2 of 1–3 → version 4 = 2
