# Boards

**Status:** Draft · **Prefix:** BRD

## Purpose

Boards and their lists, who can see and change them, and copying them.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Board | id, team, name, background, visibility | ids, text, color or image, enum | yes | name 1–100; visibility: private, team, public |
| Board | archived, is_template | bool | yes | false |
| BoardMember | board, user, role | ids, enum | yes | role: observer, member, admin |
| List | id, board, name, position, archived | ids, text, fractional index, bool | yes | name 1–100; ≤ 500 open lists per board |
| List | wip_limit | int | no | 1–100 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BRD-1 | The creator becomes board admin; private boards are seen by board members only, team boards by every team member, public boards by anyone with the link (read only). | given a private board, when a team member who isn't a board member opens it, then the error is `not_found` |
| BRD-2 | Observers read and comment; members also create, edit and move cards and lists; admins also change settings, members and visibility, and delete. | given an observer, when they move a card, then the error is `forbidden` |
| BRD-3 | On team boards, any team member can join themselves as a board member. | given a team board, when Ana clicks join, then she is a member |
| BRD-4 | Lists are ordered left to right by position; dragging a list between two others gives it a position between theirs without touching other lists. | given lists A, B, C, when C is dragged between A and B, then the order is A, C, B and A and B keep their positions |
| BRD-5 | A list over its WIP limit is highlighted; cards can still be added. | given wip_limit 3 and 4 cards, when the board loads, then the list shows as over its limit |
| BRD-6 | Archiving a list hides it with its cards; restoring brings it back at its old position. Lists can be moved to another board the user can edit, cards included. | given list Done archived, when restored, then it is back between its old neighbours |
| BRD-7 | Archived boards are read only and listed apart; only admins delete a board, and only once it is archived. | given an open board, when an admin deletes it, then the error is `archive_first` |
| BRD-8 | Copying a board copies lists, labels and optionally cards (without comments and activity); a template board is copied the same way from a template gallery. | given a template with 3 lists, when used, then a new board with 3 lists and no members but the user is created |
| BRD-9 | Starred boards show first on the user's home, followed by recently viewed boards (last 10). | given 2 starred boards, when home loads, then they are listed first |

## Examples

- C dragged between A and B → A, C, B
- private board, non-member → `not_found`
- 4 cards, WIP 3 → highlighted
- delete open board → `archive_first`
