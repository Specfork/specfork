# Assignments

**Status:** Draft · **Prefix:** ASG

## Purpose

Hand out work, collect it on time, and keep track of who did what.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Assignment | id, class, title, instructions, materials, points, due, topic, assignees, rubric, kind | ids, text, rich text, list, int, time, id, ids or all, id, enum | yes | kind: assignment, quiz, question |
| Submission | assignment, student, files, text, status, turned_in_at, late | ids, list, rich text, enum, time, bool | yes | status: assigned, turned_in, returned, missing |
| Copy | assignment, student, file | ids, file | no | a personal copy of a template file per student |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ASG-1 | An assignment can give each student their own copy of a template file, editable only by that student and the teachers. | given a template doc, when assigned to 25 students, then 25 copies are made |
| ASG-2 | Students turn in files, links or text; turning in after the due time marks the work late; un-submitting is allowed until it is returned. | given due 17:00, when turned in at 17:05, then it is marked late |
| ASG-3 | Work not turned in after the due time shows as missing to the student, teacher and guardians. | given no submission after the due time, when the list loads, then it shows missing |
| ASG-4 | Students see a to-do list of assigned, due soon and missing work across all their classes. | given 2 classes with work due, when the to-do opens, then both show |
| ASG-5 | Quiz assignments have questions with automatic grading for multiple choice and short answers with set accepted answers. | given a correct multiple choice answer, when submitted, then its points are given |
| ASG-6 | Students are reminded the day before a due date of work not yet turned in. | given work due tomorrow, when the reminder runs, then the student is reminded |
| ASG-7 | Teachers see per assignment how many turned in, are missing and were graded. | given 20 turned in of 25, when shown, then 20 and 5 missing |

## Examples

- template to 25 → 25 copies
- 17:05 for 17:00 → late
- no submission after due → missing
- 20 of 25 → 5 missing
