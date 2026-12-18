# Channels

**Status:** Draft · **Prefix:** CHN

## Purpose

Where conversations happen: channels anyone can join, private ones, and direct messages.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Channel | id, team, kind | ids, enum | yes | public, private, dm, group_dm |
| Channel | name | text | public, private | `[a-z0-9_-]`, 1–80, unique per team |
| Channel | topic, purpose | text | no | ≤ 250 each |
| Channel | created_by, archived_at | user, time | created_by yes | — |
| Channel | is_default | bool | yes | default false |
| ChannelMember | channel, user, role, last_read | ids, enum, message id | yes | role: member, channel_admin |
| ChannelMember | level | enum | yes | all, mentions (default), nothing — see [ALRT](alerts.md) |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHN-1 | Every new team gets a public default channel `general`; new team members join all default channels automatically. | given a team with default channels general and news, when Ana joins the team, then she is a member of both |
| CHN-2 | Any member (not viewer) creates public or private channels and becomes their channel admin; names are lower-cased and spaces become `-`. | given name "Sales Team", when I create the channel, then its name is "sales-team" |
| CHN-3 | Public channels are listed to all team members, who may join and leave freely; private channels are visible only to their members and joined only by invitation from a member. | given private channel p, when a non-member lists channels, then p is absent |
| CHN-4 | Nobody can leave or archive the team's last default channel. | given general is the only default channel, when I leave it, then the error is `cannot_leave_default` |
| CHN-5 | A direct message is one channel per pair of users and a group message one per exact set of 3–9 users; opening it again finds the existing channel. | given an existing DM between Ana and Ben, when Ben opens a DM with Ana, then the same channel is returned |
| CHN-6 | Archiving makes a channel read-only and hides it from the sidebar; members keep reading and searching it; channel admins or team admins unarchive it. | given an archived channel, when a member posts, then the error is `archived` |
| CHN-7 | Renaming keeps all messages and links; a name in use is refused with `name_taken`. | given channels a and b, when I rename b to a, then the error is `name_taken` |
| CHN-8 | Converting public to private is allowed for team admins; private never becomes public. | given a private channel, when an admin makes it public, then the error is `forbidden` |
| CHN-9 | Team permission rows (`@specfork/teams:TEAM-10`): create channels member+, archive any channel admin+, set default channels admin+, delete channel owner+. | given a member, when they set a default channel, then the error is `forbidden` |
| CHN-10 | Deleting a channel deletes its messages and files at once and can't be undone. | given a channel with 100 messages, when an owner deletes it, then searching finds none of them |

## Examples

- "Sales Team" → channel "sales-team"
- private p, non-member lists → p absent
- DM Ana–Ben exists, Ben opens DM with Ana → same channel
- post in archived channel → `archived`
