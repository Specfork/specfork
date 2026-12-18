# Dashboards

**Status:** Draft · **Prefix:** DASH

## Purpose

Put questions side by side, filter them together, and share the result.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Dashboard | id, team, collection, name, description, tabs | ids, text, text, list | yes | ≤ 10 tabs |
| Card | dashboard, tab, question or text, x, y, w, h | ids, id or Markdown, ints | yes | 24-column grid; ≤ 100 cards |
| DashFilter | dashboard, name, type, default, mappings | ids, text, enum, value, list of {card, column or parameter} | no | type: date, category, number, text, id |
| Collection | id, team, parent, name | ids, text | yes | folders for questions and dashboards; access per group: none, view, curate |
| PublicLink | target, token, enabled | ids, text, bool | no | token ≥ 128 random bits |
| Embed | dashboard, locked_params, secret | ids, map, encrypted | no | signed tokens expire ≤ 24 h |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DASH-1 | Cards sit on a 24-column grid, are dragged and resized, and stack into one column on narrow screens. | given a 375 px wide screen, when the dashboard opens, then cards show one per row |
| DASH-2 | A dashboard filter is mapped to a column or parameter in each card; changing it reruns every mapped card, and unmapped cards show no change. | given a date filter mapped to 3 of 4 cards, when set to last month, then 3 cards rerun |
| DASH-3 | Filter values are kept in the URL, so a link opens with the same filters. | given region=EU in the URL, when opened, then the region filter shows EU |
| DASH-4 | Cards load in parallel, each showing its own loading state and error; one failing card doesn't stop the others. | given one card's query failing, when the dashboard loads, then the other cards show results |
| DASH-5 | Auto-refresh reruns every card at a chosen interval (1 min to 1 h) while the dashboard is open. | given refresh 5 min, when 5 minutes pass, then the cards rerun |
| DASH-6 | Collections set access per group; a person who can't see a card's question or source sees "no access" in that card only. | given Ben without access to source Finance, when he opens a dashboard with one Finance card, then only that card shows no access |
| DASH-7 | A public link shows a dashboard read-only to anyone without signing in; filters work but nobody can see the SQL; turning it off breaks the link at once. | given a public link turned off, when opened, then the response is not found |
| DASH-8 | Signed embedding shows a dashboard inside another app; the host app signs a token that fixes locked parameters (for example customer id), which the viewer can't change. | given a token locking customer = 7, when the viewer edits the URL to 8, then results still show customer 7 |
| DASH-9 | A dashboard exports as PDF or PNG of the current tab with the current filters. | given filters set, when exported as PDF, then the PDF shows the filtered cards |

## Examples

- date filter mapped to 3 of 4 cards → 3 rerun
- 375 px screen → one card per row
- token locks customer 7 → URL change ignored
- one failing card → others still load
