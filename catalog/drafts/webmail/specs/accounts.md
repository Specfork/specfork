# Accounts

**Status:** Draft · **Prefix:** ACCT

## Purpose

Connect existing mailboxes and keep them in sync both ways.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| MailAccount | id, user, email, imap_host, imap_port, smtp_host, smtp_port, auth, secret | ids, email, text, int, text, int, enum, encrypted | yes | auth: password, oauth2; ≤ 10 per user |
| Identity | account, name, email, reply_to, signature | ids, text, email, email, rich text | yes | send-as addresses |
| SyncState | account, folder, uidvalidity, highest_modseq, last_sync | ids, text, int, int, time | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ACCT-1 | Adding an account finds server settings from the email domain (published autoconfiguration and DNS records), tests IMAP and SMTP, and saves only if both work. | given a domain with autoconfiguration, when the email is entered, then hosts and ports are filled |
| ACCT-2 | Providers that support it are connected with OAuth instead of a password; tokens are refreshed before they expire. | given an OAuth account, when its token nears expiry, then it is refreshed |
| ACCT-3 | New mail appears within 10 s using IMAP IDLE where the server offers it, or polling every 2 minutes otherwise. | given IDLE support, when mail arrives, then it shows within 10 s |
| ACCT-4 | Actions in the client (read, flag, move, delete) are written back to the server, and changes made in other clients show here at the next sync. | given a message read on the phone's mail app, when synced, then it shows read here |
| ACCT-5 | Remote images in messages are blocked by default and loaded through a proxy when allowed, so senders can't see the reader's IP. | given remote images allowed, when loaded, then requests come from the proxy |
| ACCT-6 | HTML mail is shown sanitised (no scripts, forms or tracking pixels) in an isolated frame. | given a message with a script, when shown, then the script isn't run |
| ACCT-7 | Each account has send-as identities with their own signature; replies use the identity the mail was sent to. | given mail to info@, when replied to, then the reply is from info@ |

## Examples

- autoconfigured domain → settings filled
- IDLE → new mail in ≤ 10 s
- read elsewhere → read here after sync
- reply to mail sent to info@ → from info@
