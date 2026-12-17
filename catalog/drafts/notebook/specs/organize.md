# Organize

**Status:** Draft · **Prefix:** ORG

## Purpose

Arrange notes in notebooks and tags, keep favourites at hand, and share with others.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Notebook | id, owner, name, stack, default | ids, text, text, bool | yes | name unique per owner; ≤ 1,000 |
| Tag | id, owner, name, parent | ids, text, id | no | nested; ≤ 10,000 |
| Shortcut | owner, target, position | ids, note or notebook or tag or search, index | no | ≤ 250 |
| NotebookShare | notebook, user or email, role | ids, text, enum | no | role: view, edit, edit_and_invite |
| NoteLink | note, token, enabled | ids, text, bool | no | public read-only link |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ORG-1 | Every note is in exactly one notebook; new notes go to the default notebook unless created inside another. | given default Inbox, when a note is created from home, then it is in Inbox |
| ORG-2 | Stacks group notebooks one level deep and can be collapsed. | given notebooks A and B dragged into stack Work, when the sidebar shows, then Work holds A and B |
| ORG-3 | Tags can nest; filtering by a parent tag includes its children's notes. | given tag travel/italy on a note, when filtered by travel, then the note shows |
| ORG-4 | Shortcuts pin notes, notebooks, tags and saved searches at the top of the sidebar. | given a saved search shortcut, when clicked, then the search runs |
| ORG-5 | Sharing a notebook gives people view, edit or edit-and-invite rights; they are notified and see it under "shared with me". | given Ana shares Trips with Ben as view, when Ben edits a note, then the error is `forbidden` |
| ORG-6 | A single note can be shared with people or published by public link, read-only; turning the link off breaks it at once. | given a public link turned off, when opened, then the response is not found |
| ORG-7 | Note lists sort by updated, created or title, and show as cards, list or snippets with thumbnails. | given sort by title, when listed, then notes are in A–Z order |
| ORG-8 | Deleted notes go to the trash and can be restored to their notebook; emptying the trash deletes them for good. | given a deleted note, when restored, then it is back in its notebook |
| ORG-9 | Several notes can be selected to move, tag, merge into one note (in selected order), or delete together. | given 3 notes merged, when done, then one note holds the 3 bodies and attachments in order |

## Examples

- created from home → in Inbox
- tag travel/italy, filter travel → shown
- viewer edits → `forbidden`
- 3 notes merged → one note in order
