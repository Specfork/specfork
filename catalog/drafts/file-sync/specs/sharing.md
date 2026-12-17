# Sharing

**Status:** Draft · **Prefix:** SHARE

## Purpose

Work on folders with other people, and give anyone a link to a file or folder.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Share | node, principal, role, by, at | ids, user or group or email, enum, id, time | yes | role: viewer, commenter, editor, owner |
| Link | id, node, token, access, expires_at, password_hash, allow_download | ids, text, enum, time, hash, bool | yes | token ≥ 128 random bits; access: view, edit |
| Link | view_count | int | yes | 0 |
| FileRequest | id, folder, title, deadline, token | ids, text, time, text | no | uploaders can't see others' files |
| TeamPolicy | team, external_sharing, link_default_expiry_days | ids, enum, int | no | external_sharing: on, links_off, off |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHARE-1 | Sharing a folder gives access to everything inside it; the folder appears in each person's space and syncs to their devices. | given Ana shares Plans with Ben as editor, when Ben's desktop syncs, then Plans appears there |
| SHARE-2 | Viewers open and download; commenters also comment; editors also add, change, move and delete; owners also share and change roles. | given a viewer, when they upload into the folder, then the error is `forbidden` |
| SHARE-3 | Sharing with an email that has no account sends an invite; access starts when they sign up with that email. | given an invite to c@x.co, when C signs up with c@x.co, then C sees the folder |
| SHARE-4 | Files a person adds to a shared folder count against the owner's quota, not the person's. | given Ben adds 1 GB to Ana's shared folder, when quotas update, then Ana's used grows by 1 GB |
| SHARE-5 | A link works for anyone who has it until it expires or is removed; with a password it asks first; with downloads off it only previews. | given an expired link, when opened, then the page says the link has expired |
| SHARE-6 | Links to a folder show its current content; a link never gives more than its own access. | given a view link, when opened, then there is no upload button |
| SHARE-7 | A file request gives a link where anyone uploads into a folder without seeing what's there; the owner is notified of each upload. | given a file request, when someone uploads, then the owner is notified and the uploader sees only their own file |
| SHARE-8 | Team admins can forbid sharing outside the team, or links only, and set a default and maximum link expiry. | given external sharing off, when a member shares with an outside email, then the error is `sharing_restricted` |
| SHARE-9 | Removing someone's access stops it at once; files they synced stay on their devices but stop syncing. | given Ben removed, when he edits a synced copy, then it is not uploaded |

## Examples

- Ana shares Plans with Ben → appears on Ben's desktop
- Ben adds 1 GB to Ana's folder → Ana's quota used +1 GB
- expired link → "link has expired"
- external sharing off → `sharing_restricted`
