# Watches

**Status:** Draft · **Prefix:** WATCH

## Purpose

Say what to watch and how often, and fetch it the same way every time.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Watch | id, user, url, name, selector, mode, interval_min, render, status | ids, url, text, css or xpath, enum, int, enum, enum | yes | mode: text, visual, html; interval 5–43,200 min; render: plain, browser; status: active, paused, error |
| Steps | watch, actions | ids, list of {kind, target, value} | no | kind: click, type, wait_ms, scroll; ≤ 10 |
| Fetch | watch, at, status_code, duration_ms, content_hash, screenshot | ids, time, int, int, hex, image | yes | last 100 kept |
| Quota | user, checks_per_month | ids, int | yes | per plan |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| WATCH-1 | A watch checks a whole page or only the part matched by a CSS or XPath selector, picked by clicking on the page in a visual selector. | given a price element clicked, when saved, then the watch's selector matches only that element |
| WATCH-2 | Checks run on the interval with up to 10 % random spread so many watches don't hit a site at once. | given interval 60 min, when checks run, then gaps fall between 54 and 66 minutes |
| WATCH-3 | Browser rendering runs page scripts and waits for the network to be idle (max 30 s) before reading; plain fetching reads the HTML as served. | given a page that fills its price by script, when rendered in browser mode, then the price is read |
| WATCH-4 | Steps run before reading, for example closing a cookie banner or typing a search. | given steps "click #accept", when checked, then the banner is gone in the screenshot |
| WATCH-5 | If the selector matches nothing, the check reports `selector_not_found` instead of a change. | given the element removed from the page, when checked, then the status is error with selector_not_found |
| WATCH-6 | Fetches never reach private or loopback addresses and identify themselves with the app's user agent. | given a URL resolving to 192.168.1.1, when added, then it is refused |
| WATCH-7 | Each check counts against the monthly quota; at 100 % watches pause until the next month, with a warning at 80 %. | given the quota reached, when the next check is due, then the watch is paused with "quota reached" |
| WATCH-8 | Watches can be checked on demand, duplicated and grouped with labels. | given "check now", when clicked, then a check runs within 30 s |

## Examples

- price element clicked → selector for that element only
- interval 60 → 54–66 min gaps
- element gone → `selector_not_found`
- quota reached → paused
