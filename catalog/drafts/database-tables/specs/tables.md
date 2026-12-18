# Tables

**Status:** Draft · **Prefix:** TBL

## Purpose

Bases group tables; tables define typed fields.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Base | id, team, name | ids, text | yes | name 1–100 |
| Table | id, base, name, position | ids, text, index | yes | name 1–100, unique per base; ≤ 200 tables per base |
| Field | id, table, name, type | ids, text, enum | yes | name 1–100, unique per table; ≤ 500 fields per table |
| Field | type | enum | yes | text, long_text, number, currency, percent, checkbox, date, single_select, multi_select, link, lookup, rollup, formula, attachment, user, email, url, phone, autonumber, created_time, modified_time |
| Field | options | map | per type | number: precision 0–8; currency: code; date: include_time, time_zone; select: choices ≤ 1,000; link: target_table, multiple; lookup: link_field, target_field; rollup: link_field, target_field, function; formula: expression |
| Field | description | text | no | ≤ 2,000 |
| Table | primary_field | field id | yes | the first field |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TBL-1 | A new table has a primary text field "Name" and no records; the primary field is shown first in every view and names records in links. | given a new table, when I open it, then it has one field "Name" |
| TBL-2 | The primary field can be text, number, date, formula, autonumber, email, url or phone; it can't be deleted. | given the primary field, when I delete it, then the error is `primary_required` |
| TBL-3 | Creating a link field also creates the paired link field in the target table (named after the source table), and links are kept in step on both sides. | given Tasks linking to Projects, when the field is created, then Projects gets a link field "Tasks" |
| TBL-4 | Deleting a link field deletes its pair and every lookup and rollup built on either. | given a lookup through link L, when L is deleted, then the lookup is gone too |
| TBL-5 | Changing a field's type converts values: to text by display value; text to number when it parses, else empty; text to select by exact choice name, adding missing choices; to checkbox, "true", "yes", "1", "x" are checked. | given text values "5", "x", when changed to number, then the values are 5 and empty |
| TBL-6 | Before a conversion that empties values, the editor shows how many will be emptied and asks to confirm. | given 3 of 10 values that won't parse, when I change to number, then the prompt says 3 values will be cleared |
| TBL-7 | Fields used by formulas, lookups or rollups can't change type in a way that breaks them; the change is refused with `field_in_use` naming the dependents. | given formula F using number N, when I change N to checkbox, then the error is `field_in_use` naming F |
| TBL-8 | Duplicating a table copies fields, views and optionally records; link fields in the copy point to the same target tables. | given table T with 50 records, when duplicated with records, then the copy has 50 records |
| TBL-9 | Team permission rows (`@specfork/teams:TEAM-10`): read viewer+, edit records member+, change fields, tables and views member+, delete base admin+. | given a viewer, when they edit a record, then the error is `forbidden` |

## Examples

- new table → field "Name", 0 records
- text ["5", "x"] → number [5, empty]
- Tasks link to Projects → Projects gets "Tasks"
- change N to checkbox while formula F uses it → `field_in_use` [F]
