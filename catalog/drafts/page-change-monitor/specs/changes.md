# Changes

**Status:** Draft · **Prefix:** DIFF

## Purpose

Decide whether something really changed, and show exactly what.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Version | watch, at, text, html, screenshot, hash | ids, time, text, text, image, hex | yes | kept 1 year; new version only on change |
| Filter | watch, ignore_text, ignore_selectors, ignore_numbers, trim_whitespace | ids, list of patterns, list, bool, bool | no | — |
| Condition | watch, kind, value | ids, enum, text or number | no | kind: any_change, text_added, text_removed, contains, not_contains, number_below, number_above, percent_changed |
| VisualSettings | watch, threshold_percent | ids, 0.1–50 | no | share of changed pixels |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DIFF-1 | Text mode compares the extracted text after filters; whitespace-only differences are ignored when trimming is on. | given only extra spaces added, when compared with trimming on, then there is no change |
| DIFF-2 | Ignore patterns remove matching text (such as dates or counters) and ignored selectors remove elements before comparing. | given ignore pattern "Updated: .*", when only that line changes, then there is no change |
| DIFF-3 | Visual mode compares screenshots and counts a change when the changed pixels exceed the threshold. | given threshold 5 % and 2 % of pixels changed, when compared, then there is no change |
| DIFF-4 | Conditions decide whether a change alerts: for example a number in the selection falls below a value or changes by a percentage. | given number_below 100 and the price going from 120 to 95, when checked, then it alerts |
| DIFF-5 | The diff view shows added text green and removed text red, side by side or inline, and for visual mode highlights changed areas on the screenshot. | given "€120" changed to "€95", when viewed, then €120 is red and €95 green |
| DIFF-6 | History lists every version with time; any two can be compared. | given 5 versions, when 1 and 5 are compared, then their differences show |
| DIFF-7 | A page answering an error (4xx, 5xx) or timing out isn't compared; it counts as an error ([ALRT-5](alerts.md)). | given a 503 answer, when checked, then no version is stored |

## Examples

- only spaces added → no change
- "Updated: …" ignored → no change
- 2 % pixels, threshold 5 % → no change
- price 120 → 95 with below 100 → alert
