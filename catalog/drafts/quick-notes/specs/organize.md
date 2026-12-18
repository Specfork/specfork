# Organize

**Status:** Draft · **Prefix:** ORG

## Purpose

Keep many notes tidy and find any one of them at once.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Note | pinned, color, background, labels, position, state | bool, enum, enum, ids, index, enum | yes | 12 colours; state: active, archived, trashed |
| Label | id, owner, name | ids, text | yes | name 1–50, unique per owner; ≤ 500 |
| Trash | note, trashed_at | ids, time | no | emptied after 7 days |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ORG-1 | Notes show as cards in a grid or list, pinned ones first, each group in the user's order; dragging changes the order. | given a pinned note and 2 others, when the grid loads, then the pinned note is first |
| ORG-2 | Cards show the title, the start of the text or the first 10 items, the first image, labels and reminder. | given a checklist of 15 items, when its card shows, then 10 items and "+5" appear |
| ORG-3 | Labels are created while typing `#name` in a note or from the label menu; a label view lists its notes; renaming a label renames it on every note. | given "#trip" typed in a note, when saved, then the note has label trip |
| ORG-4 | Archiving removes a note from the main view but keeps it searchable; pinning an archived note brings it back. | given an archived note, when searched, then it is found |
| ORG-5 | Deleted notes stay in the trash for 7 days, can be restored, and are then deleted for good. | given a note trashed 8 days ago, when the trash loads, then it isn't there |
| ORG-6 | Search matches title, text, items, labels and text in images as the user types, and filters by type (lists, images, reminders), colour and label. | given colour filter yellow and text "milk", when searched, then only yellow notes with milk show |
| ORG-7 | Several cards can be selected to pin, colour, label, archive or delete together. | given 3 selected notes, when archived, then all 3 are archived |

## Examples

- pinned + 2 others → pinned first
- 15 items → 10 shown "+5"
- "#trip" typed → label trip
- trashed 8 days ago → gone
