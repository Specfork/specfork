# Albums

**Status:** Draft · **Prefix:** ALB

## Purpose

Collect photos into albums and share them with other users or anyone with a link.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Album | id, owner, title, description, cover | ids, text, text, asset id | id, owner, title yes | title 1–200; description ≤ 2,000 |
| Album | order | enum | yes | oldest_first (default), newest_first |
| AlbumAsset | album, asset, added_by, added_at | ids, time | yes | ≤ 20,000 per album |
| AlbumMember | album, user, role | ids, enum | yes | viewer, contributor |
| Link | album, token, password_hash, expires_at, allow_download, allow_upload | ids, text, hash, time, bool, bool | token yes | token ≥ 128 random bits; defaults: download on, upload off |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ALB-1 | An asset can be in any number of albums; adding the same asset twice to one album has no effect. | given photo p in album A, when I add p to A again, then A holds p once |
| ALB-2 | Album assets are ordered by taken_at per the album's `order`; the cover is the chosen asset, else the first in order. | given no cover chosen and order oldest_first, when the album is listed, then its cover is its oldest photo |
| ALB-3 | Sharing with a user: viewers see the album's assets; contributors also add their own assets and remove those they added. | given Ben as contributor, when Ben removes a photo Ana added, then the error is `forbidden` |
| ALB-4 | Assets a member adds stay in the member's library and count toward the member's quota; the album owner sees but can't delete them. | given Ben adds his photo to Ana's album, when Ana deletes it from her library, then the error is `forbidden` |
| ALB-5 | Leaving or being removed from an album removes one's own added assets from it. | given Ben added 5 photos, when Ben leaves, then those 5 are gone from the album |
| ALB-6 | A link opens the album without an account when not expired and, if it has a password, after the password is entered; wrong passwords are limited to 10 per hour per link. | given a link with password, when an anonymous visitor enters it, then the album shows |
| ALB-7 | With `allow_download` off, link visitors see previews only and no original downloads; with `allow_upload` on, they can add photos, which count toward the album owner's quota. | given download off, when a visitor requests an original, then the response is `forbidden` |
| ALB-8 | Link pages strip GPS location from what they show and serve unless the owner turns location on for the link. | given a photo with GPS and location off, when a visitor downloads it, then the file has no GPS data |
| ALB-9 | Deleting an album keeps its assets in their owners' libraries. | given album A with 10 photos, when A is deleted, then the 10 photos are still in my timeline |

## Examples

- add p to A twice → A holds p once
- Ben contributor removes Ana's photo → `forbidden`
- Ben leaves after adding 5 → those 5 removed
- link with location off → downloaded file without GPS
