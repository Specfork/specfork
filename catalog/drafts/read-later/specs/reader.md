# Reader

**Status:** Draft · **Prefix:** READ

## Purpose

Read comfortably, on any device, online or not, and pick up where you stopped.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ReaderSettings | user, font, size, line_height, width, theme, justify | ids, enum, int, number, enum, enum, bool | yes | theme: light, sepia, dark, follow system |
| Progress | item, user, position, percent, updated_at | ids, text, 0–100, time | yes | position is a paragraph and offset |
| OfflineSet | device, items | ids, list | yes | newest 500 unread items by default |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| READ-1 | The reader shows title, site, author, date, reading time and the clean content with the user's font, size, spacing, width and theme. | given dark theme and size 20, when an item opens, then it shows dark at size 20 |
| READ-2 | Reading progress saves every 5 s and when leaving; opening the item on another device scrolls to that place. | given progress 60 % on the phone, when opened on the laptop, then it opens at the same paragraph |
| READ-3 | Items reaching 100 % can be archived automatically if the user turns it on. | given auto-archive on, when the end is reached, then the item is archived |
| READ-4 | Phone and desktop apps download the content and images of the offline set so they read without a network. | given flight mode, when an unread item opens, then its text and images show |
| READ-5 | Text-to-speech reads an article aloud with speed 0.5×–3×, continues in the background, and moves to the next item in the list when done if chosen. | given speed 1.5×, when listening, then playback runs at 1.5× |
| READ-6 | Links inside an article open in the browser, or can be saved to the list with a long press. | given a long press on a link, when "save" is chosen, then that URL is saved |
| READ-7 | The original page is one tap away. | given "view original", when tapped, then the source URL opens |

## Examples

- 60 % on phone → same paragraph on laptop
- auto-archive at the end → archived
- flight mode → offline items readable
- speed 1.5× → plays at 1.5×
