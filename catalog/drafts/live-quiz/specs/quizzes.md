# Quizzes

**Status:** Draft · **Prefix:** QZ

## Purpose

Write quizzes quickly, with questions that work on a big screen and a phone.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Quiz | id, owner, title, description, cover, visibility, language | ids, text, text, image, enum, text | yes | visibility: private, link, public; ≤ 100 questions |
| Question | id, quiz, kind, text, media, answers, correct, time_s, points, position | ids, enum, text, image or video, list, set, int, enum, index | yes | kind: single, multiple, true_false, type_answer, poll, order; time 5–240 s; points: none, standard, double |
| Answer | question, text, image | ids, text, image | yes | 2–6 answers; ≤ 75 chars each |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| QZ-1 | Single and multiple choice have 2–6 answers with one or more correct; true/false has two; type_answer accepts listed spellings, ignoring case; order asks to sort up to 4 items; poll has no correct answer and no points. | given type_answer "colour" and "color", when "Color" is typed, then it is correct |
| QZ-2 | Questions can carry an image or a short video clip that plays before answers show. | given a video clip of 10 s, when the question starts, then answers show after the clip |
| QZ-3 | A quiz can't be started while any question lacks a correct answer (polls excepted); the editor marks such questions. | given a question without a correct answer, when hosting starts, then it is refused and the question is marked |
| QZ-4 | Public quizzes are searchable by title and subject; copying one makes the user's own editable copy. | given a public quiz copied, when edited, then the original stays the same |
| QZ-5 | Questions import from a spreadsheet template (question, answers, correct, time). | given a sheet of 20 rows, when imported, then 20 questions exist |

## Examples

- "Color" for colour/color → correct
- video clip → answers after it
- missing correct answer → can't start
- 20 sheet rows → 20 questions
