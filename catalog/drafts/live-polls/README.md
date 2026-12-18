---
specfork: 1
name: "@specfork/live-polls"
summary: The audience joins with a short code; presenters run live polls, word clouds, ratings and open questions, and a moderated Q&A with upvotes, all shown on a presenter screen as results come in.
license: CC-BY-4.0
tags: [events, polls, audience, q-and-a, presentations]
requires:
  "@specfork/auth": "^0.3.0"
---

# Live polls

At a talk, meeting or class, the audience opens a short link or enters a code on their phones.
The presenter launches polls one by one and results build up live on the big screen. People
ask questions and upvote others; a moderator approves them and the presenter answers the most
popular first. Results stay available afterwards.

Inspired by apps like Slido and Mentimeter.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [events.md](specs/events.md) | EVT | Events, joining by code, presenter screen, participants |
| [polls.md](specs/polls.md) | POLL | Poll types, voting, live results, quiz mode |
| [questions.md](specs/questions.md) | QA | Audience questions, upvotes, moderation, answered and archived |

Presenters sign in with `@specfork/auth`; audience members join anonymously or with a name.
