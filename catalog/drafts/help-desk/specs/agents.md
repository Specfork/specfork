# Agents and customers

**Status:** Draft · **Prefix:** AGT

## Purpose

Help agents work fast without stepping on each other, and keep customers informed and heard.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| View | id, team, name, conditions, columns, sort, shared | ids, text, list, list, field, bool | yes | — |
| Macro | id, team, name, actions, shared | ids, text, list, bool | yes | actions: add comment (with placeholders), set fields, add tags |
| Presence | ticket, agent, mode, since | ids, enum, time | no | mode: viewing, typing |
| Rating | ticket, score, comment, at | ids, enum, text, time | no | score: good, bad |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| AGT-1 | Views are saved ticket lists (for example "my open tickets", "unassigned urgent") with counts updated live. | given view unassigned, when a ticket is assigned, then the count drops by 1 |
| AGT-2 | A macro applies its field changes and inserts its comment with placeholders filled (`{{requester.first_name}}`), which the agent can edit before sending. | given "Hi {{requester.first_name}}", when applied for Ana Silva, then the comment starts "Hi Ana" |
| AGT-3 | Agents see who else is viewing or typing on a ticket; sending a reply after someone else replied since the page loaded asks for confirmation. | given Ben replied while Ana was typing, when Ana sends, then she is asked to confirm |
| AGT-4 | Customers see their tickets and their organization's (if allowed) in a portal, add comments and attachments, and solve their own tickets. | given Ana's 3 tickets, when she opens the portal, then 3 are listed |
| AGT-5 | When a ticket is solved, the requester gets one email asking to rate it good or bad with an optional comment; the rating shows on the ticket and in reports. | given a bad rating with a comment, when submitted, then the ticket shows it |
| AGT-6 | Agent roles limit what agents can see (all tickets, group tickets, assigned only) and do (delete, merge, edit macros). | given group-only access, when Ben searches a ticket of another group, then it isn't found |
| AGT-7 | Search covers ticket subjects, comments, requesters and fields with operators (`status:open`, `tag:refund`, `requester:a@x.co`). | given status:open tag:refund, when searched, then only those tickets show |

## Examples

- "Hi {{requester.first_name}}" → "Hi Ana"
- reply after someone else → confirm
- solved → one rating email
- group-only agent → other groups hidden
