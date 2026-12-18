---
specfork: 1
name: "@specfork/help-center"
summary: A public help center of articles in categories and sections, written and reviewed by the team, in several languages, with search, suggested articles on the contact form and article feedback.
license: CC-BY-4.0
tags: [support, knowledge-base, documentation, self-service, help-center]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
---

# Help center

Customers find answers themselves. The support team writes articles, organises them into
categories and sections, and publishes them on a branded site in several languages. Search
finds the right article, the contact form suggests articles before a ticket is sent, and
readers say whether an article helped, so the team knows what to improve.

Inspired by apps like Zendesk Guide and Help Scout Docs.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [articles.md](specs/articles.md) | ART | Categories, sections, articles, drafts and review, versions, translations |
| [site.md](specs/site.md) | SITE | Public site, theme, domain, visibility, SEO, search, contact form suggestions |
| [feedback.md](specs/feedback.md) | FB | Helpful votes, comments, search gaps, article stats |

Writers belong to a team (`@specfork/teams`) and sign in with `@specfork/auth`.
