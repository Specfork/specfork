# Files

**Status:** Draft · **Prefix:** FILE

## Purpose

Let app users upload and download files, guarded by the same kind of rules as records.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Bucket | project, name, public, max_size, allowed_types | ids, text, bool, int, set | yes | max size ≤ 5 GB |
| Object | bucket, path, size, type, hash, owner, metadata, created_at | ids, text, int, text, hex, id, map, time | yes | path ≤ 1,024 bytes |
| SignedUrl | object, expires_at, action | ids, time, enum | no | 1 min – 7 days; action: read, write |
| Variant | object, width, height, format | ids, int, int, enum | no | made on request, cached |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FILE-1 | Uploads and downloads are allowed by rules on bucket paths, using `auth` and the path's parts (for example `users/{uid}/*` only for `auth.id == uid`). | given Ben uploading to users/ana/x.png, when checked, then it is denied |
| FILE-2 | Uploads over the bucket's max size or of types not allowed are refused before storing. | given allowed image/*, when a PDF is uploaded, then the error is `type_not_allowed` |
| FILE-3 | Large uploads go in parts and resume after a break. | given an upload cut at 50 %, when resumed, then only the rest is sent |
| FILE-4 | Public buckets serve files to anyone by URL; private ones need a token or a signed URL that expires. | given a signed URL valid 10 minutes, when used after 11, then it is refused |
| FILE-5 | Images can be fetched resized (`?w=200&h=200&fit=cover`) and converted (webp, avif); variants are cached. | given ?w=200 on a 2,000 px image, when fetched, then a 200 px wide image is returned |
| FILE-6 | Deleting a record doesn't delete files; a file field's files can be set to delete with their record. | given cascade on, when the record is deleted, then its files are deleted |
| FILE-7 | Storage used per bucket and per project is shown in the console with downloads per day. | given 3 files of 1 MB, when the console loads, then the bucket shows 3 MB |

## Examples

- Ben to users/ana/x.png → denied
- PDF into an image bucket → `type_not_allowed`
- signed URL after expiry → refused
- ?w=200 → 200 px wide
