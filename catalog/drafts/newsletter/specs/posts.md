# Posts

**Status:** Draft · **Prefix:** POST

## Purpose

Write a post and publish it to the inbox and the web in one step.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Publication | id, team, name, slug, description, logo, custom_domain | ids, text, text, text, image, hostname | yes | slug `[a-z0-9-]{3,40}` |
| Post | id, publication, title, subtitle, body, slug, author_ids | ids, text, text, rich text, text, ids | yes | title ≤ 280; body ≤ 500,000 chars |
| Post | status, audience, send_email, publish_at, published_at | enum, enum, bool, time, time | yes | status: draft, scheduled, published; audience: everyone, subscribers, paid |
| Post | paywall_after | block index | no | for paid posts: free part shown before it |
| Comment | id, post, author, parent, text, at | ids, text, time | no | ≤ 10,000 chars; replies one level deep |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| POST-1 | The editor writes rich text with headings, images, embeds, buttons and a subscribe button; drafts autosave every 5 s and keep revisions. | given typing stops, when 5 s pass, then the draft is saved |
| POST-2 | Publishing puts the post on the website at `/p/<slug>` and, with send_email on, emails it to its audience at the same time. | given audience everyone, when published, then the web page is live and every active subscriber is emailed |
| POST-3 | A scheduled post publishes at its time; editing it before then changes what goes out. | given a post scheduled for 09:00, when 09:00 comes, then it is published and sent |
| POST-4 | Before publishing, a test email can be sent to chosen addresses; it is marked "test" and not counted in stats. | given a test to the author, when sent, then the author gets it with "[Test]" in the subject |
| POST-5 | Audience `subscribers` shows the full post on the web only to signed-in subscribers; `paid` shows the part before `paywall_after` to others with a prompt to upgrade. | given a paid post and a free subscriber, when they open it, then the part before the paywall and an upgrade prompt show |
| POST-6 | Editing a published post updates the web page only; already sent emails don't change. | given a typo fixed after sending, when the page loads, then it is fixed and no new email is sent |
| POST-7 | The website lists posts newest first with an archive by month, search and RSS of public posts (paid posts as excerpts). | given a paid post, when the RSS loads, then it holds only the excerpt |
| POST-8 | Comments can be on or off per post, limited to subscribers or paid members; authors can delete any comment on their posts and block a commenter. | given comments limited to paid, when a free subscriber comments, then the error is `paid_only` |
| POST-9 | Each post has social preview data (title, description, image) for link sharing, editable per post. | given a custom preview image, when the link is shared, then that image is used |

## Examples

- publish to everyone → web page + email to all
- paid post for a free subscriber → free part + upgrade prompt
- typo fixed after sending → page updated, no new email
- paid post in RSS → excerpt only
