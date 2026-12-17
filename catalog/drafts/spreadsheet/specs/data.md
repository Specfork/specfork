# Data

**Status:** Draft · **Prefix:** DATA

## Purpose

Make data readable and correct, and summarise it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| CellFormat | number_format, font, size, bold, italic, color, fill, borders, align, wrap | text, text, number, bool, bool, color, color, json, enum, enum | no | number formats like `#,##0.00`, `0%`, `yyyy-mm-dd` |
| FilterView | sheet, range, criteria, sort, name | ids, range, map, list, text | no | personal or shared |
| Validation | range, kind, values, reject, help | range, enum, list or range, bool, text | no | kind: list, number_between, date, checkbox, text_length, custom formula |
| CondFormat | range, rule, style, position | range, json, json, index | no | rules: greater than, text contains, duplicates, color scale, data bar |
| Pivot | source, rows, columns, values, filters, target | range, fields, fields, {field, summary}, list, cell | no | summary: sum, count, average, min, max |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DATA-1 | Number formats change how values show, never the value. | given 0.256 formatted as 0%, when shown, then it reads 26 % and the value stays 0.256 |
| DATA-2 | Sorting a range by one or more columns keeps rows together; a header row can be excluded. | given rows sorted by column B descending, when done, then each row's cells moved together |
| DATA-3 | Filters hide rows that don't match per-column criteria; filter views let each user filter without changing what others see. | given Ana's filter view, when Ben looks, then he sees all rows |
| DATA-4 | Validation shows a dropdown for list rules and a checkbox for checkbox rules; invalid input is rejected or marked, as set. | given list Yes/No with reject, when "Maybe" is typed, then it is refused |
| DATA-5 | Conditional formats apply in order; the first matching rule's style wins for each property. | given > 100 red and > 50 yellow, when the value is 120, then it is red |
| DATA-6 | Pivot tables summarise a source range by row and column fields and update when the source changes. | given sales by region and month, when the source gets a new row, then the pivot totals change |
| DATA-7 | Merging cells keeps the top-left value; unmerging leaves it there. | given A1:B1 merged with values in both, when merged, then only A1's value stays after a warning |
| DATA-8 | Remove duplicates and split text to columns act on a selected range. | given "a,b,c" split by comma, when done, then a, b and c are in three cells |

## Examples

- 0.256 as 0% → shows 26 %, value 0.256
- filter view → others unaffected
- "Maybe" in Yes/No → refused
- 120 with > 100 red first → red
