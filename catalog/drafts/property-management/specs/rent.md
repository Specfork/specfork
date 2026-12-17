# Rent

**Status:** Draft · **Prefix:** RENT

## Purpose

Charge rent on time, take it easily, and keep each tenant's account exact.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Charge | lease, kind, amount, due_on, description | ids, enum, Money, date, text | yes | kind: rent, deposit, late_fee, utility, other |
| Payment | lease, amount, method, received_on, reference | ids, Money, enum, date, text | yes | method: online, bank_transfer, cash, cheque |
| LateFeeRule | team, grace_days, kind, amount | ids, int, enum, number | no | kind: fixed, percent |
| Ledger | lease, entries, balance | ids, list, Money | yes | computed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RENT-1 | Rent is charged automatically on the lease's due day each month; a first or last partial month is prorated by days. | given rent 900 and a lease starting 16 June (30 days), when charged, then June's charge is 450 |
| RENT-2 | Tenants pay in the portal by card or bank debit through `@specfork/payments`, or set up automatic payment on the due day. | given autopay on, when the due day comes, then the rent is paid automatically |
| RENT-3 | Payments apply to the oldest open charges first. | given open charges of 50 (old fee) and 900 (rent), when 900 is paid, then the fee is cleared and 50 of rent stays open |
| RENT-4 | A rent balance still open after the grace days gets the late fee once per month and a notice to the tenant. | given grace 5 days and rent open on day 6, when the check runs, then the late fee is charged |
| RENT-5 | Tenants are reminded 3 days before rent is due and on the due day if unpaid. | given rent due on the 1st, when the 28th of the prior month comes, then the tenant is reminded |
| RENT-6 | The ledger lists charges and payments with a running balance, for the tenant in the portal and for staff. | given 3 charges and 2 payments, when the ledger opens, then 5 entries with the balance show |
| RENT-7 | Deposits are held as a liability, separate from rent income, until refunded or applied at move-out. | given a deposit received, when reports run, then it isn't counted as income |

## Examples

- 900 from 16 June → 450
- 900 paid against 50 + 900 → 50 left on rent
- open on day 6, grace 5 → late fee
- deposit → not income
