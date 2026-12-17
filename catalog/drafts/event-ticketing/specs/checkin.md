# Check-in

**Status:** Draft · **Prefix:** CHK

## Purpose

Let people in fast at the door, and only once, even with a poor connection.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| CheckIn | ticket, at, device, gate, by | ids, time, id, text, id | yes | — |
| Gate | event, name, ticket_types | ids, text, ids | no | which types may enter here |
| ScannerDevice | id, event, staff, last_sync | ids, id, time | yes | staff role: check-in only |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHK-1 | Scanning a valid ticket's QR code marks it checked in and shows the attendee name and type in green within 300 ms. | given a valid ticket, when scanned, then green with name and type shows |
| CHK-2 | Scanning a ticket already checked in shows red with when and where it was first scanned. | given a ticket scanned at 19:02 at Gate A, when scanned again, then red "already checked in 19:02, Gate A" shows |
| CHK-3 | Void, refunded, wrong-event or wrong-session tickets show red with the reason. | given a refunded ticket, when scanned, then red "refunded" shows |
| CHK-4 | Scanner phones download the ticket list and keep working offline; check-ins sync when back online, and a ticket checked in on two offline devices keeps the earliest time and flags the second. | given two offline scanners scanning one ticket, when both sync, then the earliest counts and the other is flagged |
| CHK-5 | Gates accept only their ticket types. | given Gate VIP accepts VIP only, when a general ticket is scanned there, then red "wrong gate" shows |
| CHK-6 | Staff can also find attendees by name and check them in by hand, and undo a check-in. | given a search for "Silva", when found and checked in, then the ticket is checked in |
| CHK-7 | A live counter shows checked-in versus sold per session and gate. | given 120 of 200 checked in, when the dashboard opens, then it shows 120 / 200 |
| CHK-8 | Check-in devices are added by a one-time code and can only check in; they can't see payments or export data. | given a check-in device, when it requests the attendee export, then the error is `forbidden` |

## Examples

- valid → green with name
- second scan → red with first time and gate
- offline duplicate → earliest wins, second flagged
- general ticket at VIP gate → "wrong gate"
