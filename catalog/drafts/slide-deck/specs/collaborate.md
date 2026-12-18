# Collaborate

**Status:** Draft · **Prefix:** COL

## Purpose

Build decks together and take them to other tools.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Access | deck, principal, role | ids, user or team or link, enum | yes | role: viewer, commenter, editor, owner |
| Comment | deck, slide, element, author, text, resolved | ids, text, bool | no | — |
| Version | deck, at, authors, name | ids, time, list, text | yes | — |
| SlideLibrary | team, slides | ids, list | no | reusable slides shared in the team |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| COL-1 | Several people edit at once and see each other's selection on slides; changes show within 1 s. | given Ana moves an element, when Ben looks, then it moves within 1 s |
| COL-2 | Slides can be assigned to people, with status (to do, in progress, done) shown in the slide list. | given slide 4 assigned to Ben, when he opens the deck, then slide 4 shows his name |
| COL-3 | Comments attach to slides or elements, mention people (notified) and resolve. | given a mention of Ana, when posted, then Ana is notified |
| COL-4 | Sharing grants view, comment or edit to people, the team or a link; view links can show the deck as a scrollable page. | given a view link, when opened, then slides show read-only |
| COL-5 | Version history lists autosaves and named versions; restoring makes a new version. | given "v1" restored, when done, then a new version equal to v1 exists |
| COL-6 | Team slide libraries let people insert approved slides into any deck, keeping them in the deck's theme. | given a library slide inserted, when shown, then it uses the deck's fonts |
| COL-7 | Export to the common presentation format and PDF (slides, or slides with notes), and slides as PNG; import of the common presentation format keeps layouts, text, images and notes and reports what was lost. | given a 10-slide deck exported to PDF, when opened, then it has 10 pages |

## Examples

- Ana moves an element → Ben sees it in ≤ 1 s
- slide 4 assigned to Ben → his name shows
- library slide → takes deck theme
- 10 slides to PDF → 10 pages
