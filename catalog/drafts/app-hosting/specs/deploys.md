# Deploys

**Status:** Draft · **Prefix:** DEP

## Purpose

Turn a commit into a running version, with previews for work in progress and a quick way back.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Deploy | id, project, number, commit, branch, target | ids, int, text, text, enum | yes | number counts up per project; target: production, preview |
| Deploy | status | enum | yes | queued, building, ready, failed, cancelled |
| Deploy | url, created_by, created_at, ready_at | url, id, time, time | yes | url unique per deploy |
| Deploy | build_log | lines | yes | ≤ 100,000 lines, kept 90 days |
| RuntimeLog | deploy, instance, at, stream, line | ids, time, enum, text | yes | stream: stdout, stderr; kept 7 days |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DEP-1 | A push to the production branch builds a production deploy; a push to any other branch or an opened pull request builds a preview deploy. | given a push to fix-login, when received, then a preview deploy for fix-login is queued |
| DEP-2 | A build runs install, build and (for servers) packaging in an isolated environment with a 45-minute limit; exceeding it fails the deploy with `build_timeout`. | given a build running 46 minutes, when the limit hits, then the deploy is failed with build_timeout |
| DEP-3 | Only one build per branch runs at a time; a newer push to the same branch cancels a queued older one. | given deploy 7 queued and a new push, when deploy 8 is queued, then 7 is cancelled |
| DEP-4 | A production deploy goes live only when ready: for servers, after an HTTP check on `PORT` answers within 60 s; if not, it fails and the current version keeps serving. | given a server that never answers on PORT, when deployed, then it fails and the previous deploy still serves traffic |
| DEP-5 | Every ready deploy keeps its own address forever (until deleted); the production domains point at the latest ready production deploy. | given deploys 3 and 4 ready, when deploy 3's address opens, then it still serves deploy 3 |
| DEP-6 | A pull request gets a comment, updated on each push, with the preview address and status. | given PR 12 and two pushes, when both are ready, then the PR has one comment showing the latest preview address |
| DEP-7 | Rollback points the production domains at an earlier ready production deploy without rebuilding, within 10 s; automatic deploys pause until resumed. | given deploy 9 live, when rolled back to 8, then the domain serves 8 and a push doesn't go live until resumed |
| DEP-8 | Preview deploys can require a team sign-in or a shared password before showing. | given preview protection on, when an anonymous visitor opens a preview, then they see the sign-in page |
| DEP-9 | Build logs stream live while building; runtime logs stream live and can be filtered by text, stream and time range. | given filter stderr, when logs load, then only stderr lines show |
| DEP-10 | A deploy can be started by hand from any branch or commit, or by a secret deploy hook URL (a POST starts a build of the configured branch). | given a deploy hook, when it receives a POST, then a deploy of its branch is queued |
| DEP-11 | Deploy ready and failed raise `deploy.ready` and `deploy.failed` webhook events and notify the person who pushed. | given a failed build, when it ends, then the pusher is notified and `deploy.failed` is sent |

## Examples

- push to main → production deploy
- push to fix-login → preview deploy
- server not answering on PORT in 60 s → failed, old version still live
- rollback 9 → 8 → live in ≤ 10 s, auto deploys paused
