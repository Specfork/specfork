# Moves

**Status:** Draft · **Prefix:** MOVE

## Purpose

Explain every change in stock, and check stock against reality.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Move | id, team, item, from_location, to_location, quantity, kind, reference, unit_cost, by, at | ids, id, id, id, number, enum, text, Money, id, time | yes | kind: receipt, transfer, sale, adjustment, count, return |
| Count | id, location, items, status, started_by, counted | ids, id, list, enum, id, map | no | status: open, review, applied |
| Lot | item, number, expires_on | ids, text, date | no | lots or serial numbers when tracked |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MOVE-1 | Stock changes only through moves; each move records item, quantity, from and to locations, kind, who and when. | given 5 units moved from A to B, when the history opens, then the move is listed |
| MOVE-2 | Moves that would make available stock negative are refused unless the team allows negative stock. | given 3 available, when 5 are moved out, then the error is `insufficient_stock` |
| MOVE-3 | Adjustments need a reason (damaged, lost, found, correction). | given an adjustment without a reason, when saved, then it is refused |
| MOVE-4 | A stock count lists expected quantities per location, takes counted quantities (by scanning or typing), shows differences for review, and applies them as count moves. | given expected 10 and counted 8, when applied, then a −2 count move is recorded |
| MOVE-5 | Items sold or moved during an open count are accounted for when the count is applied. | given 1 sold after counting 8, when applied, then on hand ends at 7 |
| MOVE-6 | Stock value uses moving average cost, updated by each receipt's unit cost. | given 10 at 5 and 10 received at 7, when averaged, then the cost is 6 |
| MOVE-7 | Lot or serial tracked items require the lot or serial on every move; lots near expiry show in a report. | given a lot expiring in 20 days, when the report runs with 30 days, then it is listed |

## Examples

- 5 from A to B → logged
- 5 out of 3 → `insufficient_stock`
- expected 10, counted 8 → −2
- 10 at 5 + 10 at 7 → average 6
