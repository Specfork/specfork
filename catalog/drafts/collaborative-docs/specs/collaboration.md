# Collaboration

**Status:** Draft · **Prefix:** COLLAB

## Purpose

Let many people type in one document at once without losing anyone's work.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Operation | document, author, base_version, changes, at | ids, id, int, json, time | yes | — |
| Presence | document, user, cursor, selection, color | ids, position, range, color | no | — |
| OfflineCopy | device, document, pending_operations | ids, list | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| COLLAB-1 | Edits from all editors merge character by character so everyone ends with the same text, whatever order the server receives them in. | given Ana types "x" at 5 and Ben deletes 1–3 at once, when both apply, then both editors show the same text with x kept |
| COLLAB-2 | Other people's edits appear within 500 ms on a normal connection. | given two editors, when Ana types, then Ben sees it within 500 ms |
| COLLAB-3 | Each editor's cursor and selection show in their color with their name; viewers' avatars show at the top. | given Ben selecting a paragraph, when Ana looks, then it is highlighted in Ben's color |
| COLLAB-4 | Documents opened before going offline can be edited offline; edits merge when back online. | given 10 minutes offline editing, when online, then the edits merge into the shared document |
| COLLAB-5 | Changes save continuously; "all changes saved" shows once the server has every edit. | given typing stops, when the server confirms, then "all changes saved" shows |
| COLLAB-6 | Undo undoes only the user's own edits. | given Ana and Ben both typed, when Ana undoes, then only her typing is removed |
| COLLAB-7 | Up to 100 people edit at once; more join as viewers until a seat frees. | given 100 editors, when a 101st opens with edit rights, then they get view mode with a notice |

## Examples

- concurrent insert and delete → same text everywhere
- Ana types → Ben sees in ≤ 500 ms
- offline edits → merged
- 101st editor → view mode
