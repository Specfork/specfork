# Snippets

**Status:** Draft · **Prefix:** SNIP

## Purpose

Turn pasted text into a readable, short-lived or private link.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Snippet | id, slug, owner, title, description, files, visibility, expires_at, burn_after_read, password_hash, encrypted, created_at | ids, text, id, text, text, list, enum, time, bool, hash, bool, time | yes | slug 8 random chars; ≤ 10 files |
| File | snippet, name, language, content | ids, text, text, text | yes | ≤ 1 MB each |
| Expiry | choice | enum | yes | 10 minutes, 1 hour, 1 day, 1 week, 1 month, never (accounts only) |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SNIP-1 | A snippet holds one or more named files; the language of each is taken from its extension or detected from its content and can be chosen by hand. | given a file named app.py, when shown, then it is highlighted as that language |
| SNIP-2 | Expired snippets are deleted at their expiry and the link answers "expired". | given expiry 1 hour, when 61 minutes pass, then the link shows expired |
| SNIP-3 | Burn after reading shows the snippet once to the first viewer after a confirmation click (so link previews don't burn it), then deletes it. | given burn on, when the first viewer confirms, then a second viewer gets "deleted" |
| SNIP-4 | A password, if set, is asked before the snippet shows; 10 wrong tries in a minute block that viewer for 10 minutes. | given a wrong password, when entered, then the content stays hidden |
| SNIP-5 | Encrypted snippets are encrypted in the browser with a key kept in the link's fragment (after #), which is never sent to the server. | given an encrypted snippet, when the server's copy is read, then it is ciphertext |
| SNIP-6 | Anonymous snippets can't be edited after creation; owners edit theirs, creating a revision ([SHR-3](sharing.md)). | given an anonymous snippet, when an edit is tried, then the error is `not_owner` |
| SNIP-7 | Anonymous posting is limited to 10 snippets per hour per network address, checked without storing the address beyond the hour. | given 10 snippets this hour, when an 11th is posted, then the error is `rate_limited` |

## Examples

- app.py → highlighted
- expiry 1 hour → expired after 61 minutes
- burn after reading → second viewer gets deleted
- encrypted → server holds ciphertext
