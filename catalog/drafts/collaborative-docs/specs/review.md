# Review

**Status:** Draft · **Prefix:** REV

## Purpose

Discuss and propose changes without overwriting the author, and keep every past version.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Comment | id, document, anchor, author, text, replies, resolved, assignee | ids, range, id, text, list, bool, id | yes | ≤ 10,000 chars |
| Suggestion | id, document, author, kind, range, content, status | ids, id, enum, range, json, enum | yes | kind: insert, delete, format; status: open, accepted, rejected |
| Version | document, at, authors, name | ids, time, list, text | yes | grouped edits; named versions kept forever |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REV-1 | Comments attach to selected text and follow it as the document changes; if the text is deleted, the comment stays listed with the quoted text. | given commented text deleted, when the panel opens, then the comment shows the original quote |
| REV-2 | `@name` in a comment notifies that person and, with "assign", makes it a task for them until resolved. | given a comment assigned to Ben, when posted, then Ben is notified and sees it in his assigned list |
| REV-3 | In suggestion mode, typing creates suggestions shown in color with strike-through for deletions; the document's text stays unchanged until accepted. | given a suggested deletion, when the document is exported without suggestions, then the text is still there |
| REV-4 | Editors accept or reject suggestions one by one or all at once; commenters can only suggest. | given a commenter, when they type, then their change is a suggestion |
| REV-5 | Version history groups edits by time and author; any version can be viewed with changes highlighted, named, copied as a new document, or restored. | given version "Draft 1" restored, when done, then the document equals it and the history keeps the current version |
| REV-6 | Resolved comments and accepted suggestions remain viewable in the history. | given a resolved comment, when "show resolved" is on, then it is listed |

## Examples

- commented text deleted → comment keeps the quote
- assigned to Ben → Ben notified
- suggested deletion → text unchanged until accepted
- restore "Draft 1" → current kept in history
