# Databases

**Status:** Draft · **Prefix:** DB

## Purpose

A database is a page whose rows are pages with typed properties, shown through saved views.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Database | id, page | ids | yes | the database is shown as a page |
| Property | id, database, name | ids, text | yes | name 1–100 chars, unique per database; ≤ 100 per database |
| Property | type | enum | yes | title, text, number, select, multi_select, status, date, person, checkbox, url, email, relation, created_time, created_by, last_edited_time |
| Property | options | list of {id, name, color} | no | select, multi_select, status; ≤ 200 |
| Property | number_format | enum | no | number, percent, currency code; default number |
| Row | page | page id | yes | parent = the database |
| Row | values | map property id → value | yes | value must match the type |
| View | id, database, name, type | ids, text, enum | yes | type: table, board, calendar, list, gallery |
| View | filter, sorts, group_by, visible_properties, date_property | json | no | see DB-6..DB-10 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DB-1 | Every database has exactly one `title` property; it can be renamed but not deleted or retyped. | given a database, when I delete its title property, then the error is `title_required` |
| DB-2 | A row is a page: opening it shows its properties above its blocks, and it can hold blocks and sub-pages. | given a row "Task 1", when I add a paragraph to it, then the row page shows the paragraph under its properties |
| DB-3 | Values are checked by type: number is a decimal, date is a date or date-time with optional end, email and url are well-formed, person is a workspace member, select options exist; else `invalid_value` naming the property. | given a number property, when I set "abc", then the error is `invalid_value` for that property |
| DB-4 | Choosing a select value that isn't an option creates the option; deleting an option clears it from every row. | given option "Done" used by 3 rows, when I delete it, then those 3 rows have no value |
| DB-5 | Changing a property's type converts values: text ↔ select by option name, number → text as written, checkbox → text "true"/"false"; values that can't convert become empty. | given text values "a", "b", when I change the type to select, then options "a" and "b" exist and rows keep their values |
| DB-6 | A filter is a list of conditions joined by one `and` or `or`; operators by type: text `contains`, `equals`, `is_empty`; number `=`, `>`, `<`; date `before`, `after`, `on`, `past_week`, `next_month`; select `is`, `is_not`; checkbox `is`. | given rows with numbers 1, 5, 9 and filter `> 4`, when the view loads, then it shows 5 and 9 |
| DB-7 | Sorts apply in order; empty values sort last in both directions; rows with equal keys keep manual order. | given values 3, empty, 1 sorted ascending, when the view loads, then the order is 1, 3, empty |
| DB-8 | A board view groups rows by one select, status or person property, one column per option plus "No value"; dragging a card to a column sets that value. | given a board grouped by Status, when I drag a card to "Done", then the row's Status is "Done" |
| DB-9 | A calendar view places rows by a date property; rows without a date are listed apart; dragging a row to another day changes only the date part. | given a row on 3 May 10:00, when I drag it to 5 May, then its date is 5 May 10:00 |
| DB-10 | Views are saved per database and shared by everyone who can read it; changing a view's filter changes it for all. | given view "Open" edited by Ana, when Ben opens "Open", then Ben sees Ana's filter |
| DB-11 | A relation property links rows to rows of one chosen database; adding the link on one side shows it on the related row's paired relation property. | given Tasks related to Projects, when task T links project P, then P's tasks list T |
| DB-12 | A database lists up to 50,000 rows; views load 100 rows per page by cursor. | given 250 matching rows, when a view loads, then 100 rows and a cursor are returned |

## Examples

- filter `Points > 4` on [1, 5, 9] → [5, 9]
- sort ascending [3, empty, 1] → [1, 3, empty]
- text "a", "b" → select: options [a, b], rows keep values
- drag card to "Done" column → Status = "Done"
