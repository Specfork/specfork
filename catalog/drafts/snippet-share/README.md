---
specfork: 1
name: "@specfork/snippet-share"
summary: Share text and code snippets by link with syntax highlighting, expiry, burn after reading, optional passwords or client-side encryption, revisions, forks, raw views and embeds.
license: CC-BY-4.0
tags: [developer-tools, code, sharing, snippets, privacy]
requires:
  "@specfork/auth": "^0.3.0"
---

# Snippet share

Paste some text or code, get a short link. Snippets are highlighted by language, can expire
or be deleted after the first read, and can be locked with a password or encrypted in the
browser so the server never sees them. Signed-in users keep their snippets, revise them, and
others fork or embed them.

Inspired by apps like Pastebin and GitHub Gist.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [snippets.md](specs/snippets.md) | SNIP | Creating, files, languages, expiry, burn after reading, passwords, encryption |
| [sharing.md](specs/sharing.md) | SHR | Visibility, raw and download, revisions, forks, stars, embeds, abuse reports |

Snippets can be made without an account; `@specfork/auth` accounts own, edit and list theirs.
