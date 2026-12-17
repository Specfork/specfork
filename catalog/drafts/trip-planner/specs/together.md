# Together

**Status:** Draft · **Prefix:** TOG

## Purpose

Plan with travel companions and keep track of shared money.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Member | trip, user or email, role | ids, text, enum | yes | role: viewer, editor, owner |
| Budget | trip, amount, currency | ids, Money, text | no | — |
| Expense | trip, payer, amount, currency, category, split, date, note | ids, id, Money, text, enum, map, date, text | no | category: transport, lodging, food, activities, shopping, other |
| ShareLink | trip, token, enabled | ids, text, bool | no | read-only public view |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TOG-1 | The owner invites companions as viewers or editors; editors change the plan and see each other's changes within 2 s. | given Ben adds a place, when Ana has the trip open, then it appears within 2 s |
| TOG-2 | Each member's forwarded bookings for the trip are added to it and visible to all members. | given Ben forwards his train ticket, when read, then it is on the shared trip |
| TOG-3 | Expenses are recorded with payer and split; the trip shows total against budget, per category, and who owes whom. | given Ana paid 90 split three ways, when shown, then Ben and Cai each owe Ana 30 |
| TOG-4 | Expenses in other currencies convert to the trip currency at the expense date's rate. | given 100 CHF on a day with rate 1.05 to EUR, when shown, then 105 EUR |
| TOG-5 | A read-only link shares the itinerary without bookings' confirmation numbers or expenses. | given a share link, when opened, then confirmation numbers are hidden |
| TOG-6 | Before the trip, members get a reminder the day before each booking's start. | given a flight tomorrow, when the day before comes, then members are reminded |

## Examples

- Ben adds a place → Ana sees it in ≤ 2 s
- 90 paid by Ana, 3 ways → 30 each owed
- 100 CHF at 1.05 → 105 EUR
- share link → no confirmation numbers
