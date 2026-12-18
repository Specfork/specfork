---
specfork: 1
name: "@specfork/ai-search"
summary: Ask a question in plain language; the app searches the web, reads the best sources and writes an answer with numbered citations, then takes follow-up questions in the same thread.
license: CC-BY-4.0
tags: [ai, search, research, llm, citations]
requires:
  "@specfork/auth": "^0.3.0"
---

# AI search

Instead of ten links, the user gets an answer. The app turns the question into web searches,
fetches and reads the top results, and has a language model write a short answer in which
every claim points to a numbered source. Follow-up questions keep the context; threads can be
saved in collections and shared.

Inspired by apps like Perplexity.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [answers.md](specs/answers.md) | ANS | Question to answer pipeline, citations, streaming, refusing to guess |
| [sources.md](specs/sources.md) | SRC | Web search, fetching pages, source focus, uploaded files |
| [threads.md](specs/threads.md) | THR | Follow-ups, history, collections, sharing, limits |

People sign in with `@specfork/auth`; signed-out use is allowed with lower limits.
