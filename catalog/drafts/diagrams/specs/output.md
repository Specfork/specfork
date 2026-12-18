# Output

**Status:** Draft · **Prefix:** OUT

## Purpose

Work on diagrams together and take them anywhere.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Access | document, principal, role | ids, user or team or link, enum | yes | role: view, comment, edit |
| Comment | document, page, shape, author, text, resolved | ids, text, bool | no | — |
| Version | document, at, author, label, snapshot | ids, time, id, text, json | yes | autosave every 10 min of editing |
| Export | document, pages, format, scale, transparent, crop_to_content | ids, list, enum, number, bool, bool | yes | format: SVG, PNG, JPG, PDF, open XML diagram format |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| OUT-1 | Several editors work at once; each sees others' cursors and selections, and changes appear within 1 s. | given Ana moves a shape, when Ben watches, then it moves within 1 s |
| OUT-2 | Sharing grants view, comment or edit to people, the team, or anyone with a link. | given a view link, when opened, then shapes can't be changed |
| OUT-3 | Comments attach to a shape or the page, mention people (who are notified), and can be resolved. | given a comment mentioning Ben, when posted, then Ben is notified |
| OUT-4 | Version history lists autosaves and named versions; restoring makes a new version. | given version "v1" restored, when done, then a new version equal to v1 exists |
| OUT-5 | Export writes chosen pages as SVG (text stays text), PNG or JPG at 1×–4× with optional transparency, PDF (one page per page or fit to paper), or the open XML diagram format. | given 2 pages to PDF, when exported, then a 2-page PDF is made |
| OUT-6 | Import reads the open XML diagram format and the file formats of other common diagram tools, keeping shapes, text, connectors and pages; unsupported shapes become images with a report. | given an import with 2 unknown shapes, when done, then they are images and listed in the report |
| OUT-7 | Diagrams can be embedded in other pages by a read-only embed that updates when the diagram changes. | given an embed, when the diagram is edited, then the embed shows the change on reload |

## Examples

- view link → no changes possible
- comment with @Ben → Ben notified
- 2 pages to PDF → 2-page PDF
- 2 unknown shapes on import → images + report
