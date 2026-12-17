# Posts

**Status:** Draft · **Prefix:** POST

## Purpose

Let users say what they want, and show how many others want it too.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Board | id, team, name, slug, visibility, allow_posts | ids, text, text, enum, bool | yes | visibility: public, private (invited users or SSO domain) |
| Post | id, board, author, title, details, status, tags, owner, vote_count, created_at | ids, id, text, Markdown, id, list, id, int, time | yes | title ≤ 150; details ≤ 10,000 |
| Vote | post, user, on_behalf_by, priority | ids, id, id, enum | yes | one per user per post; priority: nice, important, critical |
| Comment | post, author, text, internal, parent | ids, id, text, bool, id | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| POST-1 | While typing a title, up to 5 similar existing posts are shown so the user can vote instead of posting a duplicate. | given "dark mode" typed and a post "Dark theme", when shown, then it is suggested |
| POST-2 | A user votes once per post and can remove their vote; the author votes on their own post automatically. | given Ana voted, when she votes again, then her vote is removed |
| POST-3 | Posts list by trending (votes in the last 14 days), top, new, and filter by status and tag. | given sort top, when listed, then the post with most votes is first |
| POST-4 | Comments are public; team members can add internal comments only the team sees. | given an internal comment, when a user views the post, then it isn't shown |
| POST-5 | Private boards are visible only to invited users or users signing in from allowed email domains. | given a private board for @acme.test, when a user from another domain opens it, then the error is `not_found` |
| POST-6 | Users sign in with an account or are signed in by the product through a signed token, so they vote without a new account. | given a valid signed token, when the board opens, then the user is signed in |
| POST-7 | Spam and abusive posts can be deleted by the team; authors can edit until the first vote by someone else. | given another user voted, when the author edits, then the error is `post_locked` |

## Examples

- "dark mode" → "Dark theme" suggested
- vote twice → removed
- internal comment → hidden from users
- edit after someone voted → `post_locked`
