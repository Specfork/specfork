# Governance

**Status:** Draft · **Prefix:** GOV

## Purpose

Change flags safely, know who changed what, and clean up flags no one needs.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| AuditEntry | team, actor, flag, environment, before, after, comment, at | ids, json, json, text, time | yes | kept 1 year |
| ApprovalRequest | flag_env, change, requested_by, reviewers, status | ids, json, id, ids, enum | no | status: pending, approved, rejected, applied |
| ScheduledChange | flag_env, change, at | ids, json, time | no | — |
| FlagStatus | flag, environment, last_evaluated, status | ids, time, enum | yes | status: new, active, launched, inactive |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| GOV-1 | Every change to a flag, segment or environment is logged with actor, before and after, and an optional comment. | given a rule edited, when the log loads, then the diff and actor show |
| GOV-2 | In environments that require approval, changes become requests; another member approves, and the change applies only if the flag hasn't changed since. | given a pending request and a newer change, when approved, then it fails with `stale_request` |
| GOV-3 | Changes can be scheduled for a time, for example 25 % on Monday and 100 % on Wednesday. | given a schedule for Monday 09:00, when it comes, then the rollout changes |
| GOV-4 | A flag serving one variation to everyone in production for 7 days is marked `launched`; one not evaluated for 7 days, `inactive`; both are suggested for removal from code. | given no evaluations for 7 days, when status runs, then the flag is inactive |
| GOV-5 | Temporary flags older than 90 days are flagged in a weekly digest to their maintainers. | given a temporary flag 100 days old, when the digest runs, then it is listed |
| GOV-6 | Flag changes are sent as webhook events with the diff. | given a flag turned off, when saved, then `flag.updated` is delivered with the change |
| GOV-7 | Team roles: viewers read; members change non-approval environments; admins manage environments, keys and approval settings (`@specfork/teams:TEAM-10` rows). | given a viewer, when they toggle a flag, then the error is `forbidden` |

## Examples

- rule edited → diff in audit log
- stale approval → `stale_request`
- 7 days without evaluations → inactive
- toggle as viewer → `forbidden`
