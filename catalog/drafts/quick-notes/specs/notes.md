# Notes

**Status:** Draft · **Prefix:** NOTE

## Purpose

Capture text or a checklist in seconds, on any device, even offline.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Note | id, owner, title, kind, body, items | ids, text, enum, text, list | yes | kind: text, checklist; title ≤ 1,000; body ≤ 20,000 chars |
| Item | id, text, checked, indent, position | id, text, bool, 0–1, index | checklist | ≤ 1,000 items |
| Note | images, drawings, audio | lists of files | no | ≤ 10 images each ≤ 10 MB; audio ≤ 5 min |
| Note | created_at, edited_at, edited_by, version | time, time, id, int | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| NOTE-1 | A new note is saved as soon as it has a title, text, an item or an attachment; closing an empty one discards it. | given a new note with nothing typed, when closed, then no note exists |
| NOTE-2 | A text note can turn into a checklist (each line becomes an item) and back (each item becomes a line, checked ones prefixed "[x] "). | given lines "milk" and "eggs", when turned into a checklist, then there are 2 unchecked items |
| NOTE-3 | Checked items move below unchecked ones by default (a setting keeps them in place); "uncheck all" and "delete checked" act on the whole list. | given items a, b, c, when b is checked, then the order is a, c, then checked b |
| NOTE-4 | Items can be indented one level under the item above; checking a parent checks its children. | given parent with 2 sub-items, when the parent is checked, then all 3 are checked |
| NOTE-5 | Links in text are clickable and show a preview card with the page title. | given "https://example.org" in a note, when saved, then a link card with the page title shows |
| NOTE-6 | Images can be added from the camera or files; text in images can be copied out with OCR on request. | given a photo of a receipt, when "grab text" is used, then the recognised text is added to the note |
| NOTE-7 | Edits made offline are kept on the device and synced when back online; two offline edits of the same text are merged by line, and when they clash the later one wins and the earlier is kept as a copy note. | given the same line edited on two offline devices, when both sync, then one wins and a copy note holds the other |
| NOTE-8 | A note can be copied, sent as plain text to another app, or exported as text or Markdown. | given a checklist exported as Markdown, when saved, then items read "- [ ] milk" |
| NOTE-9 | Undo and redo cover every edit while the note is open. | given 3 edits, when undo is pressed 3 times, then the note is as it was opened |

## Examples

- empty new note closed → discarded
- "milk", "eggs" → checklist of 2
- check b in a, b, c → a, c, b(checked)
- offline clash → later wins, copy note keeps the other
