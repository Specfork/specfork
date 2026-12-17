---
specfork: 1
name: "@specfork/async-video"
summary: Record your screen and camera, share a link the moment you stop, and let viewers watch at any speed, comment and react at timestamps, while you see who watched and how far.
license: CC-BY-4.0
tags: [video, screen-recording, async, communication, collaboration]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Async video

Instead of a meeting, someone records a short video of their screen with their face in a
corner and sends the link. The link works as soon as recording stops. Viewers watch at their
own speed, read the transcript, and leave comments and reactions at the exact moment. The
creator sees who watched and trims or updates the video without changing the link.

Inspired by apps like Loom.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [recording.md](specs/recording.md) | REC | Recorder, sources, camera bubble, upload while recording |
| [videos.md](specs/videos.md) | VID | Playback, transcript, trimming, library, privacy, embeds |
| [feedback.md](specs/feedback.md) | FBK | Timestamped comments, reactions, viewer insights |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
