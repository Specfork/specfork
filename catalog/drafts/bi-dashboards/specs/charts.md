# Charts

**Status:** Draft · **Prefix:** VIZ

## Purpose

Show a result in the form that makes it clear, and let people dig into a point.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Chart | question, type | ids, enum | yes | table, number, trend, progress, bar, stacked_bar, line, area, combo, pie, scatter, map, funnel, pivot |
| Chart | x, y, series, size | column refs | per type | ≤ 20 series drawn; more go to "Other" |
| Chart | goal_line, show_values, stacked, normalized | number, bool, bool, bool | no | — |
| ColumnFormat | column, style, decimals, prefix, suffix, currency, date_style | ref, enum, int, text, text, text, text | no | style: number, percent, currency, scientific |
| ConditionalFormat | column, operator, value, color | ref, enum, value, color | no | table only |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| VIZ-1 | A suggested chart is picked from the result's shape: one number → number; a date and a measure → line; a category and a measure → bar; otherwise table. | given count by month, when first shown, then the chart is a line |
| VIZ-2 | A trend shows the last value and the change from the one before, as a percentage, up green and down red (reversible for measures where lower is better). | given 120 then 100 with lower-is-better on, when shown, then −16.7 % shows in green |
| VIZ-3 | Pie charts show at most 10 slices; smaller ones go into "Other". | given 14 categories, when shown as a pie, then 10 slices plus Other are drawn |
| VIZ-4 | Time axes fill missing periods with zero for counts and sums and with gaps for averages. | given counts for Jan and Mar only, when drawn by month, then Feb shows 0 |
| VIZ-5 | A pivot table turns a grouped result into rows × columns with totals per row and column and a grand total. | given sales by region and quarter, when pivoted, then each region row has a total |
| VIZ-6 | Number formats apply everywhere the column shows: tables, axes, tooltips and exports to spreadsheet keep the raw value with the format. | given currency EUR with 2 decimals, when 1234.5 shows, then it reads €1,234.50 |
| VIZ-7 | Clicking a point offers to see the underlying rows, to break it down by another column, or to filter the dashboard by it. | given a bar for March, when "see these orders" is clicked, then a table of March's orders opens |
| VIZ-8 | Maps show values per country or region by code or name, or points by latitude and longitude columns. | given counts by country code, when drawn as a map, then each country is shaded by count |
| VIZ-9 | Conditional formatting colors table cells or rows by rules, first matching rule wins. | given rule < 0 red, when a cell is −5, then it is red |

## Examples

- count by month → line chart
- 120 → 100, lower is better → −16.7 % green
- 14 categories as pie → 10 + Other
- 1234.5 EUR → €1,234.50
