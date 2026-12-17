# Approvals

**Status:** Draft · **Prefix:** APR

## Purpose

Let contributors draft posts and have someone responsible check them before they go out.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| ChannelRole | channel, user, role | ids, enum | yes | role: contributor (drafts only), publisher, admin |
| Review | post, requested_by, reviewers, decision, note, at | ids, id, ids, enum, text, time | no | decision: approved, changes_requested |
| Comment | post, author, text, at | ids, text, time | no | internal only |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| APR-1 | Contributors can only save drafts and request approval; publishers and admins schedule and publish. | given a contributor, when they schedule, then the post becomes pending_approval instead |
| APR-2 | Requesting approval notifies the channel's publishers; the first decision counts. | given two publishers, when one approves, then the post is scheduled and the other sees it decided |
| APR-3 | Approving schedules the post at its requested time; if that time has passed, it goes to the queue. | given a requested time 1 hour ago, when approved, then the post is queued |
| APR-4 | "Changes requested" sends it back to the author with the note. | given changes requested, when the author opens it, then the note shows and status is draft |
| APR-5 | Editing an approved post by a contributor sends it back for approval. | given a contributor edits an approved post, when saved, then it is pending_approval again |
| APR-6 | Internal comments on a post are visible to the team only and never published. | given a comment, when the post is published, then the comment isn't on the network |

## Examples

- contributor schedules → pending approval
- requested time passed → queued on approval
- changes requested → back to draft with note
- contributor edits approved → re-approval
