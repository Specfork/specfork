# Expenses

**Status:** Draft · **Prefix:** EXP

## Purpose

Record who paid what and how it is shared, exactly to the cent.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Group | id, name, kind, members, default_currency, simplify_debts | ids, text, enum, list, text, bool | yes | kind: home, trip, couple, other; ≤ 50 members |
| Member | group, user or name, email | ids, text, email | yes | non-users get an invite link |
| Expense | id, group, description, amount, currency, date, category, payers, split_method, shares, receipt, recurring | ids, text, Money, text, date, enum, map member→amount, enum, map, image, rule | yes | split: equal, exact, percent, shares, adjustment |
| Comment | expense, author, text | ids, text | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EXP-1 | Payers' amounts add up to the expense amount; one or several people can have paid. | given 90 paid by Ana 60 and Ben 30, when saved, then it is accepted |
| EXP-2 | Equal splits divide among the chosen members; leftover cents go one each to members in list order. | given 10.00 split 3 ways, when computed, then shares are 3.34, 3.33, 3.33 |
| EXP-3 | Exact splits must add up to the amount; percent splits to 100 %; shares split in proportion (2:1:1); adjustments add or subtract from an equal split. | given exact shares adding to 95 of 100, when saved, then the error says 5.00 is left |
| EXP-4 | Each member's effect = what they paid − their share; the sum of effects in an expense is 0. | given Ana paid 90 for 3 equal shares, when computed, then Ana +60, Ben −30, Cai −30 |
| EXP-5 | Recurring expenses (weekly, monthly, yearly) are added on their dates with the same split. | given monthly rent on the 1st, when 1 May comes, then the expense is added |
| EXP-6 | Receipt photos attach to expenses; categories group spending for totals by month and category. | given 3 food expenses in May, when the totals open, then food shows their sum |
| EXP-7 | Every add, edit and delete notifies the members involved, is shown in the group activity, and can be undone by restoring a deleted expense. | given a deleted expense, when restored, then balances return to before |
| EXP-8 | Expenses added offline sync when back online. | given an expense added offline, when online, then the group sees it |

## Examples

- 10.00 three ways → 3.34, 3.33, 3.33
- Ana paid 90 for 3 → +60, −30, −30
- exact shares 95 of 100 → 5.00 left
- deleted then restored → balances as before
