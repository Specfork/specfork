---
specfork: 1
name: "@specfork/flashcards"
summary: Create decks of flashcards with text, images and audio, study them in flip, learn, test and match modes, schedule reviews with spaced repetition, share decks, and track progress.
license: CC-BY-4.0
tags: [education, flashcards, spaced-repetition, studying, learning]
requires:
  "@specfork/auth": "^0.3.0"
---

# Flashcards

Students and lifelong learners memorise vocabulary, terms and facts. They make decks of cards
(or copy a shared one), study them in several modes, and let spaced repetition decide which
cards to review each day so each card comes back just before it would be forgotten. Stats
show how much is learned and what is due.

Inspired by apps like Quizlet and Brainscape.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [decks.md](specs/decks.md) | DECK | Decks, cards, media, import and export, sharing, folders |
| [study.md](specs/study.md) | STDY | Study modes, answer checking, sessions |
| [review.md](specs/review.md) | SRS | Spaced repetition scheduling, daily limits, stats, reminders |

People sign in with `@specfork/auth`; studying works offline and syncs.
