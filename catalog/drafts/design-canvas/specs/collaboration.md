# Collaboration

**Status:** Draft · **Prefix:** COL

## Purpose

Edit together live, see each other, comment on the canvas, and share files.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Presence | file, user, page, cursor, selection, viewport | ids, point, list, rect | no | sent ≤ 20 times per second |
| Comment | id, file, author, anchor, text, resolved | ids, {layer, offset} or point, text, bool | yes | text ≤ 5,000 chars |
| Reply | comment, author, text | ids, text | yes | — |
| FileAccess | file, principal, role | ids, enum | yes | principal: user, team, link; role: can_view, can_edit |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| COL-1 | Edits from every editor merge live per property: two people changing different properties of a layer both win; the same property ends with the last change the server received. | given Ana changes fill and Ben changes width of one layer, when both sync, then both changes are kept |
| COL-2 | Edits made offline are kept locally and sent on reconnect, merged the same way. | given Ana edits offline for 5 minutes, when she reconnects, then her edits appear for others |
| COL-3 | Others' cursors and selections show with their names and colors; clicking a person's avatar follows their viewport until the user moves. | given Ana follows Ben, when Ben pans, then Ana's view pans with him |
| COL-4 | Comments pin to a layer (and move with it) or to a point; mentions with `@name` notify that person. | given a comment pinned to a frame, when the frame moves, then the pin moves with it |
| COL-5 | Resolving a comment hides it from the canvas and keeps it in the comments list under "resolved". | given a resolved comment, when "show resolved" is off, then its pin isn't drawn |
| COL-6 | Access: team members get the project's role; a file can be shared with people by email or with a link set to off, view or edit, which can require sign-in. | given link access view and sign-in off, when an anonymous visitor opens it, then they can view but not edit |
| COL-7 | Viewers can comment and inspect (sizes, colors, spacing, export assets) but not change layers. | given a viewer, when they move a layer, then nothing changes and a "view only" notice shows |
| COL-8 | The comment author and people in the thread are notified of replies; the actor isn't (`@specfork/notifications:NTFY-3`). | given Ana's comment, when Ben replies, then Ana is notified and Ben isn't |

## Examples

- Ana fill + Ben width → both kept
- Ana follows Ben → Ana's view pans with Ben
- link view, no sign-in → anonymous can view only
- reply by Ben to Ana's comment → Ana notified
