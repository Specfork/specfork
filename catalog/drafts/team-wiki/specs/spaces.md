# Spaces

**Status:** Draft · **Prefix:** SPC

## Purpose

Group pages by department or project, arrange them in a tree, and control who sees them.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Space | id, team, key, name, description, home_page, visibility | ids, text, text, text, id, enum | yes | key `[A-Z0-9]{2,10}` unique; visibility: team, private |
| SpaceMember | space, principal, role | ids, user or group, enum | yes | role: viewer, editor, admin |
| Page | id, space, parent, title, position, status | ids, text, index, enum | yes | title 1–255, unique among siblings; status: draft, published, archived |
| PageRestriction | page, view, edit | ids, lists of principals | no | inherited by children |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SPC-1 | A team space is readable by every team member and editable by those with the editor role (members by default); a private space only by its members. | given a private space, when a non-member searches its pages, then none are found |
| SPC-2 | Space admins add people and groups as viewer, editor or admin; team admins can always manage any space. | given a viewer, when they edit a page, then the error is `forbidden` |
| SPC-3 | Pages form a tree under the space home page; dragging moves a page with its children; a page can be moved to another space the user can edit. | given page A with 3 children, when moved under B, then A and its children are under B |
| SPC-4 | A page restriction narrows who can view or edit that page and every page below it; it can never grant more than the space allows. | given a view restriction to Ana, when Ben (space editor) opens a child page, then the error is `not_found` |
| SPC-5 | Page URLs stay the same after moves and title changes (`/wiki/<space>/<page id>/<slug>`); old slugs redirect. | given a page renamed, when the old URL opens, then it redirects to the new one |
| SPC-6 | Archiving a page or space hides it from the tree and search by default and makes it read-only; restoring brings it back. | given an archived page, when searched without "include archived", then it isn't found |
| SPC-7 | Deleting puts pages in the space trash for 30 days; only space admins empty it. | given a deleted page with children, when restored within 30 days, then it returns with its children |
| SPC-8 | The space sidebar shows the page tree, collapsed to the current page's branch, with drafts visible only to their authors. | given Ana's unpublished draft, when Ben opens the tree, then he doesn't see it |

## Examples

- private space, non-member search → nothing
- restriction to Ana on a parent → Ben gets `not_found` on the child
- page renamed → old URL redirects
- deleted page restored → children return too
