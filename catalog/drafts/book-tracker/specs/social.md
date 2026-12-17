# Social

**Status:** Draft · **Prefix:** SOC

## Purpose

Share reading with friends, find good books through them, and keep privacy in the reader's hands.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Follow | follower, followee, status | ids, enum | yes | status: active, pending (for private profiles) |
| Profile | user, name, bio, visibility | ids, text, text, enum | yes | visibility: public, followers, private |
| Activity | user, kind, book, at | ids, enum, id, time | yes | kind: started, finished, rated, reviewed, shelved |
| List | id, owner, title, books, public | ids, text, list, bool | no | ranked list |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SOC-1 | Following a public profile is immediate; following a private one sends a request the owner accepts. | given a private profile, when Ana follows, then the request is pending |
| SOC-2 | The feed shows followees' activity newest first; reviews show with their rating. | given Ben finished a book, when Ana's feed loads, then it shows Ben finished it |
| SOC-3 | Profile visibility decides who sees shelves, reviews and activity; private profiles show nothing but the name to non-followers. | given visibility followers, when a stranger views, then shelves are hidden |
| SOC-4 | Each book page shows its average rating and reviews, with friends' ratings first. | given Ben rated it 4, when Ana opens the book, then Ben's rating shows first |
| SOC-5 | Lists are ranked collections of books others can browse and copy books from. | given a public list, when viewed, then its books show in order |
| SOC-6 | Users can block others, which removes follows both ways and hides their reviews. | given Ana blocks Ben, when done, then neither follows the other |

## Examples

- private profile → follow pending
- Ben finished → in Ana's feed
- stranger on followers-only profile → shelves hidden
- block → follows removed
