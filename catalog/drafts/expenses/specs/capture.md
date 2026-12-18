# Capture

**Status:** Draft · **Prefix:** CAP

## Purpose

Record a business expense in seconds, with the receipt as proof.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Expense | id, team, employee, kind, date, merchant, amount, currency, tax, category, project, description, receipt, billable, report | ids, enum, date, text, Money, text, Money, id, id, text, file, bool, id | yes | kind: receipt, mileage, per_diem, time |
| Receipt | file, read_fields, confidence | file, map, map | no | image or PDF ≤ 10 MB |
| Mileage | expense, from, to, distance_km, rate, vehicle | ids, text, text, number, Money, enum | mileage | — |
| PerDiem | expense, location, days, rate, meals_provided | ids, text, number, Money, set | per_diem | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CAP-1 | A photo or PDF of a receipt (from the camera, upload or an email forwarded to the company's receipts address) creates an expense with merchant, date, amount, currency and tax read from it, marked for review where unsure. | given a receipt photo, when processed, then merchant, date and total are filled |
| CAP-2 | The same receipt submitted twice (same merchant, date and amount) is flagged as a possible duplicate. | given the same receipt uploaded twice, when the second is processed, then it is flagged |
| CAP-3 | Mileage = distance × the company rate for the vehicle; distance can be computed from start and end addresses. | given 42 km at 0.30, when saved, then the amount is 12.60 |
| CAP-4 | Per diem = days × the rate for the location, minus set shares for meals provided. | given 2 days at 40 with lunch provided once (−12), when computed, then 68 |
| CAP-5 | Foreign-currency expenses convert to the company currency at the expense date's rate, which can be overridden with the card's actual rate. | given 100 USD on a day with rate 0.92, when converted, then 92 EUR |
| CAP-6 | Expenses work offline on the phone and sync when online. | given 3 receipts captured offline, when online, then they upload |
| CAP-7 | Company card transactions import from the card feed and match to receipts by amount and date. | given a card line of 23.50 and a receipt of 23.50 the same day, when imported, then they are matched |

## Examples

- receipt photo → merchant, date, total
- same receipt twice → flagged
- 42 km at 0.30 → 12.60
- 2 days at 40, one lunch −12 → 68
