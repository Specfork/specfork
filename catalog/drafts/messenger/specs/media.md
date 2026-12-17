# Media

**Status:** Draft · **Prefix:** MEDIA

## Purpose

Share photos, voice and files privately, and keep chat history safe when changing phones.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Attachment | message, kind, encrypted_blob, key, digest, size, duration_s, thumbnail | ids, enum, file, bytes, bytes, int, int, image | yes | kind: image, video, voice, file; ≤ 2 GB |
| AutoDownload | account, network, kinds | ids, enum, set | yes | network: wifi, mobile, roaming |
| Backup | account, location, encrypted, key_hint, last_at | ids, enum, bool, text, time | no | encrypted with a 64-digit key or passphrase |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MEDIA-1 | Attachments are encrypted with a random key on the device and uploaded; only the key and digest travel inside the encrypted message. | given a photo sent, when the stored blob is inspected, then it can't be opened without the key |
| MEDIA-2 | Photos and videos are compressed before sending unless the user picks "original quality". | given a 12 MB photo, when sent normally, then the upload is smaller than 2 MB |
| MEDIA-3 | Voice notes record while holding the button (or locked hands-free), show a waveform and play at 1×, 1.5× or 2×. | given a voice note at 2×, when played, then it lasts half as long |
| MEDIA-4 | Auto-download follows the user's settings per network; other media shows a download button. | given mobile data with images only, when a video arrives, then it waits for a tap |
| MEDIA-5 | Uploaded blobs are deleted from the server 30 days after upload or once every recipient device downloaded them. | given all recipients downloaded, when cleanup runs, then the blob is deleted |
| MEDIA-6 | Chat history backs up only if the user turns it on, end-to-end encrypted with a key or passphrase the server never sees, and restores on a new phone with it. | given a wrong passphrase, when restoring, then nothing is restored |
| MEDIA-7 | "View once" photos and videos can be opened once by the recipient and then disappear. | given a view-once photo opened, when closed, then it can't be opened again |

## Examples

- stored blob → unreadable without key
- 12 MB photo → under 2 MB
- voice at 2× → half the time
- view once → gone after opening
