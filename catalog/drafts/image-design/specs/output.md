# Output

**Status:** Draft · **Prefix:** OUT

## Purpose

Turn a design into every format it is needed in, and work on it with others.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Export | design, format, pages, scale, quality, transparent, bleed, crop_marks | ids, enum, list, number, int, bool, bool, bool | yes | format: PNG, JPG, PDF (web or print), SVG, MP4, GIF |
| Share | design, principal, role | ids, user or team or link, enum | yes | role: view, comment, edit |
| Comment | design, page, element, author, text, resolved | ids, text, bool | no | — |
| Folder | id, team, owner, name, parent | ids, text, id | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| OUT-1 | Resize copies a design into new sizes; elements scale and move to keep their relative positions, and text keeps a readable size; the original is unchanged. | given a 1080 × 1080 post, when resized to 1080 × 1920, then a new design of that size is made with all elements on the page |
| OUT-2 | PNG and JPG export at 1× to 3× size, all pages or chosen ones, several pages as a ZIP; PNG can have a transparent background. | given 3 pages exported as PNG, when done, then a ZIP of 3 files is returned |
| OUT-3 | Print PDF uses 300 dpi images, adds 3 mm bleed and crop marks when asked, and keeps text as text. | given print PDF with bleed, when exported, then each page is 6 mm larger in each direction |
| OUT-4 | Pages with videos or animations export as MP4 or GIF using each page's duration. | given 3 pages of 5 s, when exported as MP4, then the video is 15 s |
| OUT-5 | Sharing gives people or the team view, comment or edit; a link can be view only, or allow using the design as a template (makes a copy). | given a template link, when opened by Ben, then Ben gets his own copy |
| OUT-6 | Comments attach to an element or a page and mention people, who are notified; resolved comments hide. | given a comment mentioning Ana, when posted, then Ana is notified |
| OUT-7 | Designs live in folders; starred designs and recent designs are listed first on home. | given 5 recent designs, when home loads, then they are listed newest first |
| OUT-8 | A design can be published as a public web page or presented full screen, with page transitions. | given present mode, when the right arrow is pressed, then the next page shows |

## Examples

- 1080² post → 1080 × 1920 copy
- 3 pages as PNG → ZIP of 3
- 3 pages × 5 s as MP4 → 15 s
- template link → Ben's own copy
