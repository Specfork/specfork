# Workbook

**Status:** Draft · **Prefix:** WB

## Purpose

Work on a workbook together and move it in and out of other spreadsheet apps.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Access | workbook, principal, role | ids, user or team or link, enum | yes | role: viewer, commenter, editor, owner |
| Protection | range or sheet, editors, warn_only | ids, list, bool | no | — |
| Comment | workbook, cell, author, text, resolved | ids, ref, id, text, bool | no | — |
| Version | workbook, at, authors, name | ids, time, list, text | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| WB-1 | Several editors work at once; each sees the others' selected cells in their color, and edits appear within 500 ms. | given Ana edits B2, when Ben looks, then he sees the new value within 500 ms |
| WB-2 | Two people changing the same cell end with the last change the server received, and the other sees it replaced. | given both edit B2, when both sync, then B2 holds the later value for everyone |
| WB-3 | Protected ranges and sheets can be edited only by their listed editors, or show a warning first when warn-only. | given a protected range, when an unlisted editor types in it, then the error is `protected_range` |
| WB-4 | Comments attach to cells, mention people who are notified, and can be resolved. | given a comment on C3 mentioning Ana, when posted, then Ana is notified |
| WB-5 | Version history shows who changed which cells; a cell's edit history shows its past values. | given B2 changed 3 times, when its history opens, then 3 values are listed |
| WB-6 | Import reads the common spreadsheet file format, OpenDocument spreadsheets and CSV; formulas, formats, merged cells, validation, charts and several sheets are kept; unsupported features are reported. | given a file with 3 sheets, when imported, then 3 sheets exist |
| WB-7 | Export writes the common spreadsheet format, OpenDocument, PDF (with page setup) and CSV or TSV of the current sheet. | given CSV export of a sheet with formulas, when exported, then it holds the values |

## Examples

- Ana edits B2 → Ben sees it in ≤ 500 ms
- unlisted editor in a protected range → `protected_range`
- B2 changed 3 times → 3 past values
- CSV export → values, not formulas
