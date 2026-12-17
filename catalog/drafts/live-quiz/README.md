---
specfork: 1
name: "@specfork/live-quiz"
summary: Host a timed quiz game on a big screen; players join with a PIN on their phones, answer against the clock, score by speed and accuracy, and see a leaderboard after each question.
license: CC-BY-4.0
tags: [education, quiz, games, classroom, live]
requires:
  "@specfork/auth": "^0.3.0"
---

# Live quiz

A teacher or event host puts a quiz on the big screen. Players join from their phones with a
game PIN and a nickname, no account needed. Each question shows with a countdown; players tap
their answer, faster right answers score more, and a leaderboard after each question keeps the
room excited. Hosts also assign quizzes as self-paced homework and see a report afterwards.

Inspired by apps like Kahoot! and Quizizz.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [quizzes.md](specs/quizzes.md) | QZ | Quizzes, question types, media, time limits, points, sharing |
| [games.md](specs/games.md) | GAME | Hosting live, joining, answering, scoring, leaderboard, teams |
| [reports.md](specs/reports.md) | RPT | Self-paced assignments, results per player and question, export |

Hosts sign in with `@specfork/auth`; players don't need an account.
