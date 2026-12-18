# Floor

**Status:** Draft · **Prefix:** FLR

## Purpose

Run the night at the host stand: who sits where, and which table frees up next.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Table | id, restaurant, area, name, min_seats, max_seats, x, y, shape, bookable_online | ids, text, text, int, int, number, number, enum, bool | yes | — |
| Combination | restaurant, tables, min_seats, max_seats | ids, ids, int, int | no | tables that can be joined |
| TableState | table, status, reservation, since | ids, enum, id, time | yes | status: free, reserved_soon, seated, ordered, dessert, paid, dirty |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FLR-1 | The floor plan shows each table with its state and the next reservation; the timeline view shows reservations per table over the shift. | given a table with a 20:00 booking, when 19:30 comes, then it shows reserved soon |
| FLR-2 | Booking assigns the smallest table or combination that fits; staff can move a reservation to another table by drag, with a warning if it is too small or overlaps. | given parties of 2 and a free 2-seat and 4-seat table, when booked, then the 2-seat table is used |
| FLR-3 | Seating a reservation sets the table seated and starts its timer; staff move the table through ordered, dessert and paid; clearing frees it. | given a table set to paid then cleared, when done, then it is free |
| FLR-4 | Tables seated longer than the booked duration are highlighted, and later reservations they affect are flagged. | given a table 20 minutes over, when shown, then it is highlighted |
| FLR-5 | Tables can be blocked from online booking for a shift (for walk-ins or VIPs). | given table 7 blocked tonight, when guests search, then table 7 is not used |
| FLR-6 | Several host devices stay in step within 2 s. | given a table seated on one tablet, when another tablet looks, then it shows seated within 2 s |

## Examples

- 19:30 before a 20:00 booking → reserved soon
- party of 2 → 2-seat table
- paid + cleared → free
- 20 minutes over → highlighted
