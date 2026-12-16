# Steps

**Status:** Draft · **Prefix:** STEP

## Purpose

What a workflow does: call apps, call any HTTP API, and shape the flow.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Step | id, type, name | text, enum, text | yes | type: action, http, filter, branch, loop, delay, format |
| Action | connection, operation, inputs | ids, map | action | inputs per the operation's schema (CONN-1) |
| Http | method, url, headers, query, body, timeout_s | enum, url, maps, text, int | http | timeout 1–120, default 30 |
| Condition | left, operator, right | template, enum, template | filter, branch | operators: equals, not_equals, contains, starts_with, greater_than, less_than, exists, not_exists, is_true |
| Branch | paths | list of {name, conditions, steps} | branch | ≤ 10 paths; mode `first_match` or `all_matches` |
| Loop | items, steps | template, list | loop | ≤ 1,000 items per run |
| Delay | for_minutes or until | int, template time | delay | ≤ 43,200 minutes (30 days) |
| Format | operation, input, options | enum, template, map | format | see STEP-10 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| STEP-1 | Steps run one after another; each step's output is available to later steps by its id. | given step `a` returning `{"id": 7}`, when step `b` maps `{{steps.a.id}}`, then b receives 7 |
| STEP-2 | An action calls its connector operation with the resolved inputs; inputs failing the schema (missing required, wrong type) fail the step with `invalid_input` naming the field before any call. | given a required `email` input resolving to null, when the step runs, then it fails with `invalid_input` for email |
| STEP-3 | An HTTP step sends the request and outputs `{status, headers, body}`, with a JSON body parsed; statuses 400–599 fail the step unless `continue_on_error_status` is on. | given a 404 response and the option off, when the step runs, then the step fails with status 404 |
| STEP-4 | HTTP steps never call loopback, private or link-local addresses; such a URL fails with `blocked_address`. | given url `http://10.0.0.5/`, when the step runs, then it fails with `blocked_address` |
| STEP-5 | A filter whose conditions (all must hold) are false ends the run with status `filtered`; later steps don't run. | given condition amount greater_than 100 and amount 50, when the filter runs, then the run ends `filtered` |
| STEP-6 | A branch runs the steps of the first path whose conditions hold (`first_match`) or of every such path in listed order (`all_matches`); a path with no conditions always holds. | given paths [amount > 100, no conditions] in first_match and amount 50, when the branch runs, then only the second path runs |
| STEP-7 | A loop runs its steps once per item of a list, in order, with `{{loop.item}}` and `{{loop.index}}`; a non-list fails with `not_a_list`, over 1,000 items fails with `too_many_items`; its output is the list of each iteration's last step output. | given items [a, b, c], when the loop runs, then its steps run 3 times with index 0, 1, 2 |
| STEP-8 | A delay pauses the run (status `waiting`) and resumes it at the time; an `until` in the past continues at once. | given delay 60 minutes at 10:00, when it is 11:00, then the next step runs |
| STEP-9 | Comparisons: numbers compare as numbers when both sides parse as numbers, else as text; text comparison is case-sensitive except `contains` and `starts_with`, which ignore case. | given left "10" and right "9", when greater_than is checked, then it holds |
| STEP-10 | Format operations: text `upper`, `lower`, `trim`, `replace`, `split`; number `round` (places 0–8), `add`, `multiply`; date `format` (pattern), `add` (amount, unit), `to_zone`; output is the result value. | given "2026-03-01T10:00:00Z" and to_zone Asia/Tokyo, when formatted, then the result is "2026-03-01T19:00:00+09:00" |

## Examples

- filter amount greater_than 100, amount 50 → run `filtered`
- loop over [a, b, c] → 3 iterations, index 0..2
- "10" greater_than "9" → true (numeric)
- to_zone Asia/Tokyo on 2026-03-01T10:00:00Z → 2026-03-01T19:00:00+09:00
