# Sharing

**Status:** Draft · **Prefix:** SHARE

## Purpose

Control who can read, comment on and edit a document, and move documents in and out.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Access | document, principal, role | ids, user or group or team or link, enum | yes | role: viewer, commenter, editor, owner |
| LinkSetting | document, scope, role | ids, enum, enum | yes | scope: restricted, team, anyone |
| Folder | id, owner, name, parent | ids, text, id | no | access set on a folder applies to its documents |
| Restrictions | document, no_download_print_copy | ids, bool | no | for viewers and commenters |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHARE-1 | Owners and editors share with people, groups or the team as viewer, commenter or editor; people are notified with an optional message. | given Ana shares with Ben as commenter, when Ben opens it, then he can comment but not edit |
| SHARE-2 | Link sharing is restricted (only listed people), team (anyone signed in to the team) or anyone with the link, at a chosen role. | given anyone-with-link as viewer, when an anonymous visitor opens it, then it shows read-only |
| SHARE-3 | Only owners change the owner, delete the document, or (if set) let editors re-share. | given editors can't share, when Ben (editor) shares, then the error is `forbidden` |
| SHARE-4 | Viewers and commenters can be stopped from downloading, printing and copying. | given restrictions on, when a viewer presses copy, then nothing is copied |
| SHARE-5 | Documents export as the common word-processing format, PDF, plain text, HTML and Markdown, keeping headings, lists, tables, images and comments where the format allows. | given a document with a table exported to the word-processing format, when opened elsewhere, then the table is there |
| SHARE-6 | Importing a word-processing file converts it to an editable document, reporting features that couldn't be kept. | given a file with an unsupported macro, when imported, then the macro is dropped and reported |
| SHARE-7 | Deleted documents stay in the trash for 30 days and can be restored by their owner. | given a deleted document, when restored within 30 days, then it is back with its sharing |

## Examples

- commenter → comments only
- anyone with link, viewer → read-only for anonymous
- editor re-shares when not allowed → `forbidden`
- export with table → table kept
