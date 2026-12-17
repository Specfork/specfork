# Queries

**Status:** Draft · **Prefix:** QRY

## Purpose

Read and change data from components, and glue things together with small expressions.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Query | id, app, name, resource, body, trigger, confirm, timeout_ms | ids, text, id, text or request, enum, bool or text, int | yes | trigger: on_load, on_input_change, manual; timeout default 10,000 |
| Query | data, error, is_fetching, last_run_at | json, text, bool, time | yes | state readable by expressions |
| Transformer | id, app, name, code | ids, text, text | no | a pure function of app state |
| Expression | text | `{{ … }}` | no | sandboxed; no network or storage access |
| EventHandler | source, event, action, params, only_when | ids, enum, enum, json, expression | no | actions: run_query, set_value, open_page, open_url, show_notification, copy |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| QRY-1 | `{{ }}` expressions in component settings and query bodies read app state (component values, query data, the current user, URL parameters) and re-evaluate when what they read changes. | given a text "{{ table1.selectedRow.email }}", when another row is selected, then the text changes |
| QRY-2 | Values inserted into SQL from expressions are sent as bound parameters, never pasted into the SQL text. | given an input "x'; DROP TABLE t; --", when the query runs, then it is matched as a literal and no table is dropped |
| QRY-3 | `on_input_change` queries rerun when a value they read changes, at most once per 300 ms of changes. | given typing 10 characters quickly in a search box, when typing stops, then the query runs once |
| QRY-4 | A query with `confirm` asks the user before running, showing the confirmation text. | given confirm "Refund {{ amount }}?", when the button is clicked, then a dialog shows "Refund 20?" |
| QRY-5 | Success and failure event handlers run after a query, for example rerun another query and show a notification. | given on success rerun getOrders, when refundOrder succeeds, then getOrders runs |
| QRY-6 | A query stops after its timeout with an error state; errors show in the component bound to it and in the debug panel. | given timeout 1,000 and a slow API, when run, then the query's error is "timeout" |
| QRY-7 | Transformers return a value computed from state and recompute when their inputs change; they can't change state or make requests. | given a transformer summing query data, when the data changes, then the sum updates |
| QRY-8 | Queries can run on a schedule only while the app is open (polling every N s, at least 5 s). | given polling 10 s, when the app is open for 30 s, then the query ran 3 or 4 times |
| QRY-9 | The debug panel lists each query run with time, duration, parameters (secrets hidden) and result size. | given 3 runs, when the panel opens, then 3 entries are listed |

## Examples

- select another row → bound text changes
- input "x'; DROP TABLE t; --" → literal, nothing dropped
- 10 quick keystrokes → one run
- timeout 1,000 on a slow API → error "timeout"
