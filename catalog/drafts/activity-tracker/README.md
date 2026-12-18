---
specfork: 1
name: "@specfork/activity-tracker"
summary: Upload or record GPS activities like runs, rides and hikes, see maps, splits, pace, heart rate and elevation, track personal records and segment times, and follow friends with privacy zones.
license: CC-BY-4.0
tags: [fitness, running, cycling, gps, sports]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Activity tracker

Runners, cyclists and hikers record activities with their phone or upload them from a sports
watch. Each activity gets a map, distance, time, pace or speed, splits, heart rate and
elevation. Best efforts become personal records, popular stretches of road become segments
with leaderboards, and friends follow each other's training. Privacy zones hide where people
live. Gym workouts logged set by set are `@specfork/fitness-log`.

Inspired by apps like Strava and Garmin Connect.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [activities.md](specs/activities.md) | ACT | Recording, file upload, metrics, splits, maps, gear |
| [records.md](specs/records.md) | REC | Best efforts, personal records, segments, training totals |
| [social.md](specs/social.md) | SOC | Following, feed, reactions, privacy zones and visibility |

Athletes sign in with `@specfork/auth`.
