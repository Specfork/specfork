# Tests

**Status:** Draft · **Prefix:** TST

## Purpose

Check responses, pass values between requests, and run whole collections.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Assertion | request, source, path, operator, expected | id, enum, text, enum, text | yes | source: status, header, body_json, body_text, time_ms |
| Assertion | operator | enum | yes | equals, not_equals, contains, exists, not_exists, less_than, greater_than, matches (regex) |
| Extraction | request, source, path, variable | id, enum, text, key | yes | stored in run scope |
| Run | id, collection, environment, iterations, data_file | ids, int, file | yes | iterations 1–1,000 |
| Run | results | list of {request, iteration, status, assertions passed/failed, time_ms} | yes | kept 90 days |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TST-1 | After each send, the request's assertions run and show pass or fail with the actual value. | given assertion status equals 200 and a 404 response, when sent, then it fails showing 404 |
| TST-2 | `body_json` paths use dot keys and `[n]` indexes from the root (`data.items[0].id`); a missing path fails every operator except `not_exists`. | given body {"data":{"items":[{"id":7}]}} and path data.items[0].id equals 7, when checked, then it passes |
| TST-3 | Extractions run after assertions and store the value in run scope ([VAR-2](variables.md)), so later requests in the run use it. | given login extracts token, when the next request uses {{token}}, then it sends the extracted value |
| TST-4 | The runner sends the collection's requests in tree order (or a chosen folder), once per iteration; a data file (CSV with header, or JSON array of objects) gives one iteration per row with row values as run variables. | given a CSV of 3 rows, when the collection runs, then each request runs 3 times with that row's values |
| TST-5 | A request with a failing assertion doesn't stop the run unless "stop on failure" is on. | given stop on failure off and request 1 failing, when the run continues, then request 2 still runs |
| TST-6 | The run report lists each request per iteration with status, time and assertion results, and totals of passed and failed assertions. | given 2 requests × 3 iterations, when the run ends, then the report has 6 rows |
| TST-7 | A command-line runner runs an exported collection with an optional environment file and data file, prints the report and exits 0 when every assertion passed and 1 otherwise. | `runner run coll.json -e staging.json` with one failing assertion → exit 1 |
| TST-8 | The command-line runner can write the report as JUnit XML for CI systems. | `runner run coll.json --report junit --out r.xml` → exit 0 and r.xml has one testcase per request and iteration |

## Examples

- status equals 200, got 404 → fail "404"
- data.items[0].id equals 7 on {"data":{"items":[{"id":7}]}} → pass
- CSV 3 rows × 2 requests → 6 report rows
- `runner run coll.json` with 1 failure → exit 1
