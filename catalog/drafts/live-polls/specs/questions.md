# Questions

**Status:** Draft · **Prefix:** QA

## Purpose

Let everyone ask, let the crowd decide what matters, and keep the questions clean.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Question | id, event, author_name, text, status, upvotes, highlighted, asked_at | ids, text, text, enum, int, bool, time | yes | ≤ 300 chars; status: pending, live, answered, archived, rejected |
| Upvote | question, participant | ids | yes | one per participant |
| QaSettings | event, moderation, anonymous_allowed, upvotes_on, replies_on | ids, bool, bool, bool, bool | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| QA-1 | Participants ask questions with their name or anonymously (if allowed); with moderation on, questions wait as pending until a moderator approves them. | given moderation on, when a question is asked, then only moderators see it |
| QA-2 | Participants upvote others' questions once each; questions sort by upvotes (or newest, as each viewer picks). | given questions with 5 and 12 upvotes, when sorted by popular, then 12 is first |
| QA-3 | The presenter highlights the question being answered on the big screen and marks it answered, which moves it to the answered list. | given a highlighted question, when marked answered, then it leaves the live list |
| QA-4 | Moderators edit typos, reject, or archive questions; the author is told when theirs is rejected. | given a rejected question, when done, then its author sees it was not accepted |
| QA-5 | Questions with offensive words are held for moderation even when moderation is off. | given a filtered word, when asked, then the question is pending |
| QA-6 | After the event, questions export with upvotes and status. | given 30 questions, when exported, then 30 rows are written |

## Examples

- moderation on → pending, moderators only
- 5 vs 12 upvotes → 12 first
- answered → leaves live list
- filtered word → held
