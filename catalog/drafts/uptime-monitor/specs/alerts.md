# Alerts

**Status:** Draft · **Prefix:** ALR

## Purpose

Tell the right people when a monitor goes down and comes back, and stay quiet during maintenance.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Contact | id, team, kind, target, name | ids, enum, text, text | yes | kind: user (in-app and email via notifications), email, webhook |
| Contact | verified | bool | email | true after the address confirms a link |
| MonitorAlert | monitor, contact, notify_on | ids, set | yes | down, up, ssl_warning; default all |
| MonitorAlert | reminder_minutes | int | no | 0 (off, default) or 5–1,440 |
| Maintenance | id, team, monitors, start, end, recurrence | ids, list, time, time, rule | yes | recurrence: none, daily, weekly (days); in the team's time zone |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ALR-1 | When a monitor turns down, every contact on it with `down` gets one alert with monitor name, target, cause and start time; when it turns up, one alert with the outage duration. | given contact c on monitor m, when m is down 10:00–10:12, then c gets a down alert and an up alert "down 12 min" |
| ALR-2 | User contacts are notified through `@specfork/notifications` (types `monitor_down`, `monitor_up`, `ssl_warning`); email contacts get an email only once verified. | given an unverified email contact, when the monitor goes down, then no email is sent to it |
| ALR-3 | Webhook contacts and team subscriptions receive events through `@specfork/webhooks`: `monitor.down`, `monitor.up`, `monitor.ssl_warning`, `incident.opened`, `incident.closed`. | given a subscription to monitor.*, when a monitor goes down, then monitor.down and incident.opened are sent |
| ALR-4 | With `reminder_minutes` set, a down alert repeats every that many minutes while the incident stays open. | given reminder 30 and an outage of 70 min, when it ends, then the contact got 1 down alert, 2 reminders and 1 up alert |
| ALR-5 | During an active maintenance window, checks continue but no alerts are sent and no incidents open; the time is excluded from uptime ([CHK-5](checks.md)). | given maintenance 02:00–03:00 and a failure at 02:10, when checked, then no alert is sent and no incident opens |
| ALR-6 | A monitor still down when maintenance ends turns down at once and alerts as in ALR-1, with the incident starting at the window's end. | given a failing monitor through a window ending 03:00, when 03:00 passes, then an incident starts at 03:00 |
| ALR-7 | A weekly window applies on its days in the team time zone, following daylight-saving changes. | given a Sunday 02:00–03:00 window in Europe/Berlin, when the clocks change, then the window still starts at 02:00 local time |
| ALR-8 | A contact can be tested; the test sends a sample alert marked as a test and doesn't touch incidents. | given an email contact, when I send a test, then one email marked test arrives and no incident exists |

## Examples

- down 10:00–10:12 → down alert, then up alert "down 12 min"
- reminder 30, outage 70 min → down, reminder, reminder, up
- failure at 02:10 in window 02:00–03:00 → no alert, no incident
- still failing at window end 03:00 → incident from 03:00
