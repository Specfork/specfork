# Arrange

**Status:** Draft · **Prefix:** ARR

## Purpose

Keep diagrams neat with little effort, even large ones.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Grid | page, size, visible, snap | ids, int, bool, bool | yes | size 5–100 px |
| Layer | id, page, name, visible, locked, position | ids, text, bool, bool, index | yes | ≤ 50 per page |
| Group | id, page, members | ids, list | no | nested groups allowed |
| AutoLayout | selection, kind, direction, spacing | list, enum, enum, int | no | kind: tree, layered (flow), grid |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ARR-1 | With snap on, moved shapes snap to the grid and to the edges and centers of nearby shapes, with guide lines shown. | given grid 10 and snap on, when a shape is dropped at x 23, then it lands at x 20 |
| ARR-2 | Align (left, center, right, top, middle, bottom) and distribute (equal gaps) act on the selection. | given 3 shapes distributed horizontally, when done, then the gaps between them are equal |
| ARR-3 | Layers can be hidden or locked; hidden layers don't print or export; new shapes go on the active layer. | given layer Notes hidden, when exported, then its shapes aren't in the file |
| ARR-4 | Groups move and resize together; double-clicking selects inside a group. | given a group resized to double width, when done, then its members scale with it |
| ARR-5 | Automatic layout arranges the selected shapes and their connectors as a tree (org charts), layered flow (left to right or top to bottom) or grid, with the set spacing. | given an org chart of 10 shapes, when tree layout runs top to bottom, then each level is in one row |
| ARR-6 | Bring to front, send to back and step forward or back change drawing order within the layer. | given two overlapping shapes, when the lower is brought to front, then it is drawn on top |
| ARR-7 | Undo and redo cover the last 200 steps per user. | given 3 moves, when undone 3 times, then the shapes are back |

## Examples

- grid 10, dropped at x 23 → x 20
- distribute 3 shapes → equal gaps
- hidden layer → not exported
- tree layout of 10 → one row per level
