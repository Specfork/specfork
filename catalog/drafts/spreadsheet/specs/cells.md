# Cells

**Status:** Draft · **Prefix:** CELL

## Purpose

Hold and edit values in a grid that people already know how to use.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Workbook | id, owner, title, sheets, locale, timezone | ids, text, list, text, tz | yes | ≤ 200 sheets; ≤ 10 million cells |
| Sheet | id, workbook, name, position, rows, cols, frozen_rows, frozen_cols, hidden | ids, text, index, int, int, int, int, bool | yes | name unique per workbook; ≤ 1,000,000 rows, ≤ 18,278 columns |
| Cell | sheet, row, col, input, value, type, format | ids, int, int, text, value, enum, json | no | type: empty, number, text, boolean, date, error; input ≤ 50,000 chars |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CELL-1 | Typed input is read by the workbook locale: numbers, percentages, currency, dates and times become values of that type; anything else is text; a leading `'` forces text. | given locale de-DE and "1,5", when typed, then the value is the number 1.5 |
| CELL-2 | Dates and times are stored as serial numbers (days since 30 December 1899, fractions for time) and shown with a date format. | given 2027-01-01, when stored, then its serial is 46388 |
| CELL-3 | A1 references name cells by column letters and row number; `$` fixes the column or row when formulas are copied. | given =A1+$B$1 in C1 copied to C2, when filled, then it reads =A2+$B$1 |
| CELL-4 | Copy and paste carries values, formulas and formats; paste special pastes only values, only formats, or transposed. | given paste values only of a formula cell, when pasted, then the target holds its value |
| CELL-5 | Fill handle drag continues series (1, 2, 3; Mon, Tue; dates) and copies other values. | given 1 and 2 selected, when dragged 3 cells, then 3, 4, 5 follow |
| CELL-6 | Inserting or deleting rows and columns shifts cells and updates every reference to them; references to deleted cells become `#REF!`. | given =B5 and row 3 inserted, when updated, then it reads =B6 |
| CELL-7 | Frozen rows and columns stay visible while scrolling; rows and columns can be hidden, grouped and resized. | given 1 frozen row, when scrolled down, then row 1 stays at the top |
| CELL-8 | Undo and redo cover the last 100 steps per user. | given 3 edits, when undone 3 times, then the cells are as before |

## Examples

- de-DE "1,5" → 1.5
- 2027-01-01 → serial 46388
- C1 =A1+$B$1 copied down → =A2+$B$1
- row inserted above B5 → =B6
