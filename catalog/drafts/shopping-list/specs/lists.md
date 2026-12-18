# Lists

**Status:** Draft · **Prefix:** LIST

## Purpose

Keep lists everyone in the household can change and see at once.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| List | id, owner, name, store, members, created_at | ids, text, id, list, time | yes | ≤ 100 lists per user |
| Member | list, user or email, joined_at | ids, text, time | yes | ≤ 20 per list |
| Change | list, item, kind, by, at | ids, enum, id, time | yes | for live sync and "added by" |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LIST-1 | A list is shared by email or link; members add, edit, check and delete items; only the owner deletes the list or removes members. | given Ben (member), when he deletes the list, then the error is `forbidden` |
| LIST-2 | Changes appear on every member's phone within 2 s while online. | given Ana checks off milk, when Ben looks, then milk is checked within 2 s |
| LIST-3 | Lists work offline; changes made offline sync when back online, and a checked item stays checked if anyone checked it. | given Ana offline checks eggs, when online, then eggs are checked for all |
| LIST-4 | Members can turn on a notification when someone adds items, grouped so one shopping trip sends at most one notification per 10 minutes. | given 5 items added in 3 minutes, when notified, then one notification lists 5 |
| LIST-5 | Each item shows who added it on long press. | given Ben added bread, when Ana long-presses, then it says added by Ben |
| LIST-6 | "Clear checked" removes checked items into history; undo brings them back for 10 s. | given clear checked, when undo is pressed within 10 s, then they return |

## Examples

- member deletes list → `forbidden`
- Ana checks milk → Ben sees it in ≤ 2 s
- offline check → synced
- 5 items in 3 minutes → one notification
