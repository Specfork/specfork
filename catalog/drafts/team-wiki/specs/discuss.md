# Discussion

**Status:** Draft · **Prefix:** DISC

## Purpose

Talk about a page where it matters, and keep pages trustworthy.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Comment | id, page, author, anchor, text, parent, resolved | ids, text range or none, text, id, bool | yes | text ≤ 10,000 chars; anchor none = page comment |
| Reaction | target, user, emoji | ids, text | no | unique triple |
| Verification | page, owner, verified_at, interval_days | ids, id, time, int | no | interval 30–365 |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DISC-1 | Inline comments attach to selected text and stay attached as the text around them changes; if the text is deleted the comment moves to the page comments marked "text removed". | given an inline comment, when its text is deleted, then it shows as a page comment marked text removed |
| DISC-2 | Comments have replies; resolving an inline thread hides its highlight and keeps it under resolved. | given a resolved thread, when "show resolved" is on, then it is listed |
| DISC-3 | Viewers can comment unless the space turns comments off for viewers. | given comments off for viewers, when a viewer comments, then the error is `forbidden` |
| DISC-4 | `@name` in a comment or page notifies that person if they can see the page; otherwise the author is warned they can't. | given a mention of someone without access, when posting, then the author sees "Ben can't see this page" |
| DISC-5 | The page author and thread participants are notified of new comments and replies. | given Ana's page, when Ben comments, then Ana is notified |
| DISC-6 | A page can have an owner who confirms it is still correct; after the interval it shows "may be out of date" and the owner is reminded. | given interval 90 days and last check 100 days ago, when the page loads, then it shows may be out of date |
| DISC-7 | Reactions on pages and comments toggle per user and show counts. | given Ana reacted 👍, when she reacts 👍 again, then her reaction is removed |

## Examples

- commented text deleted → page comment, "text removed"
- mention without access → warning
- last check 100 days ago, interval 90 → may be out of date
- 👍 twice → removed
