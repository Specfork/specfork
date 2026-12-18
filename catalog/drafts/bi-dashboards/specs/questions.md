# Questions

**Status:** Draft · **Prefix:** QRY

## Purpose

Ask the data a question, by clicking or in SQL, and save it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Question | id, team, collection, name, source, kind, definition, chart | ids, text, id, enum, json, json | yes | kind: builder, sql |
| Builder | table, joins, filters, summarize, group_by, sort, limit | ids, list, list, list, list, list, int | builder | summarize: count, sum, avg, min, max, distinct, median |
| SQL | text, parameters | text, list of {name, type, default, required} | sql | ≤ 100,000 chars |
| Result | columns, rows, truncated, ran_at, duration_ms | lists, bool, time, int | yes | ≤ 2,000 rows shown; ≤ 1,000,000 downloaded |
| Cache | question, params_hash, result, expires_at | ids, text, json, time | no | per question TTL 0–24 h |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| QRY-1 | The builder makes one query from a table, filters, measures and groupings; the generated SQL can be viewed and turned into an SQL question. | given orders grouped by month with count, when "view SQL" is opened, then a GROUP BY query is shown |
| QRY-2 | Joins follow foreign keys automatically when a column of a linked table is picked; other joins are set by hand with the columns to match. | given orders and a filter on customers.country, when run, then orders join customers on customer_id |
| QRY-3 | Date groupings are minute, hour, day, week, month, quarter or year in the team's time zone (`@specfork/teams:TEAM-13`); weeks start on the team's first day of week. | given time zone Europe/Berlin and an order at 23:30 UTC on 31 March, when grouped by day, then it counts on 1 April |
| QRY-4 | Filters on dates accept relative ranges (previous 30 days, this month, next quarter) that move with the current date. | given "previous 7 days" saved, when run a week later, then it covers the new 7 days |
| QRY-5 | SQL parameters `{{name}}` become typed inputs (text, number, date, field filter) and are passed as bound values, never pasted into the SQL text. | given a text parameter "x' OR 1=1", when run, then it is compared as a literal string |
| QRY-6 | Optional SQL parts `[[AND status = {{status}}]]` are dropped when their parameter is empty. | given status empty, when run, then the clause is left out |
| QRY-7 | Queries stop after 5 minutes with `query_timeout`, and a user can cancel a running query, which cancels it in the database. | given a query running 6 minutes, when the limit hits, then it is cancelled with query_timeout |
| QRY-8 | Results show up to 2,000 rows with a "results truncated" note; downloads as CSV or spreadsheet allow up to 1,000,000 rows. | given 5,000 rows, when shown, then 2,000 rows and the truncated note appear |
| QRY-9 | With a cache TTL, a repeat run with the same parameters within the TTL returns the cached result marked with its age. | given TTL 1 h and a run 10 min ago, when run again, then it shows "updated 10 minutes ago" without querying |
| QRY-10 | Saved questions keep a revision history; reverting restores the definition and chart settings. | given 3 revisions, when reverted to the first, then a 4th revision equal to the first is added |

## Examples

- orders by month, count → GROUP BY month
- 23:30 UTC 31 March, Berlin → counted on 1 April
- "x' OR 1=1" as parameter → literal string
- 5,000 rows → 2,000 shown, truncated
