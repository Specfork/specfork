# Layout

**Status:** Draft · **Prefix:** LAY

## Purpose

Make designs respond to size changes: constraints, auto layout and layout grids.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Constraints | horizontal, vertical | enum | yes | left, right, left_right, center, scale (vertical: top, bottom, top_bottom, center, scale) |
| AutoLayout | frame, direction, gap, padding, align, wrap | ids, enum, number, 4 numbers, enum, bool | no | direction: horizontal, vertical; gap may be "auto" (space between) |
| Sizing | width_mode, height_mode | enum | yes | fixed, hug (fit content), fill (fill parent) |
| Child | absolute | bool | no | ignored by the flow when true |
| LayoutGrid | frame, type, count, gutter, margin, size | ids, enum, int, number, number, number | no | type: columns, rows, grid |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LAY-1 | When a frame without auto layout is resized, each child moves or stretches per its constraints. | given a child 10 px from the right with constraint right, when the frame grows by 100, then it stays 10 px from the right |
| LAY-2 | An auto layout frame places children in order along its direction with `gap` between them and `padding` inside; reordering children reorders the flow. | given vertical gap 8 and children 20 and 30 tall with padding 0, when laid out, then the second starts at y = 28 |
| LAY-3 | Gap `auto` spreads children so the first and last touch the padding edges and the space between is equal. | given width 300, padding 0, three 60-wide children and gap auto, when laid out, then the gaps are 60 each |
| LAY-4 | `hug` sizes a frame to its children plus padding; `fill` makes a child take the remaining space, shared equally among fill siblings. | given a horizontal 300-wide frame, gap 0, with a fixed 100 child and two fill children, when laid out, then each fill child is 100 wide |
| LAY-5 | Alignment on the cross axis places children at start, center or end; text baselines can be aligned in horizontal frames. | given align center in a 100-tall row, when a 20-tall child is laid out, then its y is 40 |
| LAY-6 | With `wrap` on, children that don't fit start a new line with the same gap between lines. | given width 100, gap 0 and three 40-wide children, when wrapped, then the third starts the second line |
| LAY-7 | Absolute children are placed by their own x and y and constraints and take no space in the flow. | given an absolute badge in a row, when laid out, then the other children's positions ignore it |
| LAY-8 | Layout grids are drawn as an overlay only; dragging a layer snaps to columns and rows within 4 screen px. | given a 12-column grid, when a layer is dragged 3 px from a column edge, then it snaps to it |
| LAY-9 | Nested auto layout frames recompute bottom-up within one frame of the edit, so a text change resizes all hugging parents. | given a button that hugs a label, when the label grows by 20 px, then the button grows by 20 px |

## Examples

- vertical, gap 8, heights 20 and 30 → second at y 28
- width 300, three × 60, gap auto → gaps of 60
- fixed 100 + two fill in 300 → fill children 100 each
- label +20 px → hugging button +20 px
