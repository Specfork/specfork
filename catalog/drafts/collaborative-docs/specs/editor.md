# Editor

**Status:** Draft · **Prefix:** EDIT

## Purpose

Write and format documents that look right on screen and on paper.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Document | id, owner, title, body, page_setup, created_at, updated_at | ids, text, rich document, json, time, time | yes | ≤ 1.5 million characters |
| Block | type | enum | yes | paragraph, heading 1–6, title, subtitle, list item, table, image, page break, horizontal line, code |
| Mark | kind | enum | yes | bold, italic, underline, strike, font, size, color, highlight, link, superscript, subscript |
| PageSetup | size, orientation, margins, header, footer, page_numbers | enum, enum, 4 numbers, rich text, rich text, bool | yes | size: A4, Letter, Legal |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EDIT-1 | Paragraph styles (normal, title, headings 1–6) can be changed for the whole document; text with a style follows the change. | given heading 1 restyled to 20 pt, when saved, then every heading 1 is 20 pt |
| EDIT-2 | Headings build a document outline in a side panel and can be inserted as a table of contents that updates on request. | given 3 headings, when the outline opens, then it lists 3 entries |
| EDIT-3 | Bulleted, numbered and checklist lists nest up to 9 levels; numbering continues across a list and can restart. | given a numbered list restarted at item 4, when restarted, then it reads 1 |
| EDIT-4 | Tables support merged cells, column widths, borders, cell colors, and adding or removing rows and columns. | given two cells merged, when shown, then they form one cell |
| EDIT-5 | Images are inserted from files or URLs, resized, cropped, and placed inline or with text wrapped around them. | given an image with wrap on, when shown, then text flows beside it |
| EDIT-6 | The print layout shows page breaks, headers, footers and page numbers per the page setup; a pageless mode removes pages. | given page numbers on, when printed, then each page has its number |
| EDIT-7 | Find and replace supports case matching, whole words and regular expressions, and replaces one or all. | given replace all "colour" with "color", when run, then every match changes |
| EDIT-8 | Word count shows words, characters and pages, for the selection when there is one. | given a 120-word selection, when counted, then it shows 120 |
| EDIT-9 | Pasting from other apps keeps headings, lists, tables, links and basic formatting and drops scripts and unsupported styles. | given a table copied from a spreadsheet, when pasted, then it is a table |

## Examples

- heading 1 → 20 pt everywhere
- list restarted → 1
- replace all colour → color
- table from a spreadsheet → table
