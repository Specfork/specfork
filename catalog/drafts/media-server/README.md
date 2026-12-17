---
specfork: 1
name: "@specfork/media-server"
summary: "Stream your own films and series to any device: library scans, metadata and artwork, continue watching, subtitles and audio tracks, transcoding, and household users with parental limits."
license: CC-BY-4.0
tags: [media, video, streaming, self-hosted, home]
requires:
  "@specfork/auth": "^0.3.0"
---

# Media server

A server at home watches folders of video files, recognises films and episodes, and fetches
titles, posters and descriptions. Household members stream from any device, pick up where
they left off, and get a version their device and connection can play. Each person has their
own profile, history and limits.

Inspired by apps like Plex.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [libraries.md](specs/libraries.md) | LIB | Libraries, folder scans, matching, metadata, collections |
| [playback.md](specs/playback.md) | PLAY | Direct play, transcoding, subtitles and audio, progress, continue watching |
| [users.md](specs/users.md) | USR | Household users, library access, ratings limits, remote access, sessions |

The server owner and household users sign in with `@specfork/auth`.
