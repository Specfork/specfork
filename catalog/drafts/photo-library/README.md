---
specfork: 1
name: "@specfork/photo-library"
summary: Back up photos and videos from phones, browse a timeline, keep albums, share with people or by link, find photos by date, place, person or content, with trash and storage quotas.
license: CC-BY-4.0
tags: [personal, photos, backup]
requires:
  "@specfork/auth": "^0.3.0"
---

# Photo library

People back up the photos and videos on their phones automatically and browse everything
in one timeline. Metadata from the files places each photo in time and on a map; faces and
content labels make photos searchable. Albums collect photos, and are shared with other
users or by link. Deleted items wait in the trash before they are gone.

Inspired by apps like Google Photos and iCloud Photos.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [library.md](specs/library.md) | LIB | Assets, upload, duplicates, metadata, timeline, favorites, archive, trash, quota |
| [backup.md](specs/backup.md) | BAK | Phone backup, resumable uploads, freeing up space |
| [albums.md](specs/albums.md) | ALB | Albums, sharing with users, public links |
| [search.md](specs/search.md) | SRCH | Search by date, place, camera, people and content; map |

People sign in with `@specfork/auth`. A library belongs to one user; sharing (ALB) is how
others see it. All times are stored in UTC with the original offset kept.
