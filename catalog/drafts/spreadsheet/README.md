---
specfork: 1
name: "@specfork/spreadsheet"
summary: Shared spreadsheets with cells, formulas, functions, formatting, sorting and filters, data validation, pivot tables and charts, live co-editing, comments, and import and export of spreadsheet files.
license: CC-BY-4.0
tags: [spreadsheet, office, formulas, collaboration, data]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Spreadsheet

A grid of cells in the browser, edited together. Cells hold values and formulas that
recalculate as inputs change; sheets are formatted, sorted and filtered, checked with
validation rules, summarised in pivot tables and drawn as charts. Files move in and out in the
common spreadsheet formats.

Inspired by apps like Google Sheets and Microsoft Excel.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [cells.md](specs/cells.md) | CELL | Workbooks, sheets, cells, values, references, editing |
| [formulas.md](specs/formulas.md) | FX | Formula syntax, functions, recalculation, errors, named ranges |
| [data.md](specs/data.md) | DATA | Formatting, sort, filter, validation, conditional formatting, pivot tables |
| [charts.md](specs/charts.md) | CHRT | Charts from ranges |
| [workbook.md](specs/workbook.md) | WB | Co-editing, comments, protection, history, import and export |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
