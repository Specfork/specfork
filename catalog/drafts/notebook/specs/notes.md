# Notes

**Status:** Draft · **Prefix:** NOTE

## Purpose

Write rich notes that can hold anything, from to-dos to scanned receipts.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Note | id, notebook, title, body, created_at, updated_at, source_url, location | ids, text, rich document, time, time, url, point | yes | title ≤ 255; note ≤ 200 MB with attachments |
| Attachment | id, note, file, name, type, size, hash, recognized_text | ids, file, text, text, int, hex, text | no | any file type; ≤ 200 MB each |
| Task | id, note, text, done, due, reminder, assignee | ids, text, bool, time, time, id | no | — |
| Template | id, owner, name, body | ids, text, document | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| NOTE-1 | The editor supports headings, lists, checklists, tables, code blocks, quotes, dividers, highlights and links; formatting survives copy and paste between notes. | given a table copied from one note, when pasted into another, then it is a table |
| NOTE-2 | Any file can be attached; images and PDFs show inline with a page viewer, other files as cards that open in the system app. | given a PDF attached, when the note opens, then its pages can be scrolled inline |
| NOTE-3 | Tasks in a note have due dates and reminders and also appear in a task list across all notes, sorted by due date. | given 3 tasks in 2 notes, when the task list opens, then all 3 show by due date |
| NOTE-4 | A reminder on a task or note notifies at its time and shows in a reminders list. | given a reminder at 09:00, when 09:00 comes, then the user is notified |
| NOTE-5 | Note links (`note://<id>`) open another note and keep working after it moves or is renamed. | given a link to note X, when X moves notebooks, then the link still opens X |
| NOTE-6 | New notes can start from a template; templates are made from any note. | given a template "Meeting", when used, then the new note has its headings |
| NOTE-7 | Notes keep a version history for 30 days on the server; any version can be viewed and restored as the current one. | given a version from 3 days ago, when restored, then the note matches it and the replaced text is a version too |
| NOTE-8 | Typing autosaves within 2 s; the note's last edit time and device show at the bottom. | given typing stops, when 2 s pass, then the note is saved |

## Examples

- table copied between notes → still a table
- 3 tasks in 2 notes → task list of 3
- note X moved → link still opens X
- restore 3-day-old version → current, old text kept
