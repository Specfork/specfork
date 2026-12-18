# Sources

**Status:** Draft · **Prefix:** SRC

## Purpose

Find, fetch and read the pages an answer is built on, fairly and safely.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Source | id, url, title, site, published_at, fetched_at, text, kind | ids, url, text, text, date, time, text, enum | yes | kind: web, news, academic, video, file; text ≤ 200 KB kept |
| Focus | question, kind, sites | ids, enum, list | no | kind: all, academic, news, video, discussions, own files |
| FileSource | thread, file, pages, text | ids, file, int, text | no | PDF, text and office files ≤ 25 MB; ≤ 10 per thread |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SRC-1 | Web results come from one or more search providers; duplicates by URL (ignoring tracking parameters) are merged. | given the same article with and without utm parameters, when merged, then it appears once |
| SRC-2 | Pages are fetched within 10 s each, respecting their robots rules for the app's agent; pages that fail or block are skipped and not cited. | given a page disallowing the app's agent, when fetched, then it is skipped |
| SRC-3 | Only the readable main text of a page is used; navigation, ads and scripts are dropped. | given a news page, when read, then menus and ads aren't in the text |
| SRC-4 | Focus limits results to a kind (academic papers, news, video transcripts, forum discussions) or to sites the user lists (`site:` in the question also works). | given "site:example.org rates", when searched, then every source is on example.org |
| SRC-5 | News questions prefer sources published recently and show each source's date. | given "latest election results", when answered, then sources show dates and the newest come first |
| SRC-6 | Uploaded files can be the only source or added to web sources; citations point to file pages. | given a PDF uploaded and "own files" focus, when answered, then citations point to its pages |
| SRC-7 | Fetching never reaches private or loopback addresses. | given a result URL resolving to 127.0.0.1, when fetched, then it is skipped |
| SRC-8 | Each answer lists all sources read, those cited first, with site names and links. | given 8 read and 5 cited, when the list shows, then the 5 cited come first |

## Examples

- same article with utm tags → one source
- robots disallow → skipped
- "site:example.org" → only example.org sources
- URL resolving to 127.0.0.1 → skipped
