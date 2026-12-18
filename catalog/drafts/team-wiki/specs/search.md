# Search

**Status:** Draft · **Prefix:** SRCH

## Purpose

Find the right page in seconds, only among pages the person may see.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Query | text, space, author, updated, type, labels | text, ids, ids, range, enum, list | yes | type: page, attachment, comment |
| Hit | page, title, snippet, score | ids, text, text, number | yes | 20 per page of results |
| Label | page, name | ids, text | no | lowercase, `[a-z0-9-]{1,50}` |
| RecentView | user, page, at | ids, time | yes | last 50 per user |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SRCH-1 | Search matches page titles, bodies, comments, labels and text in attached PDFs and office files; title matches rank first. | given "onboarding" in one title and in another body, when searched, then the title match is first |
| SRCH-2 | Results never include pages the searcher can't view, including from restricted subtrees. | given a restricted page with the word, when Ben searches it, then it isn't listed |
| SRCH-3 | Words match in other forms (plural, past tense) of the team's language; quotes force an exact phrase. | given "deploying", when searched, then a page with "deploy" is found |
| SRCH-4 | Filters narrow by space, author, last updated, type and label, and can be combined. | given space HR and label policy, when searched, then only HR pages labelled policy show |
| SRCH-5 | New and changed pages are searchable within 10 s of publishing. | given a page published now, when searched 10 s later, then it is found |
| SRCH-6 | The quick search box shows recently viewed pages before typing and title matches while typing. | given nothing typed, when opened, then recently viewed pages are listed |
| SRCH-7 | Labels are added on pages; a label page lists every page with it. | given 3 pages labelled policy, when the label page opens, then it lists 3 |

## Examples

- title match beats body match
- restricted page → not in Ben's results
- "deploying" → finds "deploy"
- published now → searchable within 10 s
