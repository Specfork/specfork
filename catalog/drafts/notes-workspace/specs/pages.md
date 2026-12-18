# Pages

**Status:** Draft · **Prefix:** PAGE

## Purpose

Pages form a tree inside a workspace; they can be moved, copied, used as templates and trashed.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Page | id | opaque id | yes | unique |
| Page | workspace | team id | yes | — |
| Page | parent | page id or database id | no | null = top level of the workspace |
| Page | title | text | yes | 0–200 chars; empty shows as "Untitled" |
| Page | icon | emoji or image file id | no | — |
| Page | cover | image file id | no | — |
| Page | position | fractional index | yes | orders siblings |
| Page | is_template | bool | yes | default false |
| Page | created_by, created_at, updated_by, updated_at | user id, time | yes | — |
| Page | trashed_at | time | no | set when moved to trash |
| Favorite | user, page | ids | yes | unique pair; ≤ 200 per user |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PAGE-1 | A member with edit access creates a page at the top level or inside any page they can edit; the new page is placed last among its siblings. | given page A with children B and C, when I create D under A, then A's children are B, C, D |
| PAGE-2 | Pages nest without a depth limit other than 50 levels; creating or moving a page below level 50 is refused with `too_deep`. | given a chain of 50 nested pages, when I create a child of the deepest, then the error is `too_deep` |
| PAGE-3 | Moving a page changes its parent and position; moving a page into itself or one of its descendants is refused with `cycle`. | given A containing B, when I move A under B, then the error is `cycle` and nothing changes |
| PAGE-4 | Reordering among siblings keeps every other sibling's order. | given children B, C, D, when I move D before B, then the order is D, B, C |
| PAGE-5 | Duplicating a page copies its title (suffixed " (copy)"), icon, cover, blocks and sub-pages, places the copy right after the original, and never copies comments or history. | given page "Plan" with 2 sub-pages and 1 comment, when I duplicate it, then "Plan (copy)" has 2 sub-pages and 0 comments |
| PAGE-6 | A page marked `is_template` appears in the template picker of its workspace; creating from a template duplicates it per PAGE-5 with the template's title unchanged and `is_template` false. | given template "Meeting notes", when I create a page from it, then the new page is titled "Meeting notes" and is not a template |
| PAGE-7 | Deleting a page moves it and all its descendants to the trash: they leave the tree and search, keep their parent for restore, and links to them show "Deleted page". | given A containing B, when I delete A, then neither A nor B is listed and both are in the trash |
| PAGE-8 | Restoring from the trash puts the page back under its old parent; if that parent is gone or trashed, it goes to the top level. | given B trashed and its parent A deleted for good, when I restore B, then B is a top-level page |
| PAGE-9 | Pages stay in the trash 30 days, then are deleted for good with their blocks, files and history; an admin can empty the trash earlier. | given a page trashed 31 days ago, when the daily cleanup runs, then the page no longer exists |
| PAGE-10 | Each user can favorite pages they can read; favorites list in the order the user arranged them, and a page the user loses access to drops off. | given I favorited X and then lose access to X, when I open my favorites, then X is not listed |
| PAGE-11 | Every page has a stable URL by id; renaming or moving a page never changes it. | given page id p1 titled "A", when I rename it to "B", then the URL for p1 still opens it |
| PAGE-12 | Quick find searches titles and block text of pages the user can read, ranks title matches first, and returns at most 20 results. | given pages "Roadmap" and one whose text mentions roadmap, when I search "roadmap", then "Roadmap" is listed first |

## Examples

- tree A → [B, C]; create D under A → A's children [B, C, D]
- move A under B where B is A's child → error `cycle`
- duplicate "Plan" (2 sub-pages) → "Plan (copy)" right after "Plan", 2 sub-pages
- trash A (child B), delete A for good, restore B → B at top level
