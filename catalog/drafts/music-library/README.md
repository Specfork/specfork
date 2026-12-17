---
specfork: 1
name: "@specfork/music-library"
summary: Stream your own music collection to any device with artists, albums and genres from file tags, playlists and smart playlists, favourites, play history, a play queue and offline downloads.
license: CC-BY-4.0
tags: [music, audio, streaming, self-hosted, media]
requires:
  "@specfork/auth": "^0.3.0"
---

# Music library

A server reads folders of music files, builds a browsable library of artists, albums and
tracks from their tags, and streams them to web and phone apps. Listeners build playlists,
star favourites, pick up their queue on another device, and download albums for offline
listening. Each person in a household has their own playlists and history.

Inspired by apps like Spotify and Apple Music.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [library.md](specs/library.md) | LIB | Folder scan, tags, artists and albums, artwork, browsing, search |
| [playback.md](specs/playback.md) | PLAY | Streaming, transcoding, queue, gapless, volume levelling, history |
| [playlists.md](specs/playlists.md) | PL | Playlists, smart playlists, favourites, sharing, offline downloads |

Listeners sign in with `@specfork/auth`; the server admin chooses which folders each user can see.
