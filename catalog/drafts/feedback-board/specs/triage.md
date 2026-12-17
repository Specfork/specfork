# Triage

**Status:** Draft · **Prefix:** TRI

## Purpose

Turn a pile of requests into a clear, prioritised list for the team.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Status | team, name, kind, public | ids, text, enum, bool | yes | kind: open, under_review, planned, in_progress, complete, closed |
| Merge | source, target, by, at | ids, id, time | no | — |
| Customer | user, company, revenue | ids, text, Money | no | from the product or a CRM |
| Score | post, value, effort, priority | ids, number, number, number | no | priority = value ÷ effort |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| TRI-1 | New posts appear in a triage queue until the team sets a status, tags and owner. | given a new post, when the queue opens, then it is listed |
| TRI-2 | Merging moves the source's votes (without double counting a user), comments and followers to the target and redirects the source. | given Ana voted on both, when merged, then the target counts Ana once |
| TRI-3 | Changing status notifies the post's voters and followers with an optional comment. | given status set to planned, when saved, then voters are notified |
| TRI-4 | Team members add votes on behalf of customers (for example from a sales call), recorded with who added them. | given a vote added for a customer by Ben, when shown, then it says "added by Ben" |
| TRI-5 | Posts can be sorted by total revenue of voters' companies and by priority score. | given voters with revenue 10,000 and 5,000, when sorted by revenue, then the post shows 15,000 |
| TRI-6 | Closed and complete posts no longer take votes. | given a complete post, when a user votes, then the error is `voting_closed` |
| TRI-7 | Posts and votes export as CSV, and posts can be linked to tasks in an issue tracker whose status changes update the post. | given a linked task marked done, when synced, then the post becomes complete |

## Examples

- Ana on both posts → counted once after merge
- planned → voters notified
- revenue 10,000 + 5,000 → 15,000
- vote on complete → `voting_closed`
