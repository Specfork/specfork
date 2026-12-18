# Employees

**Status:** Draft · **Prefix:** EMP

## Purpose

One correct record per person, with history, visible only to those who should see it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Employee | id, team, user, first_name, last_name, work_email, personal_email, phone, address, birth_date, status | ids, text, text, email, email, text, address, date, enum | yes | status: hired, active, on_leave, terminated |
| JobEntry | employee, from, title, department, location, manager, employment_type, hours, salary, currency | ids, date, text, text, text, id, enum, number, Money, text | yes | history kept; current = latest from ≤ today |
| Document | employee, name, category, file, visible_to_employee, uploaded_by | ids, text, enum, file, bool, id | no | — |
| FieldAccess | role, field_group, level | enum, enum, enum | yes | role: employee_self, manager, hr, admin; level: none, view, edit |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EMP-1 | Job changes are new dated entries, not edits; the record shows the current job and the full history. | given a promotion from 1 June, when viewed on 1 May, then the old title is current |
| EMP-2 | The org chart is built from managers' links and shows each person's reports; loops are refused. | given Ana managed by Ben, when Ben's manager is set to Ana, then the error is `manager_loop` |
| EMP-3 | Field access is per role and field group (personal, job, compensation, documents); employees see and request changes to their own personal fields. | given a manager, when they open a report's record, then salary is hidden |
| EMP-4 | Employee-requested changes go to HR for approval before applying. | given Ana changes her address, when saved, then it waits for HR approval |
| EMP-5 | Every change to a record is logged with old and new values, who and when; compensation history is visible only to HR and admins. | given a salary change, when the log opens, then old and new values show for HR |
| EMP-6 | The directory lists active employees with name, title, department, location and work contact for everyone in the company. | given 50 active employees, when the directory opens, then 50 are listed |
| EMP-7 | Terminated employees' records are kept for the retention period set per country, then anonymised, keeping only what law requires. | given retention 10 years after termination, when it ends, then personal fields are removed |
| EMP-8 | Records export as CSV by chosen fields, respecting the exporter's access. | given a manager exporting, when done, then salary columns are absent |

## Examples

- promotion from 1 June viewed 1 May → old title
- manager loop → `manager_loop`
- manager → salary hidden
- address change → HR approval
