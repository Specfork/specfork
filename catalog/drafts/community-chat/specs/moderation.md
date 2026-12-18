# Moderation

**Status:** Draft · **Prefix:** MOD

## Purpose

Keep a community safe and record every moderation action, with bots to help.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Sanction | server, user, kind, reason, by, until | ids, enum, text, id, time | yes | kind: timeout, kick, ban; timeout ≤ 28 days |
| AutoModRule | server, trigger, action, exempt_roles, exempt_channels | ids, json, enum, ids, ids | no | trigger: keywords, regex, mention_spam (N mentions), link_spam, invites; action: block, alert, timeout |
| Verification | server, level | ids, enum | yes | none, verified_email, account_age_5_min, member_10_min, verified_phone |
| AuditEntry | server, actor, action, target, changes, reason, at | ids, enum, id, json, text, time | yes | kept 90 days |
| Bot | id, owner, name, token, scopes, commands | ids, text, secret, list, list | no | a special account added by invite with scopes |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MOD-1 | Timeout stops a member from sending, reacting and speaking until it ends; kick removes them (they can rejoin by invite); ban removes them and blocks rejoining, optionally deleting their last 7 days of messages. | given Ben banned, when he uses an invite, then the error is `banned` |
| MOD-2 | Auto moderation blocks or flags messages matching its rules before they are shown, and alerts a chosen channel. | given keyword "spamword" with block, when posted, then the message isn't shown and the author is told |
| MOD-3 | Verification level limits who can send messages: for example accounts with a verified email or members for 10 minutes. | given member_10_min, when a member of 2 minutes posts, then it is refused |
| MOD-4 | Every moderation and settings change is in the audit log with actor, target, changes and reason. | given a role edited, when the log loads, then it shows who changed which permissions |
| MOD-5 | Members report a message to the server's moderators, who see a queue with the message and context. | given Ana reports a message, when moderators open the queue, then it is there with 5 messages of context |
| MOD-6 | Bots join a server by an invite listing requested permissions, which a manager approves; they act through an API with their token and appear marked as bots. | given a bot invite asking for manage_messages, when approved, then the bot has that permission |
| MOD-7 | Slash commands registered by bots show with descriptions and typed options when a member types `/`; the bot receives the command and answers within 3 s or shows "thinking". | given /roll registered, when typed, then its options are offered |
| MOD-8 | Server events (member joined, message created, reaction added) go to bots and to outgoing webhooks; incoming webhooks post messages into a channel. | given an incoming webhook, when it is called, then a message appears with the webhook's name |

## Examples

- banned Ben uses invite → `banned`
- blocked keyword → not shown, author told
- 2-minute member with 10-minute rule → refused
- /roll → options offered
