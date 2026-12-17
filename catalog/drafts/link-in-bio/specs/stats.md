# Stats

**Status:** Draft · **Prefix:** STAT

## Purpose

Show the owner how many people visit and what they click, without tracking the visitors.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| View | page, at, country, referrer_host, device, unique | ids, time, text, text, enum, bool | yes | no IP stored; kept 2 years |
| Click | page, item, at, country, referrer_host, device | ids, time, text, text, enum | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| STAT-1 | Every page view and link click is counted with time, country, referrer host and device; bots and preview fetchers are left out. | given a preview fetcher loading the page, when counted, then views don't change |
| STAT-2 | Unique visitors are counted once per day with a daily rotating hash that is deleted after the day. | given one visitor loading the page 4 times today, when counted, then unique is 1 |
| STAT-3 | Click-through rate per link = clicks ÷ views for the chosen range. | given 200 views and 30 clicks on a link, when shown, then its rate is 15 % |
| STAT-4 | Stats show for the last 7, 28 and 90 days or a custom range, with top referrers, countries and devices. | given last 7 days, when shown, then each day has its views and clicks |
| STAT-5 | Links send clicks through the page's own redirect so they are counted even when scripts are off. | given scripts disabled, when a link is clicked, then the click is counted |
| STAT-6 | Stats export as CSV per day and per link. | given a 7-day export, when opened, then it has 7 rows per link |

## Examples

- preview fetcher → not counted
- 4 loads by one visitor today → unique 1
- 30 clicks / 200 views → 15 %
- scripts off → click counted
