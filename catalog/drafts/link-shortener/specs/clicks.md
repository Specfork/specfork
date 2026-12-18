# Clicks

**Status:** Draft · **Prefix:** CLK

## Purpose

Count clicks and show where they come from, without tracking people.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Click | link, at, country, city, referrer_host, device, os, browser, bot, qr | ids, time, text, text, text, enum, text, text, bool, bool | yes | no IP or full referrer stored; kept 2 years |
| DailyCount | link, day, clicks, unique | ids, date, int, int | yes | unique by a daily rotating hash |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CLK-1 | Every redirect records a click with time, country and city from the IP, referrer host, device, OS and browser; the IP itself is discarded. | given a click, when stored, then no IP field exists |
| CLK-2 | Clicks from known bots and link-preview fetchers are marked bot and left out of stats by default. | given a chat app's preview fetcher, when it hits a link, then the click is marked bot |
| CLK-3 | Unique clicks count each visitor once per link per day using a hash of IP, user agent and a daily salt that is deleted after the day. | given one person clicking 3 times today, when counted, then unique is 1 |
| CLK-4 | QR scans are counted apart from link clicks (the QR encodes a marker parameter that is removed before redirecting). | given a QR scan, when recorded, then qr is true and the target has no marker |
| CLK-5 | Stats per link, per tag or for all links show clicks over time and top countries, referrers, devices and browsers for a chosen range. | given last 30 days, when shown, then a chart and top lists appear |
| CLK-6 | Stats export as CSV, and a link's stats page can be shared publicly by a secret URL. | given a public stats URL, when opened, then the stats show without sign-in |
| CLK-7 | Recording a click never delays the redirect. | given the stats store down, when a link is visited, then it still redirects |

## Examples

- click → country stored, IP not
- preview fetcher → bot
- 3 clicks today by one person → unique 1
- stats store down → redirect still works
