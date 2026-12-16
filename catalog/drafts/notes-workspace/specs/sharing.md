# Sharing

**Status:** Draft · **Prefix:** SHR

## Purpose

Who can see and change a page: workspace roles, per-page access, guests and public links.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| PageAccess | page | page id | yes | — |
| PageAccess | grantee | user id, or `workspace` | yes | unique per page |
| PageAccess | level | enum | yes | full, edit, comment, view, none |
| Guest | user, workspace | ids | yes | a user who is not a team member; ≤ 100 per workspace |
| PublicLink | page | page id | yes | one per page |
| PublicLink | enabled, allow_duplicate, expires_at | bool, bool, time | yes, yes, no | defaults false, false, none |
| PublicLink | token | text | yes | ≥ 128 random bits, URL-safe |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SHR-1 | Team roles from `@specfork/teams:TEAM-2` set the workspace default: owner and admin get `full` on every page, member gets `edit`, viewer gets `view`. | given a viewer, when they open a top-level page with no PageAccess rows, then they can read but not edit |
| SHR-2 | A page inherits its parent's access unless it has its own PageAccess rows; a row for a grantee replaces the inherited level for that grantee on this page and its descendants. | given page A edit for workspace and child B with workspace `view`, when a member opens B, then they can only read B |
| SHR-3 | Levels: `full` can share and delete; `edit` changes content and properties; `comment` adds comments; `view` reads; `none` hides the page and its descendants. | given a user with `comment`, when they edit a block, then the error is `forbidden` |
| SHR-4 | Only users with `full` on a page change its PageAccess rows, and they can't grant a level above their own. | given a user with `edit`, when they share the page, then the error is `forbidden` |
| SHR-5 | Inviting an email that isn't a member adds a guest with access only to the shared page and its descendants; guests never see the page tree, quick find or other pages. | given guest G invited to page A, when G searches the workspace, then only A and its descendants can be found |
| SHR-6 | A public link, when enabled, lets anyone with the URL read the page and its descendants without signing in; comments, history and member names other than authors are hidden. | given an enabled link, when an anonymous visitor opens it, then the page renders read-only and no comments are shown |
| SHR-7 | Public pages send a `noindex` directive to search engines; disabling the link or passing `expires_at` makes the URL return "not found". | given a link that expired yesterday, when it is opened, then the response is not found |
| SHR-8 | With `allow_duplicate` on, a signed-in visitor can copy the public page into a workspace where they can create pages, per [PAGE-5](pages.md). | given allow_duplicate on, when a signed-in visitor duplicates it into workspace W, then W has the copy |
| SHR-9 | Removing a member or guest ends their access at once, including open sessions and favorites. | given guest G viewing page A, when G is removed, then G's next request for A is refused |
| SHR-10 | Team permission rows (`@specfork/teams:TEAM-10`): create top-level page member+, manage guests admin+, empty trash admin+, export the whole workspace admin+. | given a member, when they empty the trash, then the error is `forbidden` |

## Examples

- member, page A (no rows) → edit
- A: workspace edit; B under A: workspace view → member on B: view
- user with comment edits a block → `forbidden`
- public link expires yesterday → not found
