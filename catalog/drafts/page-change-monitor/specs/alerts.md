# Alerts

**Status:** Draft · **Prefix:** ALRT

## Purpose

Tell people about real changes in the way they want, and tell them when watching breaks.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| AlertTarget | watch, kind, address | ids, enum, text | yes | kind: email, push, chat webhook, webhook |
| Alert | watch, version, sent_at, targets | ids, time, list | yes | — |
| QuietHours | user, from, to, timezone | ids, time, time, tz | no | alerts are held and sent after |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ALRT-1 | A change that meets the watch's conditions sends one alert to each target, with the watch name, link, the change summary and a link to the diff. | given 2 targets, when a change alerts, then each gets one alert |
| ALRT-2 | Email alerts include the diff inline with added and removed text marked. | given an email alert, when opened, then the added and removed text show inline |
| ALRT-3 | Webhook alerts send JSON with watch id, URL, time, old and new text per `@specfork/webhooks`. | given a webhook target, when a change alerts, then the JSON contains old and new text |
| ALRT-4 | Several changes of one watch within 10 minutes are sent as one alert. | given two changes 3 minutes apart, when alerted, then one alert covers both |
| ALRT-5 | After 3 failed checks in a row the user is told the watch has an error, once, and again when it recovers. | given 3 failures, when the third fails, then one error alert is sent |
| ALRT-6 | Alerts during quiet hours are held and sent together when they end. | given quiet hours 22:00–07:00 and a change at 23:00, when 07:00 comes, then the alert is sent |

## Examples

- 2 targets → 2 alerts
- two changes 3 minutes apart → one alert
- 3 failures → one error alert
- change at 23:00, quiet until 07:00 → sent at 07:00
