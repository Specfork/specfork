# Daily notes, templates and tags

**Status:** Draft · **Prefix:** DAY

## Purpose

A note for every day, templates for repeated kinds of notes, and tags to group them.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| DailySettings | folder, format, template | path, date format, path | yes | default format `YYYY-MM-DD` |
| Template | path, body | path, Markdown | no | placeholders `{{title}}`, `{{date}}`, `{{time}}`, `{{date:<format>}}` |
| Tag | name | text | no | `#tag`, nested `#area/sub`; letters, digits, `_`, `-`, `/`; not only digits |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DAY-1 | Opening today's daily note opens the note named by the format in the daily folder, creating it from the template if missing. | given format YYYY-MM-DD on 5 March 2027, when opened, then 2027-03-05.md is created in the daily folder |
| DAY-2 | "Today" follows the device's local date, so a note opened at 00:30 belongs to the new day. | given local time 00:30 on 6 March, when today's note opens, then it is 2027-03-06 |
| DAY-3 | Previous and next commands move to the nearest existing daily note before or after the current one. | given notes for 1 and 4 March, when previous is used on 4 March, then 1 March opens |
| DAY-4 | A calendar shows which days have a note; clicking a day opens or creates it. | given a note for 3 March, when the calendar shows March, then 3 March is marked |
| DAY-5 | Inserting a template replaces placeholders with the note title and the current date and time in the given format. | given "{{date:DD.MM.YYYY}}", when inserted on 5 March 2027, then it reads "05.03.2027" |
| DAY-6 | Tags are found in the body (`#tag`) and in the `tags` property; `#123` alone isn't a tag; tags in code blocks are ignored. | given "#123 and #plan" and a code block with #x, when indexed, then the only tag is plan |
| DAY-7 | A nested tag matches its parent: searching `#area` also finds `#area/sub`. | given a note tagged #area/sub, when tag:area is searched, then it is found |
| DAY-8 | The tags pane lists all tags with counts as a tree; renaming a tag there renames it in every note. | given #plan in 5 notes, when renamed to #plans, then all 5 use #plans |

## Examples

- 5 March 2027 → 2027-03-05.md from the template
- 00:30 on 6 March → 2027-03-06
- "#123 and #plan" → tag plan only
- {{date:DD.MM.YYYY}} → 05.03.2027
