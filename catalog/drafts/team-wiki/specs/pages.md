# Pages

**Status:** Draft · **Prefix:** PG

## Purpose

Write pages together in a rich editor, start from templates, and link pages to each other.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Page | body, version, last_editor, updated_at | rich document, int, id, time | yes | ≤ 2 MB of content |
| Block | type | enum | yes | paragraph, heading 1–4, list, task list, table, code, quote, callout, image, file, divider, toc, child_pages, embed, status label, date |
| Template | id, team or space, name, body, variables | ids, text, document, list | no | variables are filled in when used |
| Draft | page, user, body | ids, document | no | unpublished edits of a published page |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PG-1 | Typing `/` opens a menu of blocks; Markdown shortcuts work (`#`, `-`, `1.`, `[]`, `>` and fenced code). | given "## " typed at the start of a line, when the space is typed, then the line becomes a heading 2 |
| PG-2 | Several people edit at once with live cursors; changes merge without locking, and each change is attributed. | given Ana and Ben typing in different paragraphs, when both save, then both texts are kept |
| PG-3 | Editing a published page works on a shared draft that others in the page see; "Publish" makes it the new version and notifies watchers ([HIST-6](history.md)). | given an unpublished edit, when a viewer opens the page, then they see the last published version |
| PG-4 | Typing `[[` or pasting a page URL inserts a link that shows the page's current title and keeps working after the page moves or is renamed. | given a link to page X, when X is renamed Y, then the link shows Y |
| PG-5 | A link to a page the reader can't see shows "restricted page" without its title. | given a link to a restricted page, when Ben views, then he sees "restricted page" |
| PG-6 | Table-of-contents and child-pages blocks update by themselves from headings and the page tree. | given a new heading, when the page renders, then the TOC lists it |
| PG-7 | Templates exist per team and space; creating a page from one asks for its variables and fills them in. | given a template with variable {{customer}}, when used with "ACME", then every {{customer}} reads ACME |
| PG-8 | Pages export as PDF, HTML or Markdown, with child pages optional; a space exports as one ZIP. | given a page with 2 children, when exported as Markdown with children, then 3 files are in the ZIP |
| PG-9 | Images and files dropped onto the page are uploaded and listed as the page's attachments; deleting the block keeps the attachment until removed from the list. | given an image block deleted, when the attachments list opens, then the image is still there |

## Examples

- "## " → heading 2
- link to X, X renamed Y → shows Y
- template {{customer}} + "ACME" → ACME everywhere
- page + 2 children as Markdown → ZIP of 3 files
