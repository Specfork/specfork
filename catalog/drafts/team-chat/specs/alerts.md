# Alerts

**Status:** Draft · **Prefix:** ALRT

## Purpose

What notifies each person, quiet hours, and how other tools post and listen.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| UserSettings | dnd_schedule | {days, start, end} | no | in the user's time zone |
| UserSettings | dnd_until | time | no | manual snooze |
| UserSettings | keywords | list of text | no | ≤ 20, each 2–50 chars |
| IncomingHook | id, channel, name, token, created_by | ids, text | yes | token ≥ 128 random bits |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ALRT-1 | Per channel level: `all` notifies every new top-level message, `mentions` only mentions and keywords, `nothing` none; DMs and group DMs default to `all`. | given level mentions, when a message without my name arrives, then I get no notification |
| ALRT-2 | A keyword in a message notifies like a mention (case-insensitive, whole word). | given keyword "deploy", when someone posts "Deploy done", then I get a mention notification |
| ALRT-3 | Notifications go through `@specfork/notifications` with types `mention`, `dm`, `channel_message`, `keyword`; the subject is the channel, so several messages update one notification. | given 3 DMs from Ben, when I open my inbox, then one `dm` notification shows count 3 |
| ALRT-4 | During do-not-disturb (schedule or `dnd_until`), no email or push is sent; in-app counts still update; on ending, nothing is replayed. | given DND until 18:00 and a DM at 17:00, when it arrives, then no email is sent |
| ALRT-5 | A DM sender may "notify anyway" during the recipient's DND, at most once per hour per pair. | given Ana in DND, when Ben chooses notify anyway twice in 10 minutes, then the second is refused `rate_limited` |
| ALRT-6 | An incoming webhook accepts POST `{"text": …}` (≤ 40,000 chars) at `/hooks/<token>` and posts it to its channel as the hook's name; invalid JSON or missing text → 400. | given a POST without text, when it arrives, then the response is 400 and nothing is posted |
| ALRT-7 | Incoming webhooks are created by channel members and stop working when their channel is archived or their creator leaves the team. | given a hook whose creator left, when it is called, then the response is 404 |
| ALRT-8 | Outgoing events go through `@specfork/webhooks` with names `message.created`, `message.updated`, `message.deleted`, `reaction.added`, `channel.created`, `channel.archived`, `member.joined`, filterable by `channel_ids`; private channel events go only to subscriptions created by a member. | given a subscription for message.created filtered to channel c, when a message is posted in d, then nothing is sent |

## Examples

- level mentions, plain message → no notification
- keyword "deploy", "Deploy done" → mention notification
- 3 DMs from Ben → 1 notification count 3
- POST {} to hook → 400
