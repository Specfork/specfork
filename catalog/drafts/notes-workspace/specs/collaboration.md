# Collaboration

**Status:** Draft · **Prefix:** COL

## Purpose

Several people edit a page at the same time, see each other, discuss in comments, and can roll back.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Comment | id, page, author | ids | yes | — |
| Comment | block | block id | no | null = comment on the whole page |
| Comment | thread | comment id | no | null = starts a thread |
| Comment | text | rich text | yes | 1–5,000 chars |
| Comment | resolved_at, resolved_by | time, user id | no | set on the thread's first comment |
| Version | id, page, created_at, authors | ids, time, list of user ids | yes | — |
| Version | content | snapshot of title, properties and blocks | yes | — |
| Presence | page, user, cursor_block?, last_seen | ids, time | yes | dropped 30 s after last_seen |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| COL-1 | Edits by several people on one page merge without losing either: concurrent edits to different blocks both apply; concurrent edits to the same block's text merge character by character. | given Ana and Ben edit different blocks at the same time, when both save, then both changes are on the page |
| COL-2 | Changes reach other open sessions of the page within 2 seconds, with no reload. | given Ana and Ben on one page, when Ana types "x", then Ben sees "x" within 2 s |
| COL-3 | People with the page open are listed with their avatars and the block they are in; a person drops off 30 s after their last activity. | given Ben closed the page 31 s ago, when Ana looks at the page, then Ben is not listed |
| COL-4 | Users with `comment` or higher add comments on a block or the page, and reply in threads. | given a viewer with `view` only, when they comment, then the error is `forbidden` |
| COL-5 | Comment authors edit and delete their own comments; users with `full` delete any comment. | given Ben's comment, when Ana with `edit` deletes it, then the error is `forbidden` |
| COL-6 | Resolving a thread hides it from the page and keeps it in a "Resolved" list where it can be reopened. | given an open thread, when I resolve it, then it is only listed under Resolved |
| COL-7 | New comments notify the page's followers: the page creator, everyone who commented on the thread, and everyone mentioned (`@specfork/notifications`, type `comment`), never the author (`@specfork/notifications:NTFY-3`). | given Ana created page P and Ben comments, when the comment is saved, then Ana gets one `comment` notification and Ben none |
| COL-8 | A version is saved after 10 minutes without edits following a change, and at most one per 10 minutes while editing continues; it records who edited. | given edits at 10:00 and 10:05 then none, when it is 10:15, then one version exists listing the editors |
| COL-9 | Versions are kept 30 days; restoring one replaces the page's title, properties and blocks with the snapshot and saves the replaced state as a new version first. | given versions v1 and v2, when I restore v1, then the page equals v1 and v3 holds the state before restore |
| COL-10 | Deleting a block deletes its comment threads; they reappear if a version restore brings the block back. | given a block with a thread, when I delete the block and restore the version before, then the thread is shown again |

## Examples

- Ana edits block 1, Ben edits block 2 at once → both edits kept
- edits 10:00, 10:05, idle → one version at 10:15
- restore v1 (current v2) → page = v1, new v3 = old state
- viewer comments → `forbidden`
