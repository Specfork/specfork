# Activity

**Status:** Draft · **Prefix:** ACT

## Purpose

Keep everyone aware of changes, and find cards fast.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Activity | id, board, card, actor, kind, data, at | ids, enum, json, time | yes | kept as long as the board |
| Watch | user, target | ids | no | target: board, list or card |
| Filter | text, members, labels, due, lists | text, ids, ids, enum, ids | no | due: none, overdue, next_day, next_week, complete |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ACT-1 | Every change to a card or list is recorded with actor and time, shown newest first on the board and, for its card, on the card. | given a card moved from To do to Doing, when the card opens, then the feed shows "moved from To do to Doing" by the actor |
| ACT-2 | Card members and watchers of the card, its list or the board are notified of comments, moves, due dates and checklist changes; the actor isn't (`@specfork/notifications:NTFY-3`). | given Ana watching a card, when Ben comments, then Ana is notified and Ben isn't |
| ACT-3 | Being added to a card or mentioned notifies the person even if they don't watch it. | given Ben not watching, when Ana adds him to a card, then Ben is notified |
| ACT-4 | Board filters combine with and between kinds and or within a kind; cards that don't match are hidden, and the filter can be kept as a link. | given filter label Bug or Urgent and member Ana, when applied, then only Ana's cards with Bug or Urgent show |
| ACT-5 | Search finds cards the user can see across boards by title, description, comments and checklist items, with operators `board:`, `list:`, `label:`, `member:`, `due:`, `is:archived`. | given "invoice label:Bug", when searched, then cards with "invoice" and label Bug are listed |
| ACT-6 | A board can be exported as JSON with lists, cards, labels, checklists, comments and activity, and as CSV of cards. | given a board with 2 lists and 5 cards, when exported as CSV, then the file has 5 rows |
| ACT-7 | When a member leaves, their comments and past activity stay on the board under their name. | given Ana removed from the team, when the feed loads, then her past actions still show "Ana" |

## Examples

- Ben comments on a card Ana watches → Ana notified
- label Bug or Urgent + member Ana → Ana's cards with either label
- "invoice label:Bug" → matching cards
- 5 cards → CSV of 5 rows
