# Lifecycle

**Status:** Draft · **Prefix:** LIFE

## Purpose

Look after assets from purchase to disposal: licences, upkeep, value and audits.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Licence | id, team, product, seats, key, expires_on, cost, assigned | ids, text, int, encrypted, date, Money, list | yes | assigned to people or assets |
| Maintenance | asset, kind, scheduled_on, done_on, cost, supplier, notes | ids, enum, date, date, Money, id, text | no | kind: repair, upgrade, inspection |
| Depreciation | id, name, months, method | ids, text, int, enum | yes | method: straight_line |
| Audit | id, location, expected, scanned, status | ids, id, list, list, enum | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LIFE-1 | Licences count used and free seats; assigning beyond the seat count is refused. | given 10 seats all used, when an 11th is assigned, then the error is `no_free_seats` |
| LIFE-2 | Licence keys are stored encrypted and shown only to admins. | given a member, when the licence opens, then the key is hidden |
| LIFE-3 | Licence expiries, warranty ends and scheduled maintenance notify admins 30 days ahead. | given a warranty ending in 30 days, when the check runs, then admins are notified |
| LIFE-4 | Straight-line depreciation gives the current value = cost × (1 − months since purchase ÷ months), not below 0. | given cost 1,200 over 36 months, 12 months ago, when computed, then the value is 800 |
| LIFE-5 | An audit of a location lists expected assets; scanning confirms them, and missing or unexpected assets are reported. | given 20 expected and 18 scanned, when finished, then 2 are reported missing |
| LIFE-6 | Reports show assets by status, location, category and holder, total value, and maintenance costs, exportable as CSV. | given a report by location, when run, then each location shows its count and value |

## Examples

- 11th seat of 10 → `no_free_seats`
- warranty in 30 days → admins notified
- 1,200 over 36 months after 12 → 800
- 18 of 20 scanned → 2 missing
