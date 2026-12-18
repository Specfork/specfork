---
specfork: 1
name: "@specfork/form-builder"
summary: Build forms and surveys from many field types, show them all at once or one question at a time, branch with conditional logic, accept files, collect and export responses.
license: CC-BY-4.0
tags: [forms, surveys, no-code, data-collection]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# Form builder

People build forms and surveys from typed fields without code, and share them by link or embed
them on a page. Respondents fill them in without an account, either as one page or one question
at a time. Logic shows, hides and skips questions and computes scores; responses land in a
table, can be exported, and are sent on to other tools.

Inspired by apps like Typeform, Google Forms and Jotform.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [forms.md](specs/forms.md) | FORM | Forms, fields and their validation, layout modes, themes |
| [logic.md](specs/logic.md) | LOGIC | Conditions, jumps, hidden fields, variables and scores, answer piping |
| [responses.md](specs/responses.md) | RESP | Filling in, partial answers, uploads, the response table, export |
| [publishing.md](specs/publishing.md) | PUB | Links, embedding, closing rules, notifications, integrations |

Forms belong to a team (`@specfork/teams`); builders sign in with `@specfork/auth`, respondents don't need to.
