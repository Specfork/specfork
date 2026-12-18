# Learning

**Status:** Draft · **Prefix:** LRN

## Purpose

Help students finish: clear progress, checks of understanding, and a certificate at the end.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Progress | student, lesson, completed, video_position_s, completed_at | ids, bool, int, time | yes | — |
| Quiz | lesson, questions, pass_percent, attempts | ids, list, 0–100, int | quiz | question kinds: single, multiple, true_false, short_text |
| QuizAttempt | student, quiz, answers, score, passed, at | ids, map, percent, bool, time | yes | — |
| LessonComment | lesson, author, text, parent | ids, id, text, id | no | — |
| Certificate | student, course, number, issued_at, file | ids, text, time, PDF | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LRN-1 | A video lesson counts as complete at 90 % watched; other lessons when the student marks them complete; course progress = completed ÷ total lessons. | given 6 of 20 lessons complete, when shown, then progress is 30 % |
| LRN-2 | Video position is saved every 10 s and resumes on any device. | given stopped at 4:10 on the phone, when opened on the laptop, then it resumes at 4:10 |
| LRN-3 | "Continue" opens the first incomplete, unlocked lesson. | given lessons 1–3 done, when continue is clicked, then lesson 4 opens |
| LRN-4 | Quizzes score immediately; passing needs pass_percent; attempts are limited if set; the creator can require passing to unlock the next lesson. | given pass 80 % and 7 of 10 right, when submitted, then it fails and the next lesson stays locked |
| LRN-5 | Students comment under lessons; instructors are notified and their replies are marked. | given a student comment, when posted, then the instructor is notified |
| LRN-6 | Completing every required lesson (and passing required quizzes) issues a certificate PDF with the student's name, course, date and a verification number that a public page confirms. | given a certificate number, when checked on the verify page, then it shows the student and course |
| LRN-7 | The student dashboard lists enrolled courses with progress, most recently opened first. | given 3 courses, when the dashboard loads, then each shows its progress |

## Examples

- 6 of 20 → 30 %
- 4:10 on phone → resume 4:10 on laptop
- 7 of 10, pass 80 % → fail, next locked
- certificate number → verified
