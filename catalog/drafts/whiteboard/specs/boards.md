# Boards

**Status:** Draft · **Prefix:** BRD

## Purpose

Boards in a team: who can open them, starting from templates, deleting and exporting.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Board | id, team, owner, title | ids, text | yes | title 1–120 chars |
| Board | team_access | enum | yes | none, view, comment, edit; default edit |
| Board | link_access | enum | yes | none (default), view, comment, edit |
| Board | link_token | text | yes | ≥ 128 random bits; changes when reset |
| Board | is_template | bool | yes | default false |
| Board | trashed_at | time | no | — |
| BoardMember | board, user, role | ids, enum | yes | viewer, commenter, editor, owner |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BRD-1 | A user's access is the highest of: their BoardMember role, the board's `team_access` if they are a team member, and `link_access` if they opened the link; the owner always has full rights. | given team_access view and Ana invited as editor, when Ana opens the board, then she can edit |
| BRD-2 | Roles allow: viewer reads; commenter also comments and votes; editor also changes objects; owner also shares, renames, deletes and transfers ownership. | given a commenter, when they move a sticky note, then the error is `forbidden` |
| BRD-3 | A link with `edit` or `comment` access needs the visitor to sign in; `view` links work anonymously. | given link_access comment, when an anonymous visitor comments, then they are asked to sign in |
| BRD-4 | Resetting the link creates a new token; the old URL then returns "not found". | given a shared link, when the owner resets it, then the old URL is not found |
| BRD-5 | Creating a board from a template copies all its objects at the same positions, but not comments, votes or history. | given a template with 20 objects and 3 comments, when I create a board from it, then the board has 20 objects and no comments |
| BRD-6 | Team admins mark boards as templates; team templates appear in every member's template picker. | given a member, when they mark a board as template, then the error is `forbidden` |
| BRD-7 | Deleting a board moves it to the trash for 30 days; the owner or a team admin restores it; after 30 days it is deleted for good. | given a board trashed 30 days ago, when the daily cleanup runs, then it no longer exists |
| BRD-8 | Export renders the whole board or one frame as PNG (scale 1×–4×), SVG or PDF (one page per frame, in frame order); empty boards export a 1×1 transparent PNG. | given 3 frames, when exported as PDF, then the PDF has 3 pages in frame order |
| BRD-9 | Boards list by last opened by me, newest first, with search by title. | given boards "Retro" and "Roadmap", when I search "ret", then only "Retro" is listed |

## Examples

- team view + member editor → edit
- commenter moves note → `forbidden`
- template 20 objects, 3 comments → new board 20 objects, 0 comments
- 3 frames → PDF of 3 pages
