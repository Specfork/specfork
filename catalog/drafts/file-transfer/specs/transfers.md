# Transfers

**Status:** Draft · **Prefix:** XFER

## Purpose

Get large files up quickly and reliably, and keep them only as long as needed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Transfer | id, sender_email, user, kind, recipients, message, files, size, created_at, expires_at | ids, email, id, enum, emails, text, list, int, time, time | yes | kind: link, email; ≤ 20 recipients |
| Transfer | password_hash, max_downloads, downloads, deleted_at | hash, int, int, time | no | — |
| File | transfer, name, size, type, hash | ids, text, int, text, hex | yes | anonymous ≤ 2 GB total; accounts ≤ 200 GB |
| Verification | email, code, expires_at | email, 6 digits, time | yes | valid 15 minutes |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| XFER-1 | Files and whole folders are added by drag and drop or picker; the total is checked against the sender's limit before uploading. | given an anonymous sender adding 3 GB, when added, then "max 2 GB" shows before upload |
| XFER-2 | Uploads go in parallel chunks and resume after a lost connection or page reload in the same browser. | given a reload at 70 %, when the page returns, then the upload continues from 70 % |
| XFER-3 | Anonymous senders confirm their email with a 6-digit code before an email transfer is sent. | given a wrong code, when entered, then the transfer isn't sent |
| XFER-4 | Email transfers send each recipient a message with the sender's note and a personal download link; link transfers show one link to copy. | given 3 recipients, when sent, then 3 emails with different links go out |
| XFER-5 | Expiry is 1 to 7 days for anonymous senders and up to 365 days for accounts; at expiry the files are deleted and the link shows "transfer expired". | given expiry 7 days, when day 8 starts, then the files are gone |
| XFER-6 | A password, if set, is asked on the download page; 5 wrong tries lock the transfer for 10 minutes. | given 5 wrong passwords, when a 6th is tried, then it is refused for 10 minutes |
| XFER-7 | With max_downloads, the transfer expires once that many full downloads happened. | given max 1, when downloaded once, then the link shows expired |
| XFER-8 | The sender can delete a transfer at once from the confirmation email or their history; deletion removes the files within 1 hour. | given delete clicked, when an hour passes, then no file remains |
| XFER-9 | Files are scanned for malware after upload; infected transfers are blocked and the sender told. | given a known malware file, when scanned, then the transfer is blocked |

## Examples

- anonymous 3 GB → "max 2 GB"
- reload at 70 % → continues
- expiry 7 days → deleted on day 8
- max 1 download → expired after it
