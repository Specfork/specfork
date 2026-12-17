# Jobs

**Status:** Draft · **Prefix:** JOB

## Purpose

Run each tool as a job on uploaded files, fast and without keeping them around.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Job | id, owner or session, tool, options, inputs, outputs, status, created_at, expires_at | ids, enum, json, list, list, enum, time, time | yes | status: queued, running, done, failed |
| InputFile | job, name, size, pages, encrypted | ids, text, int, int, bool | yes | anonymous ≤ 100 MB per file, ≤ 20 files; signed-in ≤ 1 GB, ≤ 200 files |
| Usage | owner or session, day, jobs | ids, date, int | yes | anonymous ≤ 10 jobs a day |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| JOB-1 | Files over the size or count limits are refused before upload with the limit shown. | given an anonymous 150 MB file, when dropped, then it is refused with "max 100 MB" |
| JOB-2 | Each job shows progress and finishes with a download (one file, or a ZIP for several outputs). | given a split into 4 files, when done, then a ZIP of 4 PDFs downloads |
| JOB-3 | Inputs and outputs are deleted 2 hours after the job ends, and at once when the user clicks delete; nothing is used for anything else. | given a job done 2 hours ago, when its download link opens, then the response is gone |
| JOB-4 | A finished job's output can be sent into another tool without downloading and uploading again. | given a merge result, when "compress" is chosen next, then the compress job starts with it |
| JOB-5 | A password-protected input asks for the password before processing; a wrong one fails the file with `wrong_password`. | given an encrypted PDF and a wrong password, when processed, then the error is `wrong_password` |
| JOB-6 | Damaged PDFs whose pages can still be read are repaired before processing, with a notice; unreadable files fail with `unreadable_pdf`. | given a PDF with a broken cross-reference table, when processed, then it is repaired with a notice |
| JOB-7 | Signed-in users see a 30-day job history with tools and file names (not contents). | given 3 jobs this week, when history opens, then 3 entries show |
| JOB-8 | Files are processed in isolation; a file can't make the processor read other files or reach the network. | given a PDF with an external file reference, when processed, then nothing outside the job is read |

## Examples

- anonymous 150 MB → refused, "max 100 MB"
- split into 4 → ZIP of 4
- 2 hours after job end → files gone
- wrong password → `wrong_password`
