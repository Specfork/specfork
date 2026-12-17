# Designs

**Status:** Draft · **Prefix:** DSN

## Purpose

Arrange text, photos and shapes on fixed-size pages with simple, forgiving tools.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Design | id, owner, team, title, width, height, unit, pages | ids, text, number, number, enum, list | yes | unit: px, mm, in; 40–8,000 px per side; ≤ 200 pages |
| Page | id, design, background, elements, duration_s | ids, color or image, list, number | yes | duration for video and slideshow output |
| Element | id, type, x, y, w, h, rotation, opacity, locked, link | ids, enum, numbers, bool, url | yes | type: text, image, shape, line, icon, frame, grid, chart, video, group |
| TextStyle | font, size, color, weight, italic, align, spacing, line_height, effects | text, number, color, enum, bool, enum, number, number, list | text | effects: shadow, outline, background, curve |
| Image | file, crop, filters, frame | id, rect, map, id | image | filters: brightness, contrast, saturation, blur |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DSN-1 | Elements are dragged, resized and rotated with handles; while moving they snap to page edges and center and to other elements, shown by guide lines. | given an element dragged near the page center, when within 5 screen px, then it snaps and a guide shows |
| DSN-2 | Text boxes grow in height as text is typed; dragging a side handle sets the width and wraps the text. | given a text box 200 px wide, when a long sentence is typed, then it wraps and grows taller |
| DSN-3 | Photos dropped onto a frame fill it, cropped to its shape; double-clicking adjusts the crop inside the frame. | given a circle frame, when a photo is dropped on it, then the photo shows as a circle |
| DSN-4 | One click removes the background of a photo, keeping the subject on a transparent background as a new image. | given a portrait photo, when background removal runs, then the result has transparent pixels around the person |
| DSN-5 | Layers can be brought forward, sent back, grouped, aligned and spaced evenly; locked elements can't be moved or selected by dragging. | given 3 elements selected, when "space evenly horizontally" is used, then the gaps between them are equal |
| DSN-6 | Pages can be added, duplicated, reordered and deleted; a grid view shows all pages. | given 3 pages, when page 3 is dragged first, then it is page 1 |
| DSN-7 | Changes save automatically within 2 s; undo and redo cover the last 100 steps. | given 5 edits, when undo is pressed 5 times, then the design is as before them |
| DSN-8 | Several editors work in one design at once; their selections show with their names, and edits appear for others within 1 s. | given Ana and Ben in one design, when Ben moves an element, then Ana sees it move |
| DSN-9 | Charts are made from a small table typed in or pasted (bar, line, pie, donut) and keep the design's fonts and colors. | given a pasted table of 3 rows, when a bar chart is added, then it shows 3 bars |

## Examples

- drag near center → snap with guide
- photo onto a circle frame → circular photo
- 3 pages, drag 3 to first → it is page 1
- background removal → transparent around the subject
