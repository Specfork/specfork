# Recording

**Status:** Draft · **Prefix:** REC

## Purpose

Capture enough to replay a visit faithfully, without capturing what visitors type or anything private.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Site | id, team, domain, site_key, sample_percent, consent_required | ids, text, text, 1–100, bool | yes | — |
| Session | id, site, visitor_id, started_at, duration_s, pages, country, device, browser, os, screen | ids, text, time, int, int, text, enum, text, text, size | yes | visitor_id random, first-party, no IP stored |
| Event | session, at_ms, kind, data | ids, int, enum, json | yes | kind: full_snapshot, mutation, mouse_move, click, scroll, input, resize, page_view, console_error |
| MaskRule | site, selector, kind | ids, css, enum | no | kind: mask_text, block_element, unmask |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REC-1 | The script takes a full snapshot of the page on load and then records page changes, mouse positions (sampled every 50 ms), clicks, scrolls and resizes with their times. | given a visitor opening a menu, when replayed, then the menu opens at the same moment |
| REC-2 | Text typed into inputs is never recorded: each character is replaced by `*` before sending; password and payment fields are never captured at all. | given "hello" typed in a field, when the session is stored, then it holds "*****" |
| REC-3 | Elements matching block rules are replaced by an empty box of the same size; mask rules replace their text with `*`; this happens in the browser before sending. | given a block rule on .account, when recorded, then the account panel shows as a grey box |
| REC-4 | Recording starts only after consent when the site requires it, and never when the browser sends a do-not-track or global privacy signal. | given consent required and not given, when the page loads, then nothing is sent |
| REC-5 | Sampling records the chosen percentage of new visitors; a sampled visitor stays sampled for their session. | given sample 10 %, when 1,000 visitors come, then about 100 sessions are kept (± 3 %) |
| REC-6 | Events are sent in compressed batches every 5 s and on page hide; the script adds no more than 50 KB to the page and spends under 5 ms per event batch on the main thread. | given recording on, when measured, then batch work stays under 5 ms |
| REC-7 | A session ends after 30 minutes of inactivity; pages of one visit in the same tab are one session. | given 3 pages in 10 minutes, when stored, then one session holds them |
| REC-8 | Sessions are kept 90 days, and a visitor deletion request removes all their sessions. | given a deletion for visitor v, when done, then none of v's sessions remain |

## Examples

- "hello" typed → "*****"
- block rule → grey box
- consent missing → nothing sent
- 3 pages in 10 min → one session
