# Capture

**Status:** Draft · **Prefix:** CAP

## Purpose

Get things into notes from anywhere: web pages, email, and paper.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Clip | url, mode, notebook, tags, note | url, enum, id, list, text | yes | mode: article, simplified, full_page, bookmark, screenshot, selection |
| MailIn | owner, address | ids, email | yes | secret address per user |
| Scan | pages, crop, filter | list of images, quads, enum | no | filter: document, photo, whiteboard, business_card |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CAP-1 | The browser clipper saves the article only (main text and images), a simplified page, the full page, a bookmark with a summary and thumbnail, a screenshot, or the selected part, into a chosen notebook with tags. | given article mode on a news page, when clipped, then the note has the article text without menus |
| CAP-2 | Clipped notes keep the source URL, and images in them are stored in the note, so they still show if the page goes away. | given a clipped page later deleted, when the note opens, then its images still show |
| CAP-3 | The clipper suggests a notebook and tags from similar earlier notes. | given earlier clips from a site in notebook Recipes, when clipping that site, then Recipes is suggested |
| CAP-4 | Email sent to the user's personal address becomes a note: subject as title, body as content, attachments attached; `@notebook` and `#tag` at the end of the subject file it. | given subject "Lease @Home #contract", when received, then the note "Lease" is in Home with tag contract |
| CAP-5 | The phone camera scanner finds page edges, straightens and crops them, and adds several pages as one PDF to a note. | given 3 pages scanned, when saved, then the note has one 3-page PDF |
| CAP-6 | Business card scans fill a contact note with name, company, email and phone read from the card. | given a card scan, when saved, then the note has the name and email fields filled |

## Examples

- article mode → text without menus
- "Lease @Home #contract" → Home notebook, tag contract
- 3 scanned pages → one 3-page PDF
- clipped page deleted later → images still show
