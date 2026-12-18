# Shapes

**Status:** Draft · **Prefix:** SHP

## Purpose

Place the right shapes quickly and give them text, style and data.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Document | id, team, title, pages, page_size | ids, text, list, enum | yes | page_size: infinite, A4, Letter, custom; ≤ 100 pages |
| Shape | id, page, kind, library, x, y, w, h, rotation, text, style, layer, locked | ids, text, text, numbers, rich text, json, id, bool | yes | ≤ 10,000 per page |
| Library | id, name, shapes | ids, text, list | yes | built-in: basic, flowchart, UML, entity-relation, network, org chart, floor plan, cloud architecture (generic icons) |
| ShapeData | shape, key, value | ids, text, text | no | ≤ 50 per shape |
| Style | fill, stroke, stroke_width, dash, font, font_size, text_align, shadow | values | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHP-1 | Shapes are dragged from libraries or created by typing in a quick-add search; double-clicking the canvas offers the most used shapes. | given "decision" typed in quick add, when chosen, then a diamond shape is placed |
| SHP-2 | Typing on a selected shape edits its text, which wraps inside it; shapes can grow to fit text when set to auto-size. | given auto-size on, when a long label is typed, then the shape grows in height |
| SHP-3 | Style changes apply to all selected shapes; a style can be copied from one shape and pasted on others. | given 3 shapes selected, when the fill is set blue, then all 3 are blue |
| SHP-4 | Custom libraries hold the team's own shapes and images, shared across the team. | given a custom library with 5 shapes, when a teammate opens the library panel, then they see it |
| SHP-5 | Shape data fields (for example owner, cost) can be shown in the shape's text with `%key%` placeholders. | given data owner = Ana and text "%owner%", when shown, then the shape reads Ana |
| SHP-6 | Images (PNG, JPG, SVG) can be placed as shapes; SVG stays sharp at any zoom. | given an SVG placed, when zoomed to 800 %, then it stays sharp |
| SHP-7 | The canvas zooms from 10 % to 800 % and pans; a minimap shows the whole page. | given zoom 10 %, when shown, then the whole diagram fits on screen |
| SHP-8 | Links on shapes go to a URL, another page or another shape, and work in view mode. | given a shape linked to page 2, when clicked in view mode, then page 2 opens |

## Examples

- "decision" → diamond
- auto-size + long label → taller shape
- "%owner%" with owner Ana → "Ana"
- link to page 2 → opens page 2
