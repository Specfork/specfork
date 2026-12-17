# Members

**Status:** Draft · **Prefix:** MEM

## Purpose

Let the right people in, help them find each other, and keep the place pleasant.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Member | community, user, role, groups, joined_at, points, level, bio, location, links | ids, enum, ids, time, int, int, text, text, list | yes | role: member, moderator, host, owner |
| JoinRequest | community, user, answers, status | ids, map, enum | no | — |
| Access | community, price, interval | ids, Money, enum | paid | via `@specfork/payments` recurring |
| Sanction | community, member, kind, until, reason | ids, enum, time, text | no | kind: mute, suspend, ban |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| MEM-1 | Open communities let anyone join; request communities ask set questions and wait for approval; invite communities need an invite link; paid ones need an active payment. | given a request community, when Ana applies, then she waits until approved |
| MEM-2 | Paid access lasts while the payment subscription grants access and ends when it ends, keeping the member's posts. | given a lapsed payment, when it ends, then the member loses access but posts stay |
| MEM-3 | Members earn 1 point for each like their posts and comments get; levels unlock at set point totals, and hosts can lock spaces or content to a level. | given level 3 at 20 points and a member with 21, when computed, then they are level 3 |
| MEM-4 | The directory lists members with name, bio and location, searchable; members can hide themselves from it. | given Ben hidden, when the directory is searched, then Ben isn't listed |
| MEM-5 | Leaderboards show the top members by points over 7 days, 30 days and all time. | given the 30-day board, when shown, then members are ordered by points in 30 days |
| MEM-6 | Moderators mute (can read but not post), suspend for a time, or ban members; reported posts go to a moderation queue. | given a muted member, when they post, then it is refused |
| MEM-7 | Members send direct messages to each other unless the host turns them off or the receiver blocks them. | given messages off, when Ana messages Ben, then it is refused |

## Examples

- request community → approval needed
- payment lapsed → access gone, posts kept
- 21 points, level 3 at 20 → level 3
- muted member posts → refused
