# Answers

**Status:** Draft · **Prefix:** ANS

## Purpose

Turn a question into a short, sourced answer the reader can check.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Question | id, thread, text, mode, asked_at | ids, text, enum, time | yes | ≤ 4,000 chars; mode: quick, deep |
| SearchPlan | question, queries | ids, list of text | yes | quick ≤ 3 queries; deep ≤ 20 |
| Answer | question, text, citations, model, sources_used, status | ids, Markdown, list, text, list, enum | yes | status: streaming, done, failed, stopped |
| Citation | answer, number, source, quote_span | ids, int, id, range | yes | numbers start at 1 in order of first use |
| Related | answer, questions | ids, list | no | 3–5 suggested follow-ups |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ANS-1 | A question is rewritten into search queries; quick mode runs up to 3 and reads up to 8 sources; deep mode searches in rounds, up to 20 queries and 40 sources, showing its steps. | given deep mode, when an answer is made, then the steps list each query run |
| ANS-2 | The answer is written only from the fetched sources; each sentence with a fact ends with citations like [1][3] linking to those sources. | given an answer, when its citations are checked, then every number links to a source in the list |
| ANS-3 | Citation numbers follow order of first use and are the same in the text and the source list. | given sources used in order B, A, when shown, then B is [1] and A is [2] |
| ANS-4 | Hovering or tapping a citation shows the source's title, site and the passage used. | given [2] tapped, when shown, then source 2's title and passage appear |
| ANS-5 | When the sources don't answer the question, the answer says so and shows what was found, rather than answering from the model's memory. | given no source mentions the asked figure, when answered, then it says the figure wasn't found |
| ANS-6 | The answer streams as it is written, with sources shown first; the user can stop it, keeping the text so far. | given stop pressed, when the stream ends, then the partial answer is kept with status stopped |
| ANS-7 | Questions about the current time, maths or unit conversions are answered directly with a note on how, without web search. | given "what is 15 % of 240", when asked, then the answer is 36 with no sources |
| ANS-8 | After each answer, 3–5 related questions are suggested; clicking one asks it as a follow-up. | given an answer, when done, then 3 to 5 related questions show |
| ANS-9 | Users can rewrite an answer with another model or mode; earlier versions stay viewable. | given an answer rewritten, when versions are opened, then both are listed |

## Examples

- sources used B then A → B [1], A [2]
- no source has the figure → says not found
- "15 % of 240" → 36, no sources
- stop mid-answer → partial kept
