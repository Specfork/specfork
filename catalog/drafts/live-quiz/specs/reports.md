# Reports

**Status:** Draft · **Prefix:** RPT

## Purpose

Show what players knew, and let quizzes be played at home too.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Assignment | id, quiz, host, pin, opens_at, closes_at, timer | ids, id, digits, time, time, bool | yes | self-paced |
| Report | game or assignment, players, accuracy, per_question | ids, int, percent, list | yes | kept 1 year |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RPT-1 | Assignments let players answer at their own pace between open and close times, with or without the question timer. | given an assignment closing Friday, when a player joins Saturday, then it is closed |
| RPT-2 | Reports show each player's score, correct answers and accuracy, and each question's share of right answers, hardest first. | given a question 20 % right, when the report opens, then it is among the hardest |
| RPT-3 | Players who need help (under 50 % accuracy) are listed for the host. | given Ben at 40 %, when the report opens, then Ben is listed as needing help |
| RPT-4 | Reports export as a spreadsheet with one row per player and one column per question. | given 25 players and 10 questions, when exported, then 25 rows and 10 question columns |
| RPT-5 | A "practice" button makes a new quiz from the questions most players got wrong. | given 4 questions under 50 %, when practice is made, then a quiz of those 4 is created |

## Examples

- joined after close → closed
- 20 % right → hardest
- Ben at 40 % → needs help
- 25 × 10 → sheet of 25 rows
