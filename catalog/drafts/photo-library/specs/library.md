# Library

**Status:** Draft · **Prefix:** LIB

## Purpose

A user's photos and videos: what is stored, how it is ordered, and how it is removed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Asset | id, owner, kind | ids, enum | yes | photo, video |
| Asset | original | file | yes | jpeg, png, heic, heif, webp, gif, dng, mp4, mov; ≤ 10 GB |
| Asset | sha256 | hex | yes | of the original bytes |
| Asset | taken_at, taken_offset | time, minutes | yes | see LIB-4 |
| Asset | width, height, duration_s, camera, lens | ints, text | no | — |
| Asset | lat, lon | decimal | no | from GPS metadata |
| Asset | favorite, archived | bool | yes | default false |
| Asset | trashed_at | time | no | — |
| Derivative | asset, size | id, enum | yes | thumb (250 px long side), preview (1,440 px), video_playable |
| User | quota_bytes | int | no | null = unlimited |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LIB-1 | Uploading a file whose sha256 matches one of the user's assets (also in the trash) stores nothing new and returns the existing asset with `duplicate: true`. | given an uploaded photo, when I upload the same bytes again, then the response is the existing asset with duplicate true |
| LIB-2 | Files of another type are refused with `unsupported_type`; uploads that would exceed the quota are refused with `quota_exceeded`. | given 10 MB left, when I upload a 12 MB video, then the error is `quota_exceeded` |
| LIB-3 | Width, height, camera, lens, GPS and duration are read from the file's metadata; the original file is never modified. | given a photo with GPS 38.72, −9.14, when uploaded, then lat 38.72 and lon −9.14 are stored |
| LIB-4 | `taken_at` comes from the capture date in metadata with its offset; without one, from the file's modification time; else the upload time. | given a photo without capture date and modified 2024-05-01, when uploaded, then taken_at is 2024-05-01 |
| LIB-5 | Thumbnails and previews are made after upload with orientation applied; videos that browsers can't play get a playable copy. | given a portrait photo stored rotated with an orientation tag, when its thumbnail is shown, then it is upright |
| LIB-6 | The timeline lists non-archived, non-trashed assets by taken_at, newest first, grouped by local date (taken_at + offset). | given photos taken 23:30+02:00 on 1 May and 00:10+02:00 on 2 May, when shown, then they are under 1 May and 2 May |
| LIB-7 | The owner can change taken_at and location of one or many assets; the change is stored apart from the original metadata and can be reset. | given a wrong date, when I set 2020-01-01 and later reset it, then taken_at is again the file's date |
| LIB-8 | Archived assets leave the timeline but stay in albums and search. | given an archived photo in album A, when I open A, then the photo is shown |
| LIB-9 | Deleting moves assets to the trash, removing them from timeline, albums and shares; they are restored to all of those within 30 days, then deleted for good with derivatives. | given a photo in album A, when I trash and restore it, then it is back in A |
| LIB-10 | Quota usage counts original sizes of all assets including the trash; derivatives don't count. | given 2 GB of originals and 300 MB of thumbnails, when usage is shown, then it is 2 GB |
| LIB-11 | Downloading gives the original file; a multi-select download gives a zip of originals with their file names, numbered on clashes. | given two "IMG_1.jpg", when downloaded together, then the zip has IMG_1.jpg and IMG_1 (1).jpg |

## Examples

- same bytes twice → existing asset, duplicate true
- no capture date, modified 2024-05-01 → taken_at 2024-05-01
- 23:30+02:00 on 1 May → grouped under 1 May
- 2 GB originals + 300 MB thumbs → usage 2 GB
