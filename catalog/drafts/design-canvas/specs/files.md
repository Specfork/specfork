# Files

**Status:** Draft · **Prefix:** DOC

## Purpose

The document itself: pages, a tree of layers, the shapes and text they hold, export and history.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| File | id, team, project, name | ids, text | yes | name 1–200 chars |
| Page | id, file, name, position | ids, text, index | yes | ≤ 200 per file |
| Layer | id, page, parent, type, name, position | ids, enum, text, index | yes | type: frame, group, rectangle, ellipse, line, vector, text, image, instance, component |
| Layer | x, y, width, height, rotation | numbers | yes | rotation −180..180 |
| Layer | fills, strokes, effects, opacity, blend, visible, locked | lists, number, enum, bool, bool | no | opacity 0–1 |
| Text | characters, font, size, weight, line_height, align, auto_resize | text, text, number, int, number, enum, enum | text | auto_resize: none, height, width_and_height |
| Version | file, at, author, label | ids, time, id, text | yes | autosave every 30 min of editing; named versions kept forever |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DOC-1 | Layers form a tree per page; drawing order follows position among siblings, last on top; only frames, groups and components have children. | given rectangle A then B in a frame, when rendered, then B is drawn over A |
| DOC-2 | A group's bounds always equal the union of its children; moving a group moves them; an empty group is deleted. | given a group of two shapes, when one is deleted and then the other, then the group is gone |
| DOC-3 | A frame clips its children when "clip content" is on and can be nested; a frame placed directly on the page is a top-level frame (a screen). | given clip on and a child partly outside, when rendered, then the outside part is hidden |
| DOC-4 | Fills and strokes stack in order: solid, linear or radial gradient, or image (fill, fit, crop, tile); strokes have width, alignment (inside, center, outside) and dashes. | given two fills red then 50 % blue, when rendered, then blue is drawn over red |
| DOC-5 | Vector layers are made of points with bezier handles, edited with a pen tool; boolean operations (union, subtract, intersect, exclude) combine shapes and stay editable. | given two overlapping circles, when subtracted, then the result is one layer whose children are still the two circles |
| DOC-6 | Text with auto_resize `width_and_height` grows with its content; `height` keeps width and wraps; mixed styles per character range are kept. | given a fixed-width text, when a long word is typed, then the text wraps and height grows |
| DOC-7 | Any layer can export as PNG or JPG at 0.5×–4×, SVG or PDF; several export settings per layer run together; the result keeps names (`<layer>@2x.png`). | given exports 1× and 2× PNG on frame Home, when exported, then Home.png and Home@2x.png are produced |
| DOC-8 | Version history lists autosaves and named versions; opening one is read-only; restoring makes it the current state as a new version. | given versions v1 and v2, when v1 is restored, then a version v3 equal to v1 is added |
| DOC-9 | Undo and redo are per user: one person's undo never removes another person's change. | given Ana and Ben each move a shape, when Ana undoes, then only Ana's move is undone |
| DOC-10 | Images are stored once per file by content hash and limited to 4,096 px on the long side (larger ones are scaled down). | given a 6,000 × 3,000 image, when placed, then it is stored at 4,096 × 2,048 |

## Examples

- A then B in a frame → B on top
- exports 1× + 2× of Home → Home.png, Home@2x.png
- restore v1 of v1, v2 → v3 = v1
- 6,000 px image → 4,096 px
