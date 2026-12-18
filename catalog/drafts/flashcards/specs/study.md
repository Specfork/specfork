# Study

**Status:** Draft · **Prefix:** STDY

## Purpose

Offer different ways to practise, from quick flips to real tests.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Session | id, user, deck, mode, started_at, cards, results | ids, enum, time, list, list | yes | mode: flip, learn, write, test, match |
| Result | session, card, correct, answer, time_ms | ids, bool, text, int | yes | — |
| StudyOptions | user, deck, answer_with, shuffle, starred_only | ids, enum, bool, bool | no | answer_with: front, back, both |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| STDY-1 | Flip mode shows one side; tapping flips; swiping right marks known and left marks still learning. | given a left swipe, when done, then the card is in "still learning" |
| STDY-2 | Learn mode asks each card first as multiple choice (4 options from the deck) and, once right, as typed answer; wrong cards come back later in the session until right twice. | given a card answered wrong, when the round ends, then it is asked again |
| STDY-3 | Typed answers are checked ignoring case, extra spaces and surrounding punctuation; accents count unless the user turns that off; the user can override "I was right". | given "Katze " for "Katze", when checked, then it is correct |
| STDY-4 | Test mode makes a test of chosen question types and count, then scores it and lists wrong answers. | given 20 questions and 16 right, when finished, then the score is 80 % |
| STDY-5 | Match mode shows 6 pairs to match against the clock; a wrong match adds 1 s; the best time is kept per deck. | given 2 wrong matches, when finished in 20 s, then the time is 22 s |
| STDY-6 | Answers in any mode also feed the spaced repetition schedule ([SRS](review.md)). | given a card right in learn mode, when the session ends, then its next review moves later |

## Examples

- left swipe → still learning
- "Katze " → correct
- 16 of 20 → 80 %
- 20 s with 2 misses → 22 s
