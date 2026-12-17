# Saving

**Status:** Draft · **Prefix:** SAVE

## Purpose

Save a link in one step with everything needed to find and read it later.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Bookmark | id, user, url, title, description, note, cover, collection, tags, created_at, favourite | ids, url, text, text, text, image, id, list, time, bool | yes | note ≤ 10,000 chars |
| Archive | bookmark, html, screenshot, text, captured_at, status | ids, file, image, text, time, enum | no | status: pending, done, failed |
| Collection | id, user, name, parent, icon, position, shared | ids, text, id, text, index, enum | yes | nested 5 levels; shared: private, collaborators, public |
| Collaborator | collection, user, role | ids, enum | no | role: viewer, editor |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SAVE-1 | Browser extensions, a bookmarklet, the phone share sheet and the API save the current page with title, description and preview image read from the page. | given a page with a share image, when saved, then the cover is that image |
| SAVE-2 | Saving a URL already saved opens the existing bookmark instead of making a duplicate. | given a saved URL, when saved again, then the existing bookmark opens |
| SAVE-3 | A copy of each page (HTML with images, a screenshot, and extracted text) is archived within 10 minutes of saving, and is viewable when the original is gone. | given an archived page whose site is down, when opened, then the archived copy shows |
| SAVE-4 | Tags are free text, suggested from earlier tags as the user types. | given earlier tag "recipes", when "rec" is typed, then "recipes" is suggested |
| SAVE-5 | Collections nest; moving a collection moves everything in it; bookmarks without a collection go to Unsorted. | given a bookmark saved without a collection, when listed, then it is in Unsorted |
| SAVE-6 | Collections can be shared with collaborators (view or edit) or published as a public page. | given a public collection, when its URL is opened signed out, then its bookmarks are listed |
| SAVE-7 | Highlights on archived copies are kept with the bookmark. | given text highlighted in the archive, when the bookmark opens, then the highlight is listed |

## Examples

- page with share image → that cover
- URL saved twice → existing opens
- site down → archived copy shows
- no collection → Unsorted
