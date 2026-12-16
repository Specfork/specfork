# Collaboration

**Status:** Draft · **Prefix:** COL

## Purpose

Working on a board together: live edits, cursors, comments, voting, a shared timer and history.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Cursor | board, user, x, y, colour | ids, decimals, colour | yes | not stored; dropped 30 s after last move |
| Comment | id, board, author, text | ids, text | yes | text 1–5,000 |
| Comment | anchor | {object} or {x, y} | yes | — |
| Comment | thread, resolved | id, bool | no | — |
| VoteSession | id, board, scope, votes_per_person, ends_at, anonymous | ids, enum, int, time, bool | yes | scope: board or frame; 1–99 votes |
| Vote | session, user, object | ids | yes | stickies only |
| Timer | board, ends_at, paused_remaining_s | id, time, int | no | one per board |
| Version | id, board, at, snapshot | ids, time, json | yes | kept 90 days |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| COL-1 | Changes by anyone reach everyone with the board open within 1 s; concurrent changes to the same object merge per property, the later write winning for each property. | given Ana changes a sticky's colour and Ben its text at once, when both apply, then it has Ana's colour and Ben's text |
| COL-2 | Each person's cursor shows with their name in a colour fixed for the session; cursors of viewers show only if they chose to. | given Ben moves his cursor, when Ana watches, then she sees "Ben" moving within 1 s |
| COL-3 | "Follow" makes my view track another person's viewport until I move myself. | given I follow Ana, when Ana pans, then my view pans the same way |
| COL-4 | Comments pin to an object (moving with it) or a point; replies form a thread; mentions notify (`@specfork/notifications`, type `board_mention`). | given a comment on sticky S, when S moves, then the comment pin moves with it |
| COL-5 | Resolving a thread hides its pin; resolved threads are listed apart and can be reopened. | given an open thread, when resolved, then its pin is hidden and it is listed under resolved |
| COL-6 | An editor starts a voting session; each participant places up to `votes_per_person` votes on stickies in scope, several on one sticky allowed; results show only after it ends unless the owner reveals them early. | given 3 votes per person, when Ana places a 4th, then the error is `no_votes_left` |
| COL-7 | Ending a vote lists stickies by vote count, highest first; with `anonymous` off, voters are shown. | given stickies with 5, 2 and 7 votes, when the vote ends, then the order is 7, 5, 2 |
| COL-8 | An editor sets a shared timer (1 minute to 2 hours) that counts down for everyone, can be paused and plays a sound at zero. | given a 5-minute timer started at 10:00, when it is 10:05, then everyone's timer shows 0 and rings |
| COL-9 | A version is saved after 5 minutes without changes following an edit; restoring a version replaces the board's objects and saves the replaced state first. | given v1 and v2, when I restore v1, then the board equals v1 and v3 holds the replaced state |

## Examples

- Ana colour + Ben text on one sticky at once → both kept
- 3 votes per person, 4th vote → `no_votes_left`
- votes 5, 2, 7 → results 7, 5, 2
- restore v1 → board = v1, v3 = previous state
