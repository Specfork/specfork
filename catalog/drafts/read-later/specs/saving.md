# Saving

**Status:** Draft · **Prefix:** SAVE

## Purpose

Save any article in one step and turn it into clean, readable text.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Item | id, user, url, canonical_url, title, author, site, published_at, saved_at, status | ids, url, url, text, text, text, date, time, enum | yes | status: unread, archived |
| Content | item, html, text, word_count, images, lead_image, language, extracted_at, failed | ids, text, text, int, list, url, text, time, bool | yes | ≤ 5 MB; images stored with the item |
| SaveAddress | user, email | ids, email | yes | personal address for saving by email |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SAVE-1 | A browser button, the phone share sheet, a bookmarklet, and the API save the current URL with optional tags. | given the share sheet on a phone, when "save" is picked, then the item appears in the list |
| SAVE-2 | Saving the same canonical URL again moves the existing item to the top and marks it unread instead of making a copy. | given an archived item, when its URL is saved again, then it is unread and first |
| SAVE-3 | Extraction keeps the main text, headings, lists, quotes, tables, code and inline images, and drops navigation, ads, comments and scripts. | given an article page with a sidebar, when extracted, then the sidebar text isn't in the content |
| SAVE-4 | Pages split over several pages ("next page" links) are joined into one article. | given a 3-page article, when saved, then the content holds all 3 parts |
| SAVE-5 | When extraction fails or the page needs a sign-in, the item keeps the URL and title and opens the original page instead, marked "web view". | given a page behind a paywall, when saved, then it opens in web view |
| SAVE-6 | When saving from the browser, the page as the user sees it is sent along, so articles they can read signed in are saved in full. | given a signed-in article, when saved from the browser button, then the full text is saved |
| SAVE-7 | Emails sent to the personal address save the links in them, or the email itself as an article when it is a newsletter. | given a newsletter emailed in, when received, then it is saved as an article |
| SAVE-8 | Reading time shows as word count ÷ 230 words per minute, rounded up. | given 1,000 words, when listed, then it shows 5 min |

## Examples

- saved again → existing item unread and first
- 3-page article → one item
- paywalled page → web view
- 1,000 words → 5 min
