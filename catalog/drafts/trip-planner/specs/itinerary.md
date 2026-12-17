# Itinerary

**Status:** Draft · **Prefix:** ITIN

## Purpose

Lay out each day of a trip and see it on a map.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Trip | id, owner, name, destination, start, end, cover | ids, text, text, date, date, image | yes | ≤ 90 days |
| Day | trip, date, items | ids, date, list | yes | one per date in the trip |
| Place | id, name, lat, lng, address, category, opening_hours, source_id | ids, text, number, number, text, enum, json, text | yes | from a map data provider or entered by hand |
| Item | day, kind, place or booking, start_time, duration_min, note, position | ids, enum, id, time, int, text, index | yes | kind: place, booking, note |
| SavedPlace | trip, place, note | ids, id, text | no | ideas not yet on a day |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ITIN-1 | A trip has one day per date from start to end; changing the dates adds or removes days, moving items of removed days to the saved places list. | given a trip shortened by a day, when saved, then that day's places move to saved places |
| ITIN-2 | Places are found by search on the map and added to a day or the saved list; items reorder by drag. | given a museum dragged to day 2, when dropped, then it is on day 2 |
| ITIN-3 | The map shows each day's items in its own color with numbered pins in order. | given day 1 with 3 places, when the map opens, then pins 1–3 show in day 1's color |
| ITIN-4 | Travel time and distance between consecutive items show for walking, transit or driving, as chosen. | given walking chosen between two places, when shown, then the walking distance in km and time in minutes from the routing source are displayed |
| ITIN-5 | "Optimise route" reorders a day's places to the shortest path, keeping items with fixed times in place. | given 4 places without times, when optimised, then the total distance is the shortest order |
| ITIN-6 | Opening hours warn when an item is planned while the place is closed. | given a museum closed Mondays planned on a Monday, when shown, then a warning appears |
| ITIN-7 | The phone app keeps the trip, its places and its bookings for offline use, with the map area downloaded on request. | given flight mode, when the trip opens, then all days and bookings show |

## Examples

- shortened trip → day's places to saved list
- 3 places on day 1 → pins 1–3
- museum on closed Monday → warning
- flight mode → trip available
