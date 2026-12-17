# Downloads

**Status:** Draft · **Prefix:** DL

## Purpose

Make receiving as easy as one click, and tell the sender it arrived.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Download | transfer, recipient, file or all, at, completed | ids, email or none, id or all, time, bool | yes | no IP stored |
| Request | id, owner, title, message, expires_at, token | ids, text, text, time, text | no | a link others upload into |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DL-1 | The download page lists files with names, sizes and the sender's note; images, PDFs, audio and video can be previewed before downloading. | given an image in the transfer, when the page opens, then a preview shows |
| DL-2 | "Download all" streams one ZIP of every file as it is built; single files download on their own. | given 4 files, when download all is used, then one ZIP of 4 arrives |
| DL-3 | Downloads support ranges so they resume after a break. | given a download stopped at 50 %, when resumed, then only the rest is fetched |
| DL-4 | The sender is notified when each recipient downloads, and when an unopened transfer is about to expire (1 day before). | given a recipient downloads, when completed, then the sender gets a notification naming them |
| DL-5 | Accounts can create upload requests: a link where anyone sends files to the owner, ending at expiry. | given a request link, when someone uploads 2 files, then the owner gets a transfer with 2 files |
| DL-6 | Download links can't be guessed (128 random bits) and aren't listed or indexed. | given a download page, when fetched, then it tells search engines not to index it |

## Examples

- image in transfer → preview
- 4 files → one ZIP
- recipient downloads → sender notified
- request link + 2 files → owner gets them
