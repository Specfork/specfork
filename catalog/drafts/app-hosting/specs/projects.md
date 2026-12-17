# Projects

**Status:** Draft · **Prefix:** PRJ

## Purpose

Link a repository to a project and say how to build and run it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Project | id, team, name, slug | ids, text, text | yes | slug `[a-z0-9-]{3,40}`, unique on the platform |
| Project | repo_url, production_branch, root_dir | url, text, path | yes | branch default `main`; root default `/` |
| Project | kind | enum | yes | static (files served as is), server (a long-running process) |
| Project | install_cmd, build_cmd, output_dir, start_cmd | text | no | detected when empty (PRJ-3) |
| Project | instances, memory_mb | int, int | server | 1–10; 256–4,096 |
| EnvVar | project, key, value, targets, secret | ids, text, text, set, bool | yes | key `[A-Z_][A-Z0-9_]{0,99}`; targets ⊆ {production, preview, build}; ≤ 200 per project |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PRJ-1 | Creating a project needs read access to the repository, given by installing the platform's git app or a deploy key; the first deploy starts right away. | given a new project linked to a repo, when it is created, then deploy #1 is queued |
| PRJ-2 | Team members create and deploy projects; only admins delete a project or change its production branch (`@specfork/teams:TEAM-10` rows). | given a member, when they change the production branch, then the error is `forbidden` |
| PRJ-3 | Empty build settings are detected from files in the root dir (a lock file names the package tool, a known framework config names the build command and output dir); the detected values are shown and can be overridden. | given a repo with a static-site config and no settings, when created, then build command and output dir are filled in |
| PRJ-4 | Environment variables apply only to the targets they list; a change takes effect on the next deploy, which the UI offers to start. | given KEY set for preview only, when production deploys, then KEY is absent |
| PRJ-5 | Secret values are write-only after saving: shown as dots, never in build logs (replaced by `***`), and left out of exports. | given secret TOKEN=abc, when a build prints it, then the log line shows `***` |
| PRJ-6 | Platform variables are set for every build and run: `PORT` (server), `APP_URL` (the deploy's address), `GIT_COMMIT`, `GIT_BRANCH`, `DEPLOY_TARGET`. | given a preview of branch fix, when built, then GIT_BRANCH is fix and DEPLOY_TARGET is preview |
| PRJ-7 | A server project runs `instances` copies behind one address; a copy that exits is restarted, and after 5 crashes in 10 minutes the project is marked `crashing` and the team notified. | given a process exiting on start, when it crashes the 5th time, then the project shows crashing and owners get a notification |
| PRJ-8 | Renaming a project keeps its slug unless the slug is changed explicitly; a changed slug keeps the old default address redirecting for 30 days. | given slug old changed to new, when old.example-host opens within 30 days, then it redirects to new |

## Examples

- lock file + static-site config → build and output detected
- secret TOKEN printed in build → `***`
- KEY targets preview; production deploy → KEY absent
- 5 crashes in 10 min → crashing + notification
