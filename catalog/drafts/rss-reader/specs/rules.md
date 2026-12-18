# Rules

**Status:** Draft · **Prefix:** RULE

## Purpose

Cut the noise and catch the important things automatically.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Rule | id, user, scope, conditions, match, actions, enabled | ids, feeds or folder or all, list, enum, list, bool | yes | ≤ 200 per user; match: all, any |
| Condition | field, operator, value | enum, enum, text | yes | field: title, content, author, url, category; operator: contains, not_contains, matches regex |
| Action | kind, value | enum, text | yes | mark_read, star, tag, notify, hide |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RULE-1 | Rules run on each new entry in their scope as it is fetched; existing entries aren't changed unless the user applies the rule to them. | given a new rule, when created, then old entries keep their state |
| RULE-2 | `contains` ignores case and matches whole words; regex matches as written. | given title contains "AI", when an entry title is "Paint", then it doesn't match |
| RULE-3 | `hide` keeps the entry out of lists and unread counts, but it can be found with "show hidden". | given a hidden entry, when show hidden is on, then it appears |
| RULE-4 | `notify` sends a notification with the entry title for each match, grouped when several arrive at once. | given 3 matches in one fetch, when notified, then one grouped notification shows 3 titles |
| RULE-5 | Duplicates (same URL, or same title within 48 h in the same folder) are marked read automatically if the user turns it on. | given the same story from two feeds in one folder, when the second arrives, then it is marked read |
| RULE-6 | Each rule shows how many entries it matched in the last 30 days. | given 12 matches, when rules are listed, then the rule shows 12 |

## Examples

- "AI" vs "Paint" → no match
- 3 matches in one fetch → one grouped notification
- duplicate in folder → marked read
- new rule → old entries unchanged
