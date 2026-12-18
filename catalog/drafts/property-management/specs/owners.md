# Owners

**Status:** Draft · **Prefix:** OWN

## Purpose

Show owners what their properties earn and pay them their share.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Owner | id, team, name, email, payout_account | ids, text, email, encrypted | yes | — |
| ManagementFee | property, kind, value | ids, enum, number | yes | kind: percent_of_rent_collected, fixed_monthly |
| Statement | owner, month, income, expenses, fees, reserve, net, file | ids, month, Money, Money, Money, Money, Money, PDF | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| OWN-1 | Monthly statements per owner list rent collected, expenses billed to the owner, management fees, a held reserve, and the net, split by the owner's share. | given rent 2,000, expenses 300, fee 8 % (160) and no reserve, when the statement runs, then net is 1,540 |
| OWN-2 | Owners with several properties get one statement with a section per property. | given 2 properties, when the statement runs, then it has 2 sections |
| OWN-3 | Net amounts are paid out to owners after the statement is approved; payouts are recorded. | given an approved statement, when paid out, then the payout is recorded |
| OWN-4 | Owners see statements, documents and open maintenance in their portal. | given an owner portal, when opened, then the latest statement is shown |
| OWN-5 | Reports show rent roll, vacancies, overdue balances and income and expenses per property, exportable as CSV. | given 2 vacant of 10 units, when the vacancy report runs, then 20 % vacancy shows |

## Examples

- 2,000 − 300 − 160 → 1,540
- 2 properties → 2 sections
- approved → paid out
- 2 of 10 vacant → 20 %
