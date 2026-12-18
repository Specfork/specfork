# Identity

**Status:** Draft · **Prefix:** IDN

## Purpose

Count people, not devices: tie anonymous and signed-in activity to one user.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Identity | project, distinct_id, user_id | ids, text, text | yes | many distinct ids → one user |
| Profile | project, user_id, properties, first_seen, last_seen | ids, text, map, time, time | yes | ≤ 2,000 properties |
| ProfileOp | kind, property, value | enum, text, value | yes | set, set_once, increment, append, unset |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| IDN-1 | Before sign-in a device sends a random anonymous id; calling identify with a user id links that anonymous id to the user, so earlier events count for the user. | given 3 anonymous events then identify "u1", when u1's activity loads, then all 3 events show |
| IDN-2 | The same user identified on several devices is one user; each device's anonymous history joins them. | given u1 on phone and laptop, when unique users are counted, then u1 counts once |
| IDN-3 | An anonymous id can be linked to only one user; a second identify with a different user on the same device starts a new anonymous id after reset. | given device linked to u1, when reset and u2 identifies, then u2's events don't merge into u1 |
| IDN-4 | Profile updates apply in order: `set` overwrites, `set_once` only sets if empty, `increment` adds, `append` adds to a list, `unset` removes. | given set_once plan = free then set_once plan = pro, when the profile loads, then plan is free |
| IDN-5 | Reports can filter and break down events by profile properties as they are now. | given profile plan = pro, when signups are broken down by plan, then the user counts under pro |
| IDN-6 | The user activity page shows one user's profile and events newest first. | given u1 with 50 events, when the page opens, then the latest 50 events are listed |
| IDN-7 | A deletion request for a user removes their profile and every event of all their ids within 30 days (`@specfork/privacy`). | given a deletion for u1, when done, then no event or profile for u1 is left |

## Examples

- 3 anonymous events + identify u1 → 3 events for u1
- u1 on phone and laptop → 1 user
- set_once free then pro → free
- deletion for u1 → nothing left
