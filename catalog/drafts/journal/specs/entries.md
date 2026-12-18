# Entries

**Status:** Draft · **Prefix:** ENT

## Purpose

Write down a day with as much context as wanted, with almost no effort.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Journal | id, owner, name, color, encrypted | ids, text, color, bool | yes | ≤ 100 |
| Entry | id, journal, date, timezone, body, media, place, weather, tags, starred, template | ids, id, time, tz, Markdown, list, {name, lat, lng}, {temp_c, condition}, list, bool, id | yes | body ≤ 1 MB; ≤ 30 media |
| Media | entry, kind, file, taken_at | ids, enum, file, time | no | kind: photo, video, audio, drawing, pdf |
| Template | owner, name, body | ids, text, Markdown | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ENT-1 | A new entry takes the current date and time, place (if location is allowed) and the weather there, all editable. | given location allowed, when an entry is created, then place and weather are filled |
| ENT-2 | Entries can be dated in the past; adding a photo offers to use its date and place. | given a photo taken 3 June in Rome, when added to a new entry, then the app offers 3 June and Rome |
| ENT-3 | Each entry keeps its own time zone, so it shows the local time where it was written. | given an entry written at 20:00 in Tokyo, when viewed in Berlin, then it shows 20:00 Tokyo |
| ENT-4 | Text uses Markdown formatting with headings, lists, checkboxes, quotes and links. | given "- [ ] call mum", when shown, then a checkbox appears |
| ENT-5 | Entries belong to one journal and can be moved; the "all entries" view combines journals. | given an entry moved to Travel, when Travel opens, then it is there |
| ENT-6 | Search finds entries by text, tags, place, weather, date range and journal. | given "beach" and tag summer, when searched, then matching entries show |
| ENT-7 | Templates prefill new entries, for example a daily gratitude list. | given the template "Gratitude", when used, then the entry starts with its 3 prompts |
| ENT-8 | Audio entries can be transcribed into text on the device. | given a 1-minute audio note, when transcribed, then its text is added to the entry |

## Examples

- location allowed → place and weather filled
- Rome photo from 3 June → offers 3 June, Rome
- Tokyo 20:00 viewed in Berlin → 20:00 Tokyo
- "- [ ] call mum" → checkbox
