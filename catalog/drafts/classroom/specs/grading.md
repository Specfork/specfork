# Grading

**Status:** Draft · **Prefix:** GRD

## Purpose

Grade fairly and quickly, give useful feedback, and keep a clear gradebook.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Rubric | id, class, criteria | ids, list of {name, levels: [{label, points, description}]} | no | — |
| Grade | submission, points, rubric_scores, draft, returned_at | ids, number, map, bool, time | no | — |
| Comment | submission, author, text, private | ids, id, text, bool | no | private between student and teachers |
| GradingSettings | class, method, categories | ids, enum, list of {name, weight} | yes | method: total points, weighted by category |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| GRD-1 | Teachers grade by points or by picking a level per rubric criterion, which sums to the points. | given levels worth 4, 3 and 2 picked, when saved, then the grade is 9 |
| GRD-2 | Grades are drafts until returned; returning shows the grade and comments to the student and notifies them. | given a draft grade, when the student looks, then no grade shows |
| GRD-3 | Private comments on a submission are seen only by that student and the teachers. | given a private comment, when another student views the assignment, then it isn't shown |
| GRD-4 | The gradebook shows students × assignments with grades, missing marks and the overall grade per student. | given 25 students and 8 assignments, when opened, then a 25 × 8 grid shows |
| GRD-5 | Overall grade is total points earned ÷ possible, or a weighted average of category averages, as set. | given homework 40 % at 90 and tests 60 % at 70, when weighted, then the overall is 78 |
| GRD-6 | Grades export as CSV for school systems. | given an export, when opened, then each student has a row with each grade |

## Examples

- 4 + 3 + 2 → 9
- draft grade → hidden
- 40 % × 90 + 60 % × 70 → 78
- export → one row per student
