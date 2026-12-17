# Reports

**Status:** Draft · **Prefix:** RPT

## Purpose

Answer product questions by clicking: how many, who drops out, who comes back, what they do next.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Report | id, project, kind, name, definition, board | ids, enum, text, json, id | yes | kind: trend, funnel, retention, paths |
| Metric | event, measure, filters | text, enum, list | yes | measure: total, unique_users, per_user_avg, sum_of_property, avg_of_property |
| Range | from, to, interval | dates, enum | yes | interval: hour, day, week, month |
| Breakdown | property | text | no | top 25 values, others as "Other" |
| Board | id, project, name, reports, layout | ids, text, list, json | no | ≤ 50 reports |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RPT-1 | A trend counts one or more metrics per interval in the project's time zone and compares with the previous period on request. | given signups per day for 7 days, when run, then 7 values are shown |
| RPT-2 | A funnel counts users who did step 1, then each later step in order, within a conversion window (default 7 days); conversion is shown per step and overall. | given 100 users did step 1 and 40 then step 2 within 7 days, when run, then step 2 conversion is 40 % |
| RPT-3 | Funnel order is strict by default (steps in that order, others may happen between); a step's filters can require the same property value as step 1 (for example same product id). | given step 2 must match product_id of step 1, when a user views A and buys B, then they don't convert |
| RPT-4 | Clicking a funnel step lists the users who converted or dropped there, and that list can be saved as a cohort. | given 60 users dropped at step 2, when "dropped" is clicked, then a list of 60 users shows |
| RPT-5 | Retention groups users by when they first did a start event and shows the share who did a return event in each later interval (day 1, 2, …, or week 1, 2, …). | given 50 users started on day 0 and 10 returned on day 7, when run, then day 7 shows 20 % |
| RPT-6 | Paths show the most common sequences of events after (or before) a chosen event, up to 5 steps, with counts per branch. | given start "Signed up", when run, then the most common next events and their counts are shown |
| RPT-7 | Any report can be broken down by one event or profile property and filtered by properties and cohorts. | given a breakdown by country, when run, then each of the top 25 countries is a series |
| RPT-8 | Reports over up to 1 billion events in the range answer within 10 s, or show progress and the partial result. | given a 90-day trend on a large project, when run, then it shows a result or progress within 10 s |
| RPT-9 | Reports are saved to boards shared with the team; board filters (date range, cohort) apply to every report on it. | given a board filter "last 30 days", when set, then every report on the board uses it |

## Examples

- 100 → 40 within 7 days → 40 %
- 50 started, 10 back on day 7 → 20 %
- breakdown by country → top 25 series
- board filter last 30 days → all reports follow
