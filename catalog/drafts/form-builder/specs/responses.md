# Responses

**Status:** Draft · **Prefix:** RESP

## Purpose

Take answers in safely, keep partial ones, and give builders a table to read and export.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Response | id, form, form_version, started_at, submitted_at, answers, variables, hidden | ids, int, time, time, map, map, map | yes | answers keyed by field key |
| Response | meta | {user_agent, referrer, language, duration_s} | yes | no IP address stored |
| Response | status | enum | yes | partial, complete |
| Upload | response, field, name, size, type, file | ids, text, int, text, file | file | ≤ 10 files per field; ≤ 100 MB each |
| Tag | response, label | ids, text | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RESP-1 | A submission is checked again on the server against the published version's rules (FORM-2, LOGIC-1); a failing one is refused with the field keys and messages. | given a required field missing in a raw request, when submitted, then the error lists that field |
| RESP-2 | Answers are saved as the respondent goes; leaving and opening the link again on the same device resumes where they left off for 7 days. | given 3 of 6 answered, when the link reopens the next day, then it continues at question 4 |
| RESP-3 | Unsubmitted responses with at least one answer are kept as `partial` and shown apart; builders can turn this off per form. | given partial saving off, when someone leaves after Q2, then nothing is stored |
| RESP-4 | File fields accept only the allowed types and sizes and upload before submit; uploads of partial responses that are never completed are deleted after 7 days. | given allowed types pdf, when a .exe is chosen, then it is refused before uploading |
| RESP-5 | A spam check runs on submit (a hidden trap field and a minimum fill time of 3 s); suspected spam is stored as such, not counted, and not sent on. | given the trap field filled, when submitted, then the response is marked spam and no notification goes out |
| RESP-6 | The response table has one column per field, sortable and filterable, newest first; columns of fields deleted later stay as "(deleted)". | given a field deleted after 10 responses, when the table loads, then its column shows as deleted with the old answers |
| RESP-7 | A summary view shows per field: counts and percentages for choices, average for numbers and ratings, NPS for 0–10 scales, and the latest text answers. | given scale answers 10, 9, 6 and 3, when summarised, then NPS is 0 |
| RESP-8 | Export as CSV (one row per response, multi-choice joined with `; `, file fields as links) or as a spreadsheet file, of all or filtered responses. | given 3 filtered responses, when exported, then the CSV has a header and 3 rows |
| RESP-9 | Members can tag, mark as read, and delete responses; deletion is permanent and removes uploaded files. | given a response with a file, when deleted, then its file is gone |
| RESP-10 | A form can stop at a maximum number of responses or at a date (PUB-3), and builders can allow one response per signed-in respondent. | given one-per-person on, when Ana submits a second time, then she sees "You already responded" |

## Examples

- 3 of 6 answered, back next day → continues at Q4
- trap field filled → spam, no notification
- scale answers 10, 9, 6, 3 → NPS 0
- .exe on a pdf-only field → refused before upload
