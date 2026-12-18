# Edit

**Status:** Draft · **Prefix:** EDIT

## Purpose

Mark, fill, black out and lock PDF files.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Watermark | text or image, position, opacity, rotation, pages, layer | text or file, enum, 0–1, degrees, range, enum | yes | layer: over, under content |
| PageNumbers | format, position, start, pages | text, enum, int, range | yes | format like "Page {n} of {total}" |
| Redaction | page, area or search, color | int, rect or text, color | yes | — |
| Annotation | page, kind, rect, text, color | int, enum, rect, text, color | no | highlight, note, text box, drawing, shape |
| Protection | user_password, owner_password, allow_print, allow_copy, allow_edit | text, text, bool, bool, bool | no | AES-256 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| EDIT-1 | Watermarks place text or an image on chosen pages at a position, opacity and angle, over or under the content. | given text "DRAFT" at 45° and 30 % on all pages, when applied, then every page shows it |
| EDIT-2 | Page numbers follow the format, start value and page range (`{total}` counts the numbered pages), in a chosen corner or center, with margins. | given "Page {n} of {total}" from page 2 starting at 1, when applied, then page 2 reads "Page 1 of 4" in a 5-page file |
| EDIT-3 | Redaction removes the text, images and vector content under each area for good, not only covering it, and can find all matches of a word or pattern (emails, numbers) to redact. | given "secret" redacted, when the result's text is extracted, then "secret" isn't in it |
| EDIT-4 | Redaction also removes metadata, hidden layers, attachments and comments when "sanitize" is chosen. | given sanitize on, when done, then the file has no author metadata or attachments |
| EDIT-5 | Fillable forms show their fields to fill in; flattening makes filled values part of the page. | given a filled and flattened form, when opened elsewhere, then the values show and can't be edited |
| EDIT-6 | Forms without fields can be filled by placing text boxes, check marks and a drawn, typed or uploaded signature anywhere. | given a text box placed at a spot, when saved, then the text is at that spot |
| EDIT-7 | Annotations (highlight, sticky note, text box, drawing, shapes) are saved as standard PDF annotations other readers show. | given a highlight added, when opened in another reader, then the highlight shows |
| EDIT-8 | Protect sets an open password and/or permissions (print, copy, edit) with strong encryption; Unlock removes them when the password is known. | given an open password set, when the file opens elsewhere, then the password is asked |

## Examples

- "DRAFT" 45°, 30 % → on every page
- numbering from page 2 → page 2 reads "Page 1 of 4"
- "secret" redacted → not in extracted text
- open password → asked on open
