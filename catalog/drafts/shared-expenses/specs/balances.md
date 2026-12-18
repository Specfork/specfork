# Balances

**Status:** Draft · **Prefix:** BAL

## Purpose

Show who owes whom, settle with as few payments as possible, and cope with currencies.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Balance | group, member, currency, amount | ids, text, Money | yes | positive = is owed |
| Settlement | id, group, from, to, amount, currency, date, method | ids, id, id, Money, text, date, enum | yes | method: cash, bank, payment app, other |
| Debt | group, from, to, amount | ids, id, id, Money | yes | suggested payments |
| Rate | from, to, rate, date | text, text, number, date | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BAL-1 | A member's balance in a group is the sum of their effects over all expenses and settlements, per currency; all balances in a group add up to 0. | given expenses giving Ana +60, Ben −30, Cai −30, when shown, then they add up to 0 |
| BAL-2 | Without simplifying, debts are shown pairwise between the people in each expense; with simplify on, they are replaced by at most n−1 payments that settle every balance. | given Ana owes Ben 10 and Ben owes Cai 10 with simplify on, when shown, then Ana owes Cai 10 |
| BAL-3 | Recording a settlement moves the amount from debtor to creditor and notifies the receiver. | given Ben pays Ana 30, when recorded, then Ben's balance is 0 |
| BAL-4 | Expenses in another currency count in that currency; members can convert all balances into one currency at the current rate, which is recorded as a settlement pair. | given balances in EUR and USD, when converted to EUR, then only EUR balances remain |
| BAL-5 | The overall balance across groups shows per person what the user owes or is owed in total. | given Ana owes Ben 10 in one group and Ben owes Ana 4 in another, when totals show, then Ana owes Ben 6 |
| BAL-6 | Members can be removed only when their balance is 0. | given Ben with a balance of −5, when removed, then the error is `balance_not_zero` |
| BAL-7 | A group exports as CSV with every expense, each member's share and running balances. | given 12 expenses, when exported, then 12 rows with member columns are written |
| BAL-8 | Reminders to people who owe can be sent from the app, at most once a day per person. | given a reminder sent today, when sent again, then it is refused until tomorrow |

## Examples

- Ana → Ben 10, Ben → Cai 10, simplified → Ana → Cai 10
- Ben pays Ana 30 → Ben at 0
- −10 and +4 across groups → owes 6
- balance −5, remove → `balance_not_zero`
