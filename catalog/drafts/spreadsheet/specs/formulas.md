# Formulas

**Status:** Draft · **Prefix:** FX

## Purpose

Compute values from other cells with the functions people expect, recalculated instantly.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Formula | cell, text, dependencies | ids, text, list of ranges | yes | starts with `=`; ≤ 8,192 chars |
| NamedRange | workbook, name, range | ids, text, range | no | name `[A-Za-z_][A-Za-z0-9_.]{0,254}` |
| Error | kind | enum | yes | #DIV/0!, #N/A, #NAME?, #NULL!, #NUM!, #REF!, #VALUE!, #CIRCULAR |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FX-1 | Formulas use operators + − * / ^ & = <> < > <= >= with usual precedence, ranges (A1:B3), other sheets ('Sheet 2'!A1) and named ranges. | given =2+3*4^2, when calculated, then the value is 50 |
| FX-2 | At least these functions work as people know them: SUM, AVERAGE, COUNT, COUNTA, MIN, MAX, ROUND, IF, IFS, IFERROR, AND, OR, NOT, SUMIF(S), COUNTIF(S), AVERAGEIF(S), VLOOKUP, HLOOKUP, XLOOKUP, INDEX, MATCH, CONCAT, TEXTJOIN, LEFT, RIGHT, MID, LEN, TRIM, UPPER, LOWER, SUBSTITUTE, TEXT, VALUE, DATE, TODAY, NOW, YEAR, MONTH, DAY, WEEKDAY, EOMONTH, DATEDIF, NETWORKDAYS, PMT, UNIQUE, SORT, FILTER. | given =VLOOKUP("b",{"a",1;"b",2},2,FALSE), when calculated, then the value is 2 |
| FX-3 | Changing a cell recalculates only formulas that depend on it, in dependency order; 100,000 dependent formulas recalculate in under 1 s. | given A1 changed, when B1=A1*2 and C1=B1+1, then both update in order |
| FX-4 | Array functions (UNIQUE, SORT, FILTER) spill results into neighbouring cells; if a spill cell is not empty, the formula shows `#SPILL!`. | given =UNIQUE(A1:A5) with a value below it, when calculated, then it shows #SPILL! |
| FX-5 | Circular references show `#CIRCULAR` unless iterative calculation is on (max 100 iterations, change under 0.001). | given A1=B1 and B1=A1, when calculated, then both show #CIRCULAR |
| FX-6 | Errors pass through formulas that use them; IFERROR catches them. | given =1/0 in A1 and =IFERROR(A1,0) in B1, when calculated, then B1 is 0 |
| FX-7 | TODAY and NOW recalculate when the workbook opens and every minute while it is open, in the workbook's time zone. | given workbook time zone Asia/Tokyo, when TODAY runs at 23:30 UTC, then it returns the Tokyo date |
| FX-8 | Typing a formula suggests functions and shows the argument help; clicking cells inserts references. | given "=VLO" typed, when shown, then VLOOKUP is suggested with its arguments |

## Examples

- =2+3*4^2 → 50
- A1=B1, B1=A1 → #CIRCULAR
- =IFERROR(1/0,0) → 0
- UNIQUE blocked below → #SPILL!
