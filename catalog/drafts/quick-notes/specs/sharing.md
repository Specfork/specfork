# Sharing

**Status:** Draft · **Prefix:** SHR

## Purpose

Keep a note together with other people, such as a family shopping list.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Collaborator | note, user or email, added_by, at | ids, text, id, time | yes | ≤ 50 per note |
| PersonalView | note, user, pinned, color, labels, state, position | ids, bool, enum, ids, enum, index | yes | each person's own |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHR-1 | The owner adds people by email; they see the note in their grid and can edit it at once. | given Ana shares a list with Ben, when Ben opens his grid, then the list is there |
| SHR-2 | Edits of every collaborator appear for the others within 2 s while they have the note open. | given Ana and Ben on the same list, when Ben checks an item, then Ana sees it checked within 2 s |
| SHR-3 | Pin, colour, labels, archive and order are personal: one person archiving a shared note doesn't archive it for others. | given Ben archives the shared list, when Ana opens her grid, then the list is still there |
| SHR-4 | Collaborators can't add or remove others; only the owner can, and only the owner deletes the note for everyone; others "remove from my notes". | given Ben (collaborator) deletes the note, when Ana looks, then she still has it |
| SHR-5 | People are notified when a note is shared with them; changes by others show who made them at the bottom of the note. | given Ben edited last, when Ana opens the note, then "edited by Ben" shows |
| SHR-6 | An email without an account gets an invite; the note appears once they sign up with that email. | given an invite to c@x.co, when C signs up, then C sees the note |

## Examples

- Ana shares list with Ben → in Ben's grid
- Ben checks an item → Ana sees it in ≤ 2 s
- Ben archives → still active for Ana
- Ben deletes → removed only for Ben
