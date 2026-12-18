---
specfork: 1
name: "@specfork/ai-chat"
summary: Chat with language models from configured providers, with branching conversations, file and image input, document retrieval, saved prompts, assistants and usage limits.
license: CC-BY-4.0
tags: [saas, ai, chat]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
---

# AI chat

People chat with large language models through one app. Admins connect model providers and
decide which models each person may use and how much. Users keep conversations, branch them
by editing or regenerating, attach images and documents, build reusable prompts and
assistants, and share a read-only snapshot of a chat.

Inspired by apps like ChatGPT and Gemini.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [models.md](specs/models.md) | MDL | Providers, models, capabilities, access per role |
| [chats.md](specs/chats.md) | CHAT | Conversations, messages, streaming, branching, context window, sharing |
| [files.md](specs/files.md) | FILE | Images and documents in a chat, knowledge collections, retrieval with citations |
| [prompts.md](specs/prompts.md) | PRM | Saved prompts with variables, assistants |
| [usage.md](specs/usage.md) | USE | Token accounting, limits, cost report, retention |

An organization is a team (`@specfork/teams`); people sign in with `@specfork/auth`. Token
counts are those the provider reports.
