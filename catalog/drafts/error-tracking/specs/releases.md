# Releases

**Status:** Draft · **Prefix:** REL

## Purpose

Tie errors to the code version that caused them, and catch problems that come back.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Release | id, project, version, commit, deployed_at, environments | ids, text, text, time, list | yes | version ≤ 200 chars |
| Artifact | release, kind, name, file | ids, enum, text, file | no | kind: source_map, debug_symbols, mapping_file |
| ReleaseHealth | release, sessions, crash_free_sessions, crash_free_users | ids, int, percent, percent | no | from session pings |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REL-1 | Releases are created by a command-line tool or API at deploy time with version, commit and environment. | given a deploy of 1.4.0, when reported, then release 1.4.0 exists with its commit |
| REL-2 | Uploaded source maps and debug symbols turn minified or native frames into original file, function and line. | given a minified frame and an uploaded source map, when the event is processed, then the original file and line show |
| REL-3 | "Resolved in next release" marks an issue resolved once a newer release is seen; an event from that newer release reopens it as a regression. | given resolved in next release and 1.5.0 deployed, when the error occurs on 1.5.0, then the issue reopens marked regression |
| REL-4 | Each release lists new issues first seen in it and issues resolved in it. | given 3 new issues in 1.5.0, when the release opens, then it lists 3 |
| REL-5 | Release health shows crash-free sessions and users from session pings sent by SDKs. | given 1,000 sessions with 10 crashes, when shown, then crash-free sessions is 99 % |
| REL-6 | Suspect commits: the commit that last touched the top in-app frame's file is shown on the issue when the repository is linked. | given a linked repo, when an issue opens, then a suspect commit is shown |

## Examples

- minified frame + source map → original line
- regression on 1.5.0 → reopened
- 10 crashes / 1,000 sessions → 99 %
- 3 new issues in 1.5.0 → listed
