# Formulas

**Status:** Draft · **Prefix:** FX

## Purpose

A small expression language that computes a field from other fields in the same record.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Formula field | expression | text | yes | ≤ 10,000 chars |
| Formula field | result_type | enum | yes | inferred: text, number, date, bool |
| Formula field | dependencies | list of field ids | yes | computed from the expression |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FX-1 | Field references are `{Field name}`; literals are numbers, "text" in double quotes, `TRUE`, `FALSE`; operators `+ - * /`, `&` (join text), comparisons `= != < > <= >=`, parentheses. | given {Price} = 10 and {Qty} = 3, when the formula is {Price} * {Qty}, then the value is 30 |
| FX-2 | Functions: logic `IF`, `AND`, `OR`, `NOT`, `BLANK`, `ISBLANK`; text `CONCAT`, `LEN`, `UPPER`, `LOWER`, `TRIM`, `LEFT`, `RIGHT`, `SUBSTITUTE`, `FIND`; number `ROUND`, `FLOOR`, `CEILING`, `ABS`, `MIN`, `MAX`, `SUM`, `AVERAGE`; date `TODAY`, `NOW`, `DATEADD(date, n, unit)`, `DATETIME_DIFF(a, b, unit)`, `DATETIME_FORMAT(date, pattern)`. | given {Due} = 2026-03-01, when the formula is DATEADD({Due}, 7, "days"), then the value is 2026-03-08 |
| FX-3 | Function names are case-insensitive; an unknown function, wrong argument count or unknown field is refused on save with `invalid_formula` and the position of the error. | given the formula SUMM(1), when saved, then the error is `invalid_formula` at position 1 |
| FX-4 | A formula that refers, directly or through other formulas, to itself is refused with `circular_reference`. | given formula A = {B} + 1 and B = {A}, when B is saved, then the error is `circular_reference` |
| FX-5 | Runtime errors (division by zero, text where a number is needed) give the value `#ERROR` for that record only, shown with the reason. | given {Qty} = 0, when the formula is 10 / {Qty}, then the value is #ERROR "division by zero" |
| FX-6 | Blank inputs count as 0 in arithmetic, "" in text and false in logic. | given {Qty} blank, when the formula is {Qty} + 1, then the value is 1 |
| FX-7 | Renaming a field rewrites the formulas that use it; deleting it is refused with `field_in_use` ([TBL-7](tables.md)). | given formula {Price} * 2, when Price is renamed Cost, then the formula reads {Cost} * 2 |
| FX-8 | `TODAY` and `NOW` use the table's time zone and are recomputed at least every hour and on every view load. | given a formula TODAY() in Asia/Tokyo at 2026-03-01T16:00Z, when computed, then the value is 2026-03-02 |

## Examples

- {Price} 10 * {Qty} 3 → 30
- DATEADD(2026-03-01, 7, "days") → 2026-03-08
- 10 / 0 → #ERROR "division by zero"
- blank + 1 → 1
