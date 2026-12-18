# Leases

**Status:** Draft · **Prefix:** LSE

## Purpose

Know which units are let, to whom, on what terms, and until when.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Property | id, team, name, address, owners, kind | ids, text, address, list of {owner, share}, enum | yes | owner shares add up to 100 % |
| Unit | id, property, name, bedrooms, size_m2, market_rent, status | ids, text, int, number, Money, enum | yes | status: vacant, occupied, notice_given |
| Lease | id, unit, tenants, start, end, rent, due_day, deposit, status, document | ids, ids, date, date, Money, 1–28, Money, enum, file | yes | status: draft, active, ended |
| Application | unit, applicant, answers, documents, status | ids, id, map, files, enum | no | status: new, approved, declined |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LSE-1 | A unit can have only one active lease at a time; leases can't overlap on a unit. | given an active lease to 31 May, when a new one starts 15 May, then it is refused |
| LSE-2 | Activating a lease marks the unit occupied and starts rent charges ([RENT-1](rent.md)). | given a lease activated from 1 June, when saved, then the unit is occupied |
| LSE-3 | Leases ending in 60 days notify the manager to renew or end; a renewal makes a new lease from the end date with the new rent. | given a lease ending in 60 days, when the check runs, then the manager is notified |
| LSE-4 | Vacant units can be listed with a public application form; applications collect answers and documents for review. | given a listed unit, when someone applies, then the application shows as new |
| LSE-5 | Leases are signed electronically by tenants and stored with the lease. | given a lease sent for signing, when all tenants sign, then the signed file is stored |
| LSE-6 | Move-out records an inspection, deductions from the deposit with reasons, and the refund. | given a deposit of 1,000 and deductions of 150, when move-out closes, then 850 is refunded |

## Examples

- overlapping lease → refused
- activated → unit occupied
- ending in 60 days → notified
- deposit 1,000 − 150 → 850 refunded
