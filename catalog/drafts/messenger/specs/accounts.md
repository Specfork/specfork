# Accounts

**Status:** Draft · **Prefix:** ACC

## Purpose

Find the people you know and use one account on several devices.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Account | id, phone, username, name, avatar, about, registered_at | ids, E.164, text, text, image, text, time | yes | username `[a-z0-9_.]{5,32}` optional |
| Device | id, account, kind, name, linked_at, last_seen | ids, enum, text, time, time | yes | kind: primary phone, linked; ≤ 4 linked |
| Block | account, blocked | ids | no | — |
| Privacy | account, last_seen, profile_photo, read_receipts, groups_add | ids, enum, enum, bool, enum | yes | everyone, contacts, nobody |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ACC-1 | Sign-up verifies the phone number with a 6-digit code by SMS or call; a new sign-up with the same number on another phone ends the old primary device's session. | given the number registered on a new phone, when verified, then the old phone is signed out |
| ACC-2 | Contacts are found by checking hashed phone numbers from the address book against registered users, without the server keeping the address book. | given 200 contacts of which 50 registered, when synced, then 50 are shown as users |
| ACC-3 | Linked devices are added by scanning a QR code with the primary phone and work even when the phone is off. | given the phone off, when a message arrives, then the linked laptop still receives it |
| ACC-4 | Linked devices unused for 30 days are unlinked. | given a laptop unused 31 days, when checked, then it is unlinked |
| ACC-5 | Blocking someone stops their messages and calls and hides the user's profile updates from them; they aren't told. | given Ben blocked, when he sends a message, then Ana never receives it |
| ACC-6 | Privacy settings decide who sees last seen, profile photo and about, and who can add the user to groups. | given last seen "nobody", when Ben looks at Ana, then no last-seen time shows |
| ACC-7 | Messages from people not in contacts arrive as requests that the user accepts, deletes or blocks. | given a stranger messages Ana, when it arrives, then it shows as a request |
| ACC-8 | A registration lock PIN, if set, is needed to register the number on a new phone. | given a PIN set, when the number is registered elsewhere without it, then registration fails |

## Examples

- new phone → old one signed out
- 50 of 200 contacts registered → 50 shown
- phone off → laptop still gets messages
- stranger → message request
