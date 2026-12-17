# Threads

**Status:** Draft · **Prefix:** THR

## Purpose

Keep a line of questions together, find it later, and share it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Thread | id, owner, title, questions, collection, visibility | ids, text, list, id, enum | yes | visibility: private, link |
| Collection | id, owner, name, instructions, members | ids, text, text, list | no | instructions ≤ 2,000 chars added to every answer in it |
| Usage | user, day, quick_count, deep_count | ids, date, int, int | yes | limits per plan |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| THR-1 | A follow-up uses the earlier questions and answers of the thread to understand what "it" or "that" refers to, and searches again. | given "who founded it?" after a question about a company, when asked, then the search is about that company's founders |
| THR-2 | The first question titles the thread; the owner can rename it. | given a first question, when the thread is saved, then the title is a short form of it |
| THR-3 | History lists threads newest first, searchable by title and text; the user can delete one or all, and turn history off. | given history off, when questions are asked, then no threads are kept |
| THR-4 | Collections group threads and give extra instructions (for example "answer for a beginner") to every new answer in them; members of a shared collection see its threads. | given instructions "answer in German", when asked in the collection, then the answer is in German |
| THR-5 | Sharing a thread by link shows its questions, answers and sources read-only; anyone can continue it as their own copy. | given a shared link, when Ben asks a follow-up, then a copy owned by Ben is made |
| THR-6 | Daily limits apply per user (signed out: 5 quick; free: 50 quick and 3 deep); over the limit the error is `limit_reached` with the reset time. | given a free user with 3 deep answers today, when a 4th is asked, then the error is `limit_reached` |
| THR-7 | Answers can be exported as Markdown or PDF with their citations as footnotes. | given an answer with 3 citations, when exported as Markdown, then it ends with 3 footnotes |

## Examples

- "who founded it?" → resolved to the earlier company
- 4th deep answer on free → `limit_reached`
- shared thread + Ben's follow-up → Ben's own copy
- history off → nothing kept
