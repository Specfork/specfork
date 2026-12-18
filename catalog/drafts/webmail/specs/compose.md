# Compose

**Status:** Draft · **Prefix:** COMP

## Purpose

Write and send mail with fewer mistakes.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Draft | id, account, identity, to, cc, bcc, subject, body, attachments, in_reply_to, updated_at | ids, id, lists, text, rich text, list, id, time | yes | attachments ≤ 25 MB total unless the server allows more |
| ScheduledSend | draft, send_at | ids, time | no | — |
| Template | user, name, subject, body | ids, text, text, rich text | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| COMP-1 | Drafts save to the server's Drafts folder every 5 s while typing. | given typing stops, when 5 s pass, then the draft is on the server |
| COMP-2 | Reply, reply all and forward fill recipients and quote the original; reply all leaves out the user's own addresses. | given reply all on a mail to Ana and the user, when composed, then To has Ana only |
| COMP-3 | Recipients autocomplete from contacts and recent correspondents. | given "an" typed, when shown, then Ana is suggested |
| COMP-4 | Undo send holds the message for the chosen 5–30 s before sending; undo returns it to the editor. | given a 10 s window, when undo is pressed after 5 s, then the message isn't sent |
| COMP-5 | Send later schedules a message for a time; it is sent at that time even when the user is offline. | given send at 08:00, when 08:00 comes with the browser closed, then it is sent |
| COMP-6 | Mentioning an attachment ("attached", "enclosed") with no attachment asks before sending. | given "see attached" and no file, when sent, then a prompt asks to confirm |
| COMP-7 | Sent messages are saved to the Sent folder unless the server saves them itself. | given a server that doesn't save sent mail, when sent, then a copy is in Sent |
| COMP-8 | Templates insert saved text with subject. | given template "Thanks", when inserted, then its body is added |

## Examples

- reply all → own address left out
- undo after 5 s of 10 → not sent
- "see attached" and no file → prompt
- send at 08:00 → sent offline
