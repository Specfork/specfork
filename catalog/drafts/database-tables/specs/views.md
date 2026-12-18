# Views

**Status:** Draft · **Prefix:** VIEW

## Purpose

Saved ways to see and enter records: grid, kanban, calendar, gallery and form.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| View | id, table, name, type, position | ids, text, enum, index | yes | type: grid, kanban, calendar, gallery, form; ≤ 100 per table |
| View | filter | {conjunction, conditions} | no | and/or; ≤ 50 conditions |
| View | sorts | list of {field, direction} | no | ≤ 10 |
| View | group_by | list of fields | no | grid only; ≤ 3 |
| View | hidden_fields, field_order | lists | no | — |
| View | kanban_field, date_field, cover_field | field ids | per type | — |
| Form | title, description, fields {field, label, help, required}, submit_message, open | text, list, text, bool | form | — |
| ShareLink | view, token, enabled, password_hash | ids, text, bool, hash | yes | token ≥ 128 random bits |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| VIEW-1 | Filter conditions by type: text `is`, `contains`, `is_empty`; number `=`, `≠`, `<`, `>`, `≤`, `≥`; date `is`, `before`, `after`, `within` (past week, next month, past N days); select `is`, `is_any_of`; link `has`; checkbox `is`; joined by one and/or. | given numbers 1, 5, 9 and filter > 4, when the view loads, then it shows 5 and 9 |
| VIEW-2 | Sorts apply in order; empty values sort last; without sorts, records keep their manual order, which drag and drop changes. | given values 3, empty, 1 ascending, when the view loads, then the order is 1, 3, empty |
| VIEW-3 | Grid grouping nests up to 3 fields and shows per-group counts and, for number fields, a chosen summary (sum, average, min, max). | given groups by Status with amounts, when summed, then each group shows its sum |
| VIEW-4 | Kanban groups by one single-select or user field; dragging a card to a column sets the value; a column "Uncategorised" holds empty values. | given a card in "To do", when dragged to "Done", then its Status is "Done" |
| VIEW-5 | Calendar places records by a date field (or start and end fields as a span); dragging moves the date keeping the time. | given a record on 3 May 10:00, when dragged to 5 May, then it is 5 May 10:00 |
| VIEW-6 | A form view has a public URL when `open`; each submission creates one record with the form's fields, checking required fields and value types per [REC-1](records.md). | given a required field left blank, when submitted, then the error is `required` and no record is created |
| VIEW-7 | Form submissions are limited to 10 per minute per IP address; a closed form shows "This form is closed". | given an 11th submission within a minute from one IP, when submitted, then it is refused `rate_limited` |
| VIEW-8 | A shared view link shows that view read-only, with its filters, sorts and hidden fields; hidden fields are never sent to the visitor. | given field Salary hidden in a shared view, when a visitor loads it, then Salary is absent from the response |
| VIEW-9 | Changing a view's filter, sort or fields changes it for everyone; a personal view is visible only to its creator. | given Ana's personal view, when Ben lists views, then it is absent |

## Examples

- filter > 4 on [1, 5, 9] → [5, 9]
- ascending [3, empty, 1] → [1, 3, empty]
- drag card "To do" → "Done" → Status Done
- shared view hides Salary → Salary not sent
