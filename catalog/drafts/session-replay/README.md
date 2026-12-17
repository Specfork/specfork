---
specfork: 1
name: "@specfork/session-replay"
summary: Record how visitors use a website and replay their sessions, find sessions by what happened in them, see click, scroll and movement heatmaps, with masking that keeps personal data out.
license: CC-BY-4.0
tags: [analytics, session-replay, heatmaps, ux, privacy]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/privacy": "^0.1.0"
---

# Session replay

A small script on a website records what happens on each page (changes to the page, mouse
moves, clicks, scrolls, typing as masked characters) and the team replays sessions like a
video to see where people get stuck. Sessions can be found by page, click, error or rage
click, and heatmaps add up where everyone clicked and how far they scrolled. Text people type
and anything marked private is masked before it leaves the browser.

Inspired by apps like Hotjar and FullStory.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [recording.md](specs/recording.md) | REC | Recorder script, page snapshots, events, masking, sampling, consent |
| [replay.md](specs/replay.md) | PLAY | Player, timeline, skipping inactivity, finding sessions, sharing |
| [heatmaps.md](specs/heatmaps.md) | HEAT | Click, movement and scroll heatmaps per page and device |

A site belongs to a team (`@specfork/teams`); visitors' rights follow `@specfork/privacy`.
