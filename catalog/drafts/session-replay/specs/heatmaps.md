# Heatmaps

**Status:** Draft · **Prefix:** HEAT

## Purpose

Show where everyone clicked and how far they read, page by page.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Heatmap | site, url_pattern, kind, device, range, sessions | ids, text, enum, enum, range, int | yes | kind: click, move, scroll; device: desktop, tablet, phone |
| ClickPoint | heatmap, selector, x_pct, y_pct, count | ids, css, number, number, int | yes | position relative to the element |
| ScrollDepth | heatmap, depth_pct, reached | ids, 0–100, percent | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| HEAT-1 | A heatmap adds up all sessions that visited pages matching a URL pattern (exact, starts with, or with wildcards) in a date range, per device type. | given pattern /product/*, when built, then all product pages count together |
| HEAT-2 | Clicks are placed relative to the element clicked, so they stay on it when layouts differ between screen sizes of one device type. | given clicks on a button on two widths, when shown, then both are on the button |
| HEAT-3 | The click map lists the most clicked elements with counts and share of clicks. | given 300 of 1,000 clicks on "Buy", when shown, then Buy reads 30 % |
| HEAT-4 | The scroll map colors the page by the share of visitors who reached each depth and shows the average fold. | given 1,000 visitors and 400 reaching 50 % depth, when shown, then 50 % reads 40 % |
| HEAT-5 | Heatmaps draw over a snapshot of the page taken from a recorded session, which the user can change to another. | given a newer snapshot chosen, when shown, then the overlay draws on it |
| HEAT-6 | Heatmaps need at least 30 sessions; fewer shows a "not enough data" notice. | given 12 sessions, when built, then "not enough data" shows |

## Examples

- /product/* → all product pages together
- 300 of 1,000 on Buy → 30 %
- 400 of 1,000 reach half → 40 %
- 12 sessions → not enough data
