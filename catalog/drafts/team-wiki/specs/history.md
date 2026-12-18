# History

**Status:** Draft · **Prefix:** HIST

## Purpose

Know what changed, by whom, and get any earlier version back.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Version | page, number, body, title, author, at, message | ids, int, document, text, id, time, text | yes | one per publish; message ≤ 500 |
| Watch | user, target | ids | no | target: page, page with children, space |
| ChangeDigest | user, period | ids, enum | no | immediate, daily, weekly |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| HIST-1 | Each publish adds a version with the next number, the author, time and an optional change message. | given version 4, when Ana publishes, then version 5 by Ana is added |
| HIST-2 | Any two versions can be compared; added text is highlighted green, removed text red with a strike, and title changes shown. | given versions 2 and 5, when compared, then the differences between them are highlighted |
| HIST-3 | Restoring a version publishes its content as a new version; nothing is deleted. | given versions 1–5, when 2 is restored, then version 6 equals version 2 |
| HIST-4 | Space admins can delete a single old version (for example one that leaked a secret); the current version can't be deleted. | given the current version, when deletion is tried, then the error is `cannot_delete_current` |
| HIST-5 | The page shows "last updated by" with the date and a list of contributors. | given 3 people edited, when the page loads, then 3 contributors are listed |
| HIST-6 | Authors and people who edited a page watch it automatically; watchers are notified of publishes with the change message, but not of their own (`@specfork/notifications:NTFY-3`). | given Ana watching, when Ben publishes, then Ana is notified with Ben's message |
| HIST-7 | Users pick immediate notifications or a daily or weekly digest of changes to what they watch. | given a weekly digest and 4 changes, when the digest runs, then one email lists the 4 changes |
| HIST-8 | A space activity feed lists created, published, moved and deleted pages, newest first. | given a page moved, when the feed loads, then "moved" shows with the old and new parent |

## Examples

- version 4 → Ana publishes → version 5
- restore 2 of 1–5 → version 6 = version 2
- delete current version → `cannot_delete_current`
- weekly digest, 4 changes → one email
