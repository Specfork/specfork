# Delivery

**Status:** Draft · **Prefix:** DLV

## Purpose

Bring results to people without them opening the app: scheduled emails and alerts.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Subscription | id, target, recipients, schedule, filters, format, enabled | ids, list of users or emails, cron, map, enum, bool | yes | format: inline, pdf, csv; ≤ 50 recipients |
| Alert | id, question, condition, threshold, frequency, recipients, only_once | ids, enum, number, enum, list, bool | yes | condition: above, below, has_rows, no_rows; frequency: hourly, daily, weekly |
| DeliveryLog | subscription or alert, at, status, error | ids, time, enum, text | yes | last 100 kept |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DLV-1 | A dashboard subscription runs every card with the chosen filter values at the scheduled time, in the team's time zone, and emails the results. | given Mondays 08:00, when Monday 08:00 comes, then recipients get the dashboard by email |
| DLV-2 | Results are run with the subscription creator's access; recipients outside the team are allowed only if admins allow external recipients. | given external recipients off, when an outside email is added, then the error is `external_recipients_off` |
| DLV-3 | An option skips sending when every card is empty. | given skip-if-empty and no rows, when it runs, then no email is sent and the log says skipped |
| DLV-4 | Alerts check a question's result on their frequency; above or below compares the first number of the last row (or the goal line) with the threshold. | given alert above 100 and a result of 120, when checked, then the alert is sent |
| DLV-5 | With `only_once` the alert turns off after it fires once; otherwise it fires on every check that matches. | given only once, when it fires, then it is disabled afterwards |
| DLV-6 | Every email has a link to unsubscribe that person from that subscription or alert. | given Ben clicks unsubscribe, when the next run comes, then Ben isn't emailed |
| DLV-7 | Failed deliveries are logged and the creator is notified after 3 failures in a row. | given 3 failed runs, when the third fails, then the creator gets a notification |
| DLV-8 | Deleting a question or dashboard deletes its subscriptions and alerts and tells their recipients once. | given a dashboard with a subscription, when deleted, then recipients get one "subscription removed" email |

## Examples

- Mondays 08:00 → dashboard emailed
- alert above 100, result 120 → sent
- empty results, skip on → not sent
- 3 failures → creator notified
