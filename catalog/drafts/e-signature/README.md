---
specfork: 1
name: "@specfork/e-signature"
summary: Upload a document, place signature and form fields for each signer, send it for signing in order or all at once, sign in the browser, and get a sealed PDF with an audit trail.
license: CC-BY-4.0
tags: [e-signature, documents, contracts, workflow, pdf]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
  "@specfork/webhooks": "^0.3.0"
---

# E-signature

A sender uploads a contract, adds the people who must sign, and places fields where each one
signs, initials, dates or fills in details. Signers get an email link, sign in the browser on
any device without an account, and everyone gets the completed PDF, sealed against changes,
with a certificate that records who did what and when.

Inspired by apps like DocuSign and Dropbox Sign.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [envelopes.md](specs/envelopes.md) | ENV | Documents, recipients, roles, fields, routing order |
| [signing.md](specs/signing.md) | SIGN | Signing session, verification, signatures, decline, reminders |
| [completion.md](specs/completion.md) | DONE | Sealing, audit trail, certificate, storage, events |
| [templates.md](specs/templates.md) | TPL | Templates, bulk send, signing links on a website |

Senders belong to a team (`@specfork/teams`) and sign in with `@specfork/auth`; signers don't need an account.
