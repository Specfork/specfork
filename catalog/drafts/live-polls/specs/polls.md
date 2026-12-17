# Polls

**Status:** Draft · **Prefix:** POLL

## Purpose

Ask the room and show the answer live, in a form that fits the question.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Poll | id, event, kind, question, options, multiple, correct, status, position | ids, enum, text, list, int, set, enum, index | yes | kind: multiple_choice, word_cloud, rating, open_text, ranking, scale; status: draft, active, closed |
| Vote | poll, participant, value, at | ids, value, time | yes | one per participant unless changing is allowed |
| ResultView | poll, show_results, hide_until_closed | ids, bool, bool | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| POLL-1 | Multiple choice shows bars with counts and percentages updating within 1 s of each vote; "multiple" allows choosing up to that many options. | given 3 votes for A and 1 for B, when shown, then A is 75 % |
| POLL-2 | Word clouds take up to 3 short answers (≤ 25 chars) per person; equal words (ignoring case) are joined and sized by count; the moderator can hide a word. | given "Speed" and "speed", when shown, then one word with count 2 |
| POLL-3 | Rating polls show the average and distribution; scale polls (for example 1–10 on several statements) show an average per statement. | given ratings 4, 5 and 3, when shown, then the average is 4.0 |
| POLL-4 | Open text answers show as a stream of cards the presenter can highlight; offensive words are filtered. | given a filtered word, when submitted, then the answer is held for the moderator |
| POLL-5 | Only one poll is active at a time unless the presenter opens several; closing a poll stops votes. | given a closed poll, when someone votes, then it is refused |
| POLL-6 | Results can be hidden until the poll closes, to avoid people following the crowd. | given hide until closed, when votes arrive, then the screen shows only the count of votes |
| POLL-7 | Quiz mode marks correct options, gives 1 point per right answer, and shows a leaderboard by name, with ties broken by lower total answer time. | given Ana and Ben with 2 right each and Ana faster, when the leaderboard shows, then Ana is first |
| POLL-8 | Polls copy into other events, and results export as a spreadsheet and as an image of the chart. | given results exported, when opened, then each option has its count |

## Examples

- 3 A, 1 B → A 75 %
- "Speed" + "speed" → one word × 2
- ratings 4, 5, 3 → 4.0
- hidden results → count only
