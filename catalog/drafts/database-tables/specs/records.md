# Records

**Status:** Draft · **Prefix:** REC

## Purpose

Rows of a table: editing, checking values, linking, computed values, history, CSV in and out.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Record | id, table, values | ids, map field → value | yes | ≤ 100,000 records per table |
| Record | created_at, created_by, modified_at, modified_by | time, user | yes | — |
| Attachment | file, name, size, mime | file, text, int, text | yes | ≤ 100 MB per file, ≤ 100 per cell |
| RecordComment | record, author, text, created_at | ids, text, time | yes | text 1–10,000 |
| RecordChange | record, field, old, new, by, at | ids, values, user, time | yes | kept 1 year |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REC-1 | Values are checked by field type; a bad value is refused with `invalid_value` naming the field: number parses, email and url are well-formed, select choices exist (single) or all exist (multi), user is a team member. | given an email field, when I enter "not-an-email", then the error is `invalid_value` for that field |
| REC-2 | Pasting a block of cells writes cell by cell; cells that fail checks are skipped and reported, the rest are written. | given a paste of 3 numbers where 1 is "abc", when pasted, then 2 cells change and 1 is reported |
| REC-3 | Autonumber gives each new record the next integer in its table, never reused after deletes. | given records 1, 2, 3 and 3 deleted, when I add a record, then it gets 4 |
| REC-4 | A link value lists records of the target table; with `multiple` off it holds at most one, and linking a second replaces the first. | given single link holding P1, when I link P2, then the value is P2 only |
| REC-5 | A lookup shows the target field's values from every linked record, in link order. | given links to P1 (status "Open") and P2 ("Done"), when looking up status, then the value is ["Open", "Done"] |
| REC-6 | A rollup applies its function to the linked values: sum, average, min, max, count, count_unique, concatenate (", "), and_all, or_any; empty links give 0 for count and sum and empty otherwise. | given linked amounts 10, 20, 30, when rollup is sum, then the value is 60 |
| REC-7 | Computed values (lookup, rollup, formula, created/modified time) can't be edited and update within 2 s of a change they depend on. | given a rollup sum, when a linked amount changes from 10 to 15, then the sum shows 65 within 2 s |
| REC-8 | Every change to a record's editable fields is recorded and shown as its history, with old and new values; comments sit alongside and can mention team members. | given a status changed from Open to Done, when I open the record, then history shows Open → Done with who and when |
| REC-9 | Deleting records removes them and their links from linked records; undo restores them within 30 s, including links. | given a record linked from 2 others, when I delete it and undo, then both links are back |
| REC-10 | CSV import maps columns to fields (matching names by default), can create new text fields for unmapped columns, converts values per TBL-5 and reports skipped cells. | given a CSV with columns Name, Price and a number field Price, when imported, then Price values are numbers |
| REC-11 | CSV export of a view writes its visible fields in view order and its records in view order, using display values. | given a view hiding field X, when exported, then the CSV has no X column |

## Examples

- linked amounts 10, 20, 30, rollup sum → 60
- lookup status over P1 Open, P2 Done → ["Open", "Done"]
- autonumber 1, 2, 3, delete 3, add → 4
- paste [1, "abc", 3] into numbers → 2 written, 1 reported
