# Forms

**Status:** Draft · **Prefix:** FORM

## Purpose

Build a form from fields, check answers as people type, and choose how it looks.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Form | id, team, title, description, mode, theme, status | ids, text, text, enum, id, enum | yes | mode: classic (all on pages), conversational (one at a time); status: draft, published, closed |
| Field | id, form, key, type, label, help, required, position, page | ids, text, enum, text, text, bool, index, int | yes | key unique per form `[a-z0-9_]{1,64}`; ≤ 300 fields |
| Field | type | enum | yes | short_text, long_text, email, phone, url, number, date, single_choice, multi_choice, dropdown, rating, opinion_scale, yes_no, file, signature, statement, matrix, ranking |
| Field | options, min, max, pattern | list, number, number, regex | per type | ≤ 1,000 options |
| Theme | font, colors, background, logo_file, button_text | text, colors, color or image, id, text | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FORM-1 | Builders add, edit, duplicate, reorder and delete fields; the preview updates within a second and shows exactly what respondents will see. | given a new field, when added, then it shows in the preview |
| FORM-2 | Validation per type: email has one `@` and a domain with a dot; url starts with http(s); number within min and max; date within min and max dates; text length within min and max; an optional regex pattern. | given email "a@b", when submitted, then the error is "Enter a valid email" |
| FORM-3 | Choice fields can shuffle options, add an "Other" option with free text, and limit how many can be picked (min and max for multi choice). | given max 2 picks, when a third is picked, then it isn't selected and a notice shows |
| FORM-4 | Rating is 3–10 symbols; opinion scale is 0–10 or 1–10 with labels at both ends; yes/no stores true or false. | given an opinion scale 0–10, when 7 is clicked, then 7 is stored |
| FORM-5 | A matrix asks rows × columns with one or several answers per row; ranking orders all options by drag. | given a matrix of 3 rows, when 2 rows are answered and it is required, then submitting fails for the missing row |
| FORM-6 | Classic mode shows fields on pages split by page breaks with Back and Next; conversational mode shows one field at a time and moves on after a single-choice answer. | given conversational mode, when a single-choice option is picked, then the next field shows |
| FORM-7 | Statements show text and an image without asking anything; the welcome and thank-you screens are statements with a button. | given a statement, when the respondent continues, then nothing is stored for it |
| FORM-8 | Changes to a published form are saved as a draft and go live only when the builder publishes them again; respondents in the middle of filling keep the version they started. | given an edit not yet published, when a respondent opens the link, then they get the previous version |
| FORM-9 | Forms can be copied, made from a template, and exported or imported as JSON with fields, logic and theme. | given an exported form, when imported, then the copy has the same fields and logic |
| FORM-10 | Every field label, option and message can be given in several languages; the respondent's browser language picks one, with a switch. | given English and German and a German browser, when opened, then the form shows in German |

## Examples

- "a@b" in an email field → "Enter a valid email"
- conversational, single choice picked → next field
- unpublished edit → respondents still see the old version
- German browser → German labels
