# Cards

**Status:** Draft · **Prefix:** CARD

## Purpose

The unit of work on a board: what it is, who does it, when it's due and what was said about it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Card | id, list, number, title, description, position | ids, int, text, text, fractional index | yes | title 1–500; description ≤ 16,384 (Markdown); number unique per board |
| Card | start_date, due_date, due_complete, archived | date or time, bool | no | start ≤ due |
| Card | cover | color or attachment | no | — |
| Label | id, board, name, color | ids, text, enum | yes | 10 colors; name may be empty; ≤ 100 per board |
| CardMember | card, user | ids | no | must be board members |
| Checklist | id, card, name, items {text, done, assignee, due} | ids, text, list | no | ≤ 20 per card; ≤ 200 items each |
| Attachment | id, card, name, url or file, size | ids, text, text, int | no | file ≤ 250 MB |
| Comment | id, card, author, text, edited_at | ids, text, time | yes | ≤ 16,384 chars |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CARD-1 | A card is added at the bottom of a list by default or at the top on request; Enter keeps adding cards. | given a list with 2 cards, when one is added, then it is third |
| CARD-2 | Dragging a card within or between lists, or to a list on another board, changes only its list and position; on another board, labels with the same name and color are kept and others dropped. | given a card with label red "Bug" moved to a board without it, when moved, then the card has no labels |
| CARD-3 | Each card has a short link `/c/<board>/<number>` that keeps working after moves on the same board. | given card #42 moved to another list, when /c/b1/42 opens, then the card opens |
| CARD-4 | Due dates show as due soon (within 24 h), overdue (past and not complete) or complete; members are reminded at a chosen time before (none, at due, 5 min to 2 days). | given due in 3 hours and not complete, when the board loads, then the card shows due soon |
| CARD-5 | Checklists show progress as done/total on the card front; checklist items can be converted to cards in the same list. | given 2 of 5 items done, when the board loads, then the card shows 2/5 |
| CARD-6 | Attachments are files or links; image attachments can be the card cover; links to other cards show the target's title and list. | given an image attached, when set as cover, then the card front shows the image |
| CARD-7 | Comments support Markdown and `@name` mentions; only the author edits a comment, the author or a board admin deletes it. | given Ben's comment, when Ana (member, not admin) deletes it, then the error is `forbidden` |
| CARD-8 | Archived cards leave the board view and can be found in the archive, restored to their list, or deleted by admins. | given an archived card, when restored, then it is back in its list at its old position |
| CARD-9 | Copying a card copies chosen parts (checklists, labels, attachments, members, comments) to a chosen list and position. | given copy with checklists only, when copied, then the copy has the checklists and no members |
| CARD-10 | An email address per list turns incoming mail into a card: subject is the title, body the description, attachments attached. | given an email to the list address, when received, then a card titled with the subject is added |

## Examples

- card #42 moved, /c/b1/42 → opens
- 2 of 5 items done → "2/5"
- due in 3 h → due soon
- red "Bug" to a board without it → no labels
