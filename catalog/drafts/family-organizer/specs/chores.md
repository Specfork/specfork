# Chores

**Status:** Draft · **Prefix:** CHR

## Purpose

Share out household jobs fairly and motivate kids to do them.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| TodoList | id, household, name, items | ids, text, list | yes | — |
| Todo | list, text, assignee, due, done, done_by | ids, text, id, date, bool, id | yes | — |
| Chore | id, household, name, assignees, rotation, schedule, points, needs_approval | ids, text, list, enum, rule, int, bool | yes | rotation: fixed, rotate; schedule: daily, weekly on days, monthly |
| ChoreDone | chore, member, date, approved | ids, date, bool | yes | — |
| Reward | household, name, cost | ids, text, int | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHR-1 | To-do lists are shared by the household; items can be assigned and given due dates, and assignees are reminded on the due date. | given a to-do due Friday for Ana, when Friday comes, then Ana is reminded |
| CHR-2 | Recurring chores appear on their scheduled days; with rotation, each occurrence goes to the next assignee in turn. | given dishes rotating Ana, Ben, Cai daily, when Wednesday comes after Ana on Monday, then it is Cai's |
| CHR-3 | Marking a chore done gives its points; with approval on, points count once a parent approves. | given 5 points and approval, when Ben marks done, then his points rise only after approval |
| CHR-4 | Kids spend points on rewards set by parents; spending lowers the balance and notifies parents. | given 30 points and a 25-point reward, when claimed, then 5 remain and parents are notified |
| CHR-5 | A weekly chart shows each member's chores done and points. | given Ben did 6 chores, when the chart shows, then Ben has 6 |
| CHR-6 | Chores missed on their day stay overdue until done or skipped by a parent. | given an undone chore from yesterday, when today shows, then it is overdue |

## Examples

- rotation Ana, Ben, Cai → Wednesday is Cai's
- approval → points after parent ok
- 30 − 25 → 5 left
- missed yesterday → overdue
