# Spaces

**Status:** Draft · **Prefix:** SPC

## Purpose

Give conversations a home by topic and keep the best ones easy to find.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Community | id, owner, name, slug, logo, about, access | ids, text, text, image, text, enum | yes | access: open, request, invite, paid |
| Space | id, community, name, kind, visibility, who_can_post, position | ids, text, enum, enum, enum, index | yes | kind: discussion, announcements, events, resources; visibility: all members, chosen groups |
| Post | id, space, author, title, body, media, pinned, closed, created_at | ids, text, rich text, list, bool, bool, time | yes | body ≤ 50,000 chars |
| Comment | post, author, body, parent | ids, id, rich text, id | yes | threads 2 levels deep |
| Reaction | target, user, emoji | ids, text | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SPC-1 | The home feed shows new posts from all spaces the member can see, with pinned posts first and a switch between newest and most active. | given a pinned post, when the feed loads, then it is first |
| SPC-2 | Announcement spaces allow only hosts and moderators to post; members comment. | given a member, when they post in Announcements, then the error is `forbidden` |
| SPC-3 | Spaces limited to groups are invisible to others, including in search. | given a space for group VIP, when a non-VIP searches its posts, then none are found |
| SPC-4 | `@name` mentions and replies notify people; members follow posts to get notified of new comments. | given Ana follows a post, when Ben comments, then Ana is notified |
| SPC-5 | Closing a post stops new comments; authors edit their posts and comments, and moderators delete any. | given a closed post, when a member comments, then it is refused |
| SPC-6 | Search covers posts and comments the member can see, filterable by space and author. | given a word in a comment, when searched, then its post is listed |
| SPC-7 | Members get a digest email of popular posts, daily or weekly as they choose. | given a weekly digest, when the week ends, then the member gets the top posts |

## Examples

- pinned → first
- member posts in Announcements → `forbidden`
- VIP space → invisible to others
- followed post + comment → notified
