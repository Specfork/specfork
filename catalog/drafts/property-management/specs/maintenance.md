# Maintenance

**Status:** Draft · **Prefix:** MNT

## Purpose

Get repairs reported, assigned and done, with everyone kept informed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Request | id, unit, tenant, title, description, photos, priority, permission_to_enter, status | ids, id, text, text, images, enum, bool, enum | yes | priority: low, normal, urgent; status: new, assigned, in_progress, done, closed |
| WorkOrder | request, assignee, vendor, scheduled_on, cost, bill_to, notes | ids, id, id, date, Money, enum, text | no | bill_to: owner, tenant, company |
| Vendor | id, team, name, trade, email, phone | ids, text, text, email, text | no | — |
| Inspection | unit, kind, date, checklist, photos | ids, enum, date, list, images | no | kind: move_in, move_out, periodic |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MNT-1 | Tenants submit requests with photos from the portal; urgent requests notify the on-duty manager at once. | given an urgent leak request, when submitted, then the manager is notified at once |
| MNT-2 | Managers turn requests into work orders for staff or vendors, who get the details, the tenant's permission to enter and contact. | given a work order to a plumber, when sent, then the vendor gets the details |
| MNT-3 | Tenants see their request's status and are notified when it is scheduled and done. | given status done, when saved, then the tenant is notified |
| MNT-4 | Work order costs are billed to the owner, the tenant or the company, as set, and appear on their ledger or statement. | given 200 billed to the owner, when the statement runs, then it shows −200 |
| MNT-5 | Inspections use a checklist per room with photos, and move-in and move-out inspections can be compared side by side. | given both inspections, when compared, then each room shows both photos |

## Examples

- urgent leak → manager notified at once
- work order → vendor gets details
- done → tenant notified
- 200 to owner → on statement
