# Logic

**Status:** Draft · **Prefix:** LOGIC

## Purpose

Adapt a form to each respondent: show or skip questions, compute scores and reuse earlier answers.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Condition | field or variable, operator, value | ref, enum, value | yes | is, is_not, contains, not_contains, gt, lt, gte, lte, is_empty, not_empty, before, after |
| Rule | id, form, when, join, then | ids, list of Condition, enum, list of Action | yes | join: all, any; ≤ 500 rules per form |
| Action | kind, target, value | enum, ref, value | yes | show, hide, require, jump_to, add, subtract, multiply, set, end_with |
| Variable | form, name, kind, initial | ids, text, enum, value | no | kind: number, text; score is a number variable |
| HiddenField | form, key | ids, text | no | filled from URL query parameters |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LOGIC-1 | Fields with a `show` rule are hidden until it matches; a hidden field is never required and its answer is dropped if it gets hidden again. | given "Other details" shown when choice = Other, when the choice changes to A, then the details answer is dropped |
| LOGIC-2 | `jump_to` after a field skips to the target field or page when its conditions match; with no match the form goes on in order. | given Q2 jumps to Q5 when yes, when Q2 is no, then Q3 shows next |
| LOGIC-3 | Jumps may only go forward; a rule that would create a loop is refused when saved with `logic_loop`. | given a rule jumping from Q5 back to Q2, when saved, then the error is `logic_loop` |
| LOGIC-4 | Variables start at their initial value and change by rule actions in field order; the final values are saved with the response. | given score 0, +10 for correct Q1 and +5 for correct Q2, when both are correct, then score 15 is saved |
| LOGIC-5 | `end_with` sends the respondent to one of several thank-you screens, chosen by conditions (for example on score). | given score ≥ 10 → screen "Pass", when score is 15, then "Pass" shows |
| LOGIC-6 | Piping inserts an earlier answer, variable or hidden field into later labels and messages with `{{key}}`; empty values insert nothing. | given name = "Ana", when Q3 is "Thanks {{name}}", then it shows "Thanks Ana" |
| LOGIC-7 | Hidden fields take their values from the link's query (`?source=ad`) and are saved with the response; unknown parameters are ignored. | given ?source=ad&x=1, when submitted, then source = ad is stored and x is not |
| LOGIC-8 | Deleting a field used by rules asks to confirm and removes the conditions that refer to it. | given a field used in 2 rules, when deleted and confirmed, then those conditions are gone |
| LOGIC-9 | The logic map shows all fields as nodes and jumps as arrows, so builders see every path. | given 2 jumps, when the map opens, then 2 arrows are drawn |

## Examples

- choice = Other → details shown; change to A → details dropped
- Q2 = no, no matching jump → Q3
- score 15, rule ≥ 10 → "Pass" screen
- ?source=ad&x=1 → source = ad stored, x ignored
