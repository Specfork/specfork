# Changes

**Status:** Draft · **Prefix:** CHG

## Purpose

Let staff say when they can work and trade shifts, without managers losing control.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Availability | staff, weekday or date, from, to, kind | ids, weekday or date, time, time, enum | yes | kind: available, unavailable, preferred |
| TimeOff | staff, start, end, kind, status, approver | ids, time, time, enum, enum, id | no | status: pending, approved, declined |
| SwapRequest | shift, from_staff, to_staff, status | ids, id, id, enum | no | status: offered, accepted, approved, declined |
| OpenShiftClaim | shift, staff, status | ids, id, enum | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHG-1 | Staff set recurring weekly availability and one-off exceptions; managers see it on the grid while planning. | given Ben unavailable Mondays, when the grid shows Monday, then Ben's row is shaded |
| CHG-2 | Time-off requests go to managers for approval; approved time off blocks scheduling and shows on the grid. | given approved time off, when Ana is assigned then, then it is refused unless forced |
| CHG-3 | A staff member offers a shift to a colleague with the same role; when the colleague accepts, a manager approves (or it applies directly if approval is off). | given Ana offers her shift to Ben and he accepts, when approved, then the shift is Ben's |
| CHG-4 | Swaps that would create a conflict for the taker (overlap, max hours) are refused. | given Ben already working then, when he accepts, then the error is `conflict` |
| CHG-5 | Open shifts are offered to qualified staff, who claim them; the first approved claim gets the shift. | given 2 claims, when the manager approves one, then the other is declined |
| CHG-6 | Dropping a shift turns it into an open shift only with manager approval, and the holder stays on it until then. | given Ana drops a shift, when not yet approved, then she still holds it |

## Examples

- Ben unavailable Monday → shaded
- approved time off → assignment refused
- swap accepted and approved → Ben's
- Ben already working → `conflict`
