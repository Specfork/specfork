# Mailbox

**Status:** Draft · **Prefix:** MBX

## Purpose

Read mail as conversations, keep the inbox tidy, and find anything fast.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Message | id, account, folder, uid, message_id, in_reply_to, references, from, to, cc, subject, date, flags, labels, size | ids, text, int, text, text, list, address, list, list, text, time, set, list, int | yes | — |
| Thread | id, account, messages, subject, last_date, unread | ids, list, text, time, int | yes | built from references and subject |
| Label | account, name, color, folder | ids, text, color, text | yes | labels map to IMAP folders or keywords |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MBX-1 | Messages group into threads by Message-ID, In-Reply-To and References; without those, by normalised subject within 7 days between the same people. | given a reply with In-Reply-To set, when synced, then it joins the original's thread |
| MBX-2 | The inbox lists threads newest first with sender names, subject, snippet, attachment and label marks, and unread in bold. | given an unread thread, when listed, then it is bold |
| MBX-3 | Archive removes a thread from the inbox and keeps it in All Mail; delete moves it to Trash, emptied after 30 days. | given a thread archived, when searched, then it is found |
| MBX-4 | Labels can be added to threads; a thread can have several; on servers without keywords, labels are folders and a thread is in one. | given labels work and travel added, when shown, then both labels appear |
| MBX-5 | Search covers from, to, subject, body and attachment names, with operators (from:, to:, subject:, has:attachment, is:unread, before:, after:, label:), and answers in under 1 s for 100,000 messages. | given from:ana has:attachment, when searched, then only Ana's mails with attachments show |
| MBX-6 | Opening a thread marks it read after 1 s, or never, as set. | given mark-as-read on open, when the thread opens, then it is read after 1 s |
| MBX-7 | Unsubscribe links from list headers are shown at the top of newsletters and work in one click. | given a newsletter with List-Unsubscribe, when the link is used, then the unsubscribe request is sent |

## Examples

- reply with In-Reply-To → same thread
- archived → still found
- from:ana has:attachment → filtered
- List-Unsubscribe → one-click link
