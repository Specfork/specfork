# Slides

**Status:** Draft · **Prefix:** SLD

## Purpose

Make consistent, good-looking slides fast from a theme and its layouts.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Deck | id, team, title, theme, aspect, slides | ids, text, id, enum, list | yes | aspect: 16:9, 4:3, custom; ≤ 1,000 slides |
| Theme | id, colors, fonts, layouts, background | ids, palette, {heading, body}, list, fill | yes | — |
| Layout | id, theme, name, placeholders | ids, text, list of {kind, rect} | yes | title, title and body, two columns, section, image, blank… |
| Slide | id, deck, layout, elements, notes, hidden, transition, position | ids, id, list, text, bool, json, index | yes | — |
| Element | id, kind, rect, rotation, content, style, animation | ids, enum, rect, number, json, json, json | yes | kind: text, image, shape, line, table, chart, video, embed |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SLD-1 | A new slide takes a layout whose placeholders show prompts ("Click to add title") that disappear in present mode when empty. | given an empty body placeholder, when presenting, then nothing shows for it |
| SLD-2 | Changing the theme restyles every slide's placeholders, colors and fonts, keeping content; elements styled by hand keep their own style. | given a hand-colored shape, when the theme changes, then that shape keeps its color |
| SLD-3 | Editing a layout updates every slide using it. | given the title placeholder moved on a layout, when saved, then all slides using it move their titles |
| SLD-4 | Text auto-fits by shrinking within a placeholder down to 50 % of its size, then overflows with a warning. | given too much text, when it hits 50 %, then a warning shows |
| SLD-5 | Tables and charts are edited in place; chart data is edited in a small sheet. | given chart data changed, when closed, then the chart updates |
| SLD-6 | Transitions between slides (none, fade, slide, zoom) and element animations (appear, fade, fly in) play in order on click or after the previous one. | given two elements with on-click animations, when presenting, then two clicks reveal them in order |
| SLD-7 | Slides are reordered by drag in the slide list, duplicated, hidden (skipped when presenting) and grouped in sections. | given a hidden slide, when presenting, then it is skipped |
| SLD-8 | Moved elements snap to the slide's edges and center and to other elements, with guide lines; distribute sets equal gaps between selected elements. | given 3 elements distributed, when done, then the gaps are equal |

## Examples

- empty placeholder → not shown when presenting
- theme changed → hand-colored shape keeps its color
- hidden slide → skipped
- 2 on-click animations → 2 clicks
