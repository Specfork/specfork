# Posts

**Status:** Draft · **Prefix:** POST

## Purpose

Give members what they pay for, and show others enough to want to join.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Post | id, creator, title, body, media, files, access, tiers, preview, published_at, status | ids, text, rich text, list, list, enum, ids, text, time, enum | yes | access: public, members, tiers; status: draft, scheduled, published |
| Comment | post, author, text, parent | ids, id, text, id | no | members only |
| Like | post, user | ids | no | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| POST-1 | A post is public, for all paying members, or for chosen tiers; people without access see the title, preview and a button to join the cheapest tier that unlocks it. | given a post for tier Gold, when a Silver member opens it, then they see the preview and "join Gold" |
| POST-2 | Files and media in locked posts are served only to members with access, through links that expire after 1 hour. | given a copied media link, when opened 2 hours later, then it is refused |
| POST-3 | Publishing a post notifies members with access by email and in the app, unless the creator turns it off for that post. | given a post for all members, when published, then all members are notified |
| POST-4 | Posts can be scheduled and edited after publishing; edits don't notify again. | given a typo fixed, when saved, then no notification is sent |
| POST-5 | Members comment and like; creators delete comments and block members from commenting. | given a blocked member, when they comment, then the error is `forbidden` |
| POST-6 | The creator page lists posts newest first, filterable by tier and media type, with locked ones marked. | given 3 locked posts, when the page loads, then they show a lock |
| POST-7 | Podcasts and audio posts give each member a private feed URL that includes only episodes their tier unlocks. | given a Silver member's feed, when read, then Gold-only episodes are absent |

## Examples

- Silver opens a Gold post → preview + "join Gold"
- media link after 2 hours → refused
- typo fixed → no notification
- Silver's private feed → no Gold episodes
