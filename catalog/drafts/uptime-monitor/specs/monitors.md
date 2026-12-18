# Monitors

**Status:** Draft · **Prefix:** MON

## Purpose

What is checked, how often, and what counts as up.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Monitor | id, team, name | ids, text | yes | name 1–100 chars |
| Monitor | type | enum | yes | http, keyword, tcp, ping, dns, ssl, heartbeat |
| Monitor | target | text | yes | URL for http, keyword, ssl; host:port for tcp; host for ping, dns |
| Monitor | interval_s | int | yes | 30–86,400, default 300 |
| Monitor | timeout_s | int | yes | 1–60, default 30 |
| Monitor | confirm_failures | int | yes | 1–10, default 2 |
| Monitor | paused | bool | yes | default false |
| Http | method, headers, body, expected_status, follow_redirects | enum, map, text, ranges, bool | http, keyword | expected default 200–399; follow default true |
| Keyword | keyword, mode, case_sensitive | text, enum, bool | keyword | mode: present, absent |
| Dns | record_type, expected | enum, list | dns | A, AAAA, CNAME, MX, TXT, NS |
| Ssl | warn_days | int | ssl | 1–90, default 14 |
| Heartbeat | token, grace_s | text, int | heartbeat | token ≥ 128 random bits; grace 0–86,400 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MON-1 | An http check is up when the response arrives within the timeout with a status in `expected_status`; redirects are followed up to 5 when on. | given expected 200–399 and a 503 response, when checked, then the result is down with "status 503" |
| MON-2 | A keyword check also requires the keyword to be present (or absent, per mode) in the response body, case-insensitive unless set. | given mode present, keyword "OK", body "status: ok", when checked, then it is up |
| MON-3 | A tcp check is up when a connection opens within the timeout; ping is up when at least 1 of 3 echo requests is answered. | given a closed port, when checked, then the result is down with "connection refused" |
| MON-4 | A dns check is up when the record set returned equals the `expected` set (order ignored); empty `expected` only requires an answer. | given expected A [1.2.3.4] and answer [1.2.3.4, 5.6.7.8], when checked, then it is down |
| MON-5 | An ssl check is down when the certificate is invalid, expired or for another host, and raises a warning (not down) when it expires within `warn_days`. | given a certificate expiring in 10 days and warn_days 14, when checked, then a warning is raised and the monitor stays up |
| MON-6 | A heartbeat monitor is up while its URL `/ping/<token>` is called at least once per `interval_s + grace_s`; calling `/ping/<token>/fail` reports down at once. | given interval 3,600 and grace 300, when no ping came for 3,901 s, then the monitor is down |
| MON-7 | Checks start at the monitor's interval, spread so that monitors with the same interval don't all fire in the same second. | given 60 monitors with interval 60 s, when scheduled, then at most 2 start in any one second |
| MON-8 | Pausing stops checks and alerts; paused time counts as neither up nor down ([CHK-5](checks.md)). | given a monitor paused for 1 day of 30, when uptime is computed, then that day is excluded |
| MON-9 | Monitors never target loopback or link-local addresses; private ranges are allowed only when the operator enables it. | given target http://127.0.0.1, when saved, then the error is `blocked_target` |
| MON-10 | Team permission rows (`@specfork/teams:TEAM-10`): read monitors member+ (viewer too), create and edit member+, delete admin+. | given a viewer, when they create a monitor, then the error is `forbidden` |

## Examples

- expected 200–399, got 503 → down "status 503"
- keyword "OK" present, body "status: ok" → up
- dns expected [1.2.3.4], answer [1.2.3.4, 5.6.7.8] → down
- heartbeat interval 3,600 + grace 300, silent 3,901 s → down
