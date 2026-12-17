# Files

**Status:** Draft · **Prefix:** FILE

## Purpose

Keep files and folders in the cloud, move them around, see them without downloading, find them.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Node | id, owner_space, parent, name, kind | ids, text, enum | yes | kind: file, folder; name 1–255 bytes, no `/`, `\`, NUL, not `.` or `..` |
| File | size, content_hash, mime, modified_at, version | int, hex, text, time, id | yes | ≤ 50 GB per file |
| Space | id, owner, quota_bytes, used_bytes | ids, int, int | yes | personal or team space |
| Upload | id, node, size, chunk_size, received | ids, int, int, set | yes | chunks of 4–64 MB; expires after 24 h |
| Preview | file, kind, status | ids, enum, enum | no | kind: thumbnail, pdf, text, video stream |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FILE-1 | Names are unique in a folder ignoring case; uploading a name that exists either adds a new version (FILE-2) or is renamed "name (1).ext" when the user chooses keep both. | given "a.txt", when "A.TXT" is uploaded with keep both, then it is stored as "A (1).TXT" |
| FILE-2 | Uploading over an existing file makes a new version of the same file; links and shares to it keep working. | given a shared link to a.txt, when a.txt is replaced, then the link serves the new content |
| FILE-3 | Large files upload in chunks that can resume after a break; the file appears only once every chunk arrived and the content hash matches. | given an upload cut at 60 %, when resumed, then only the missing chunks are sent |
| FILE-4 | Content is stored once per space by hash: uploading identical bytes again sends nothing but the hash. | given a 1 GB file already in the space, when the same file is uploaded elsewhere, then 0 bytes of content are sent |
| FILE-5 | An upload that would pass the space's quota is refused with `quota_exceeded`; owners are warned at 90 % and 100 %. | given 9.5 of 10 GB used, when a 1 GB file is uploaded, then the error is `quota_exceeded` |
| FILE-6 | Moving or renaming changes only the node, never the content, and is instant whatever the size. | given a 20 GB folder, when moved, then it completes in under 1 s |
| FILE-7 | Folders download as one ZIP file streamed as it is built, up to 20 GB or 10,000 files. | given a folder of 3 files, when downloaded, then one ZIP of 3 files arrives |
| FILE-8 | Previews: images, PDFs and office documents get thumbnails and a page view, text and code files show with highlighting, videos stream at a lower quality; files over 500 MB get no preview. | given a PDF, when opened in the web app, then its pages show without downloading |
| FILE-9 | Search matches file and folder names, and the text inside documents and PDFs, limited to what the user can see. | given a PDF containing "invoice 42", when "invoice 42" is searched, then the PDF is listed |
| FILE-10 | Starred files and recently opened files (last 50) are listed for quick access. | given 3 starred files, when Starred opens, then those 3 are listed |

## Examples

- "A.TXT" next to "a.txt", keep both → "A (1).TXT"
- upload cut at 60 % → resume sends the rest
- identical 1 GB file again → 0 bytes sent
- 9.5 of 10 GB + 1 GB → `quota_exceeded`
