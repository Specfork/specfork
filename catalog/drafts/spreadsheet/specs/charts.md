# Charts

**Status:** Draft · **Prefix:** CHRT

## Purpose

Turn a range into a chart that stays in step with the data.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Chart | id, sheet, type, range, series_in, header_row, position, size, options | ids, enum, range, enum, bool, cell, size, json | yes | type: column, bar, line, area, pie, donut, scatter, combo, histogram |
| ChartOptions | title, legend, axis_titles, axis_min, axis_max, stacked, colors, trendline | text, enum, texts, number, number, bool, list, enum | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHRT-1 | Inserting a chart on a selected range suggests a type from the data (dates in the first column → line; categories → column) with the first row as series names. | given a date column and two number columns, when a chart is inserted, then it is a line chart with two series |
| CHRT-2 | Charts update when cells in their range change, and grow with the range when rows are added inside it. | given a row inserted within the range, when shown, then the chart includes it |
| CHRT-3 | Series come from columns or rows as chosen; empty cells show as gaps or zero, as chosen. | given empty cells as gaps, when drawn, then the line breaks there |
| CHRT-4 | Charts can be moved to their own sheet, copied as images, and exported as PNG or SVG. | given a chart exported as SVG, when opened, then it shows the same chart |
| CHRT-5 | Hidden rows and columns are left out of charts unless "include hidden" is on. | given a hidden row, when drawn, then its value isn't plotted |

## Examples

- dates + 2 number columns → line with 2 series
- row inserted in range → included
- empty cells as gaps → line breaks
- hidden row → not plotted
