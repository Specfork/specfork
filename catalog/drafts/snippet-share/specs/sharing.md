# Sharing

**Status:** Draft · **Prefix:** SHR

## Purpose

Control who sees a snippet, and let people reuse and improve it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Visibility | snippet, kind | ids, enum | yes | public (listed), unlisted (link only), private (owner only) |
| Revision | snippet, number, files, at | ids, int, list, time | yes | — |
| Fork | snippet, source, owner | ids, id, id | no | — |
| Star | snippet, user | ids | no | — |
| Report | snippet, reason, at | ids, enum, time | no | reason: malware, credentials, abuse, other |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHR-1 | Public snippets are listed on the owner's profile and in recent public snippets; unlisted ones only by link; private ones only to the owner. | given an unlisted snippet, when the recent list loads, then it isn't there |
| SHR-2 | Every file has a raw view (plain text) and a download; the whole snippet downloads as a ZIP. | given /raw/<slug>/app.py, when fetched, then the response is plain text of that file |
| SHR-3 | Each edit makes a revision; revisions show line diffs between them. | given revision 2 changed one line, when compared with 1, then that line is marked |
| SHR-4 | Signed-in users fork a snippet into their own copy linked to the source; the source shows its fork count. | given Ben forks Ana's snippet, when done, then Ana's shows 1 fork |
| SHR-5 | An embed code shows a snippet with highlighting inside another web page. | given the embed in a page, when loaded, then the highlighted code shows |
| SHR-6 | Public snippets are scanned for secrets (keys, tokens) when posted; found ones warn the author before publishing. | given a snippet with a private key, when posted public, then a warning asks to confirm |
| SHR-7 | Anyone can report a snippet; reported snippets with 3 reports are hidden until reviewed. | given 3 reports, when the third arrives, then the snippet is hidden |

## Examples

- unlisted → not in recent
- raw URL → plain text
- Ben forks → Ana's shows 1 fork
- private key in public snippet → warning
