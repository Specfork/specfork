# Search

**Status:** Draft · **Prefix:** SRCH

## Purpose

Find messages and files across the channels a person can read.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Query | text | text | yes | ≤ 500 chars; words and modifiers per SRCH-2 |
| Query | sort | enum | yes | relevance (default), newest, oldest |
| Result | message, channel, snippet, highlights | ids, text, ranges | yes | snippet ≤ 300 chars |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SRCH-1 | Search covers only channels the searcher can read, including archived ones and DMs they are in. | given a private channel Ana is not in, when Ana searches a word only it contains, then nothing is found |
| SRCH-2 | Modifiers: `in:#channel`, `in:@user` (DM), `from:@user`, `has:file`, `has:link`, `has:reaction`, `is:thread`, `before:YYYY-MM-DD`, `after:YYYY-MM-DD`, `on:YYYY-MM-DD`; dates are in the searcher's time zone. | given messages on 1 and 3 May, when I search "after:2026-05-02", then only the 3 May message is found |
| SRCH-3 | Plain words must all appear (any order, case and accent insensitive, matching word starts); `"quoted phrases"` must appear as written; `-word` excludes. | given "Café menu" and "menu draft", when I search "cafe -draft", then only "Café menu" is found |
| SRCH-4 | Relevance ranks phrase matches over scattered words, then newer messages; `newest` and `oldest` sort by time only. | given an exact phrase match from 2024 and a scattered match from 2026, when sorted by relevance, then the 2024 message is first |
| SRCH-5 | File results match file names and, for text-based files, their text. | given a PDF containing "invoice", when I search "invoice has:file", then the PDF's message is found |
| SRCH-6 | Results come 20 per page; opening one jumps to the message in context ([MSG-10](messages.md)). | given 45 results, when I search, then 20 results and a next page are returned |
| SRCH-7 | Edited messages are found by their current text only; deleted messages are never found. | given a message edited from "apple" to "pear", when I search "apple", then it is not found |

## Examples

- "cafe -draft" over ["Café menu", "menu draft"] → ["Café menu"]
- "after:2026-05-02" over 1 May, 3 May → [3 May]
- 45 results → 20 + next page
- edited "apple" → "pear", search "apple" → none
