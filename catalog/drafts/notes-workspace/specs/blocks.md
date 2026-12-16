# Blocks

**Status:** Draft · **Prefix:** BLK

## Purpose

A page's content is an ordered tree of typed blocks holding rich text.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Block | id | opaque id | yes | unique |
| Block | page | page id | yes | — |
| Block | parent | block id | no | null = top level of the page |
| Block | type | enum | yes | paragraph, heading_1, heading_2, heading_3, bulleted, numbered, to_do, toggle, quote, callout, code, divider, image, file, bookmark, page_link, child_page, child_database |
| Block | text | rich text | no | ≤ 10,000 chars of plain text |
| Block | props | map | no | per type: `checked` (to_do), `language` (code), `file` (image, file), `url` (bookmark), `target` (page_link, child_page, child_database), `emoji` (callout) |
| Block | position | fractional index | yes | orders siblings |
| Rich text span | text, marks, link?, mention? | text, set of bold/italic/underline/strike/code, url, user or page or date | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BLK-1 | A page holds at most 20,000 blocks; adding more is refused with `page_full`. | given a page with 20,000 blocks, when I add one, then the error is `page_full` |
| BLK-2 | Only bulleted, numbered, to_do, toggle, quote and callout blocks can have child blocks, nested at most 10 deep; indenting any other block refuses with `cannot_nest`. | given a heading_1, when I indent a paragraph under it, then the error is `cannot_nest` |
| BLK-3 | Moving a block moves its children with it, within the page or to another page the user can edit. | given a toggle with 2 children, when I move it to page P, then P has the toggle and its 2 children |
| BLK-4 | Converting a block between text types (paragraph, headings, list items, to_do, toggle, quote, callout, code) keeps its text; marks are dropped when converting to code. | given a paragraph with bold "hi", when I convert it to code, then the code block text is "hi" with no marks |
| BLK-5 | Typing a shortcut at the start of an empty paragraph converts it: `# `, `## `, `### ` to headings, `- ` to bulleted, `1. ` to numbered, `[] ` to to_do, `> ` to toggle, `" ` to quote, three backticks to code, `---` to divider. | given an empty paragraph, when I type "[] ", then it becomes an unchecked to_do |
| BLK-6 | Numbered blocks count from 1 within each run of consecutive numbered siblings; any other block between them restarts the count. | given numbered, numbered, paragraph, numbered, when shown, then the numbers are 1, 2, 1 |
| BLK-7 | A mention of a user notifies that user (`@specfork/notifications`, type `page_mention`) if they can read the page; a mention of a page shows its current title. | given I mention Ana on a page she can read, when I save, then Ana gets one page_mention notification |
| BLK-8 | Pasting Markdown creates blocks per BLK-11's mapping in reverse; pasting plain text creates one paragraph per line. | given clipboard "# A\n- b", when I paste into an empty page, then the page has heading_1 "A" and bulleted "b" |
| BLK-9 | Uploaded images and files are stored with the page; each file ≤ 50 MB, else `file_too_large`. | given a 60 MB file, when I upload it, then the error is `file_too_large` |
| BLK-10 | Deleting a child_page or child_database block moves that page to the trash ([PAGE-7](pages.md)); deleting a page_link block only removes the link. | given a child_page block for page X, when I delete the block, then X is in the trash |
| BLK-11 | Export to Markdown: headings → `#`/`##`/`###`, bulleted → `- `, numbered → `1. `, to_do → `- [ ]`/`- [x]`, quote → `> `, code → fenced with language, divider → `---`, image → `![](file)`, child pages → separate files linked by relative path, children indented two spaces. | given heading_1 "A" and checked to_do "b", when exported, then the output is "# A\n\n- [x] b\n" |

## Examples

- empty paragraph + "## " → heading_2
- numbered, numbered, paragraph, numbered → 1, 2, 1
- export [heading_1 "A", to_do "b" checked] → "# A\n\n- [x] b\n"
- convert paragraph **hi** to code → code "hi", no marks
