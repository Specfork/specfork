# Sessions

**Status:** Draft · **Prefix:** SES

## Purpose

Connecting to a host, who decides what the viewer may do, and how the session stays private.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Session | id, host_device, viewer_device | ids | yes | — |
| Session | viewer_user | user id | no | signed-in viewer |
| Session | auth | enum | yes | one_time, permanent, account, accept_only |
| Session | permissions | set | yes | view, control, clipboard, files, restart, audio |
| Session | path | enum | yes | direct, relay |
| Session | started_at, ended_at, ended_by | time, time, enum | yes | ended_by: viewer, host, timeout, network |
| SessionLog | session, events | id, list of {at, kind, detail} | yes | kept 365 days |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SES-1 | Connecting by ID with no or a wrong password shows a prompt on the host naming the viewer's device and user; the host user accepts or denies, and no answer within 30 s denies. | given an attended host, when nobody answers the prompt for 30 s, then the viewer gets `denied` |
| SES-2 | A correct one-time password connects only if the host is set to accept without prompt; else the prompt of SES-1 still appears. | given "always ask", when the right one-time password is given, then the host still shows the prompt |
| SES-3 | Permanent password and account access connect without a prompt. | given a correct permanent password, when the viewer connects, then the session starts with no prompt |
| SES-4 | The host sets the default permissions; at the prompt the host user can remove any; during the session the host can revoke any at once. | given control granted, when the host revokes control mid-session, then the viewer's next mouse event is ignored |
| SES-5 | Each session uses a new key agreed between the two devices; the viewer checks the host's public key against the one registered for the ID, and a mismatch aborts with `host_key_changed`. | given a host key that differs from the registered one, when connecting, then the session aborts `host_key_changed` |
| SES-6 | The devices first try a direct connection for 5 s; if it fails, traffic goes through a relay that forwards encrypted data and can't read it. | given both devices behind strict firewalls, when connecting, then the session path is `relay` |
| SES-7 | While a session runs, the host shows a visible banner with the viewer's name and a button that ends it. | given an active session, when the host user clicks end, then the session ends with ended_by `host` |
| SES-8 | A session with no input or screen change for 30 minutes ends with ended_by `timeout`; a lost connection is retried for 60 s before ending with `network`. | given a dropped network that returns after 20 s, when it returns, then the session continues |
| SES-9 | The session log records start, end, permissions changes, files sent and received, and restarts; team admins see the logs of team hosts, the host user sees all logs of that host. | given a session that sent 2 files, when an admin opens its log, then 2 file events are listed |
| SES-10 | With `restart` granted, the viewer can restart the host and reconnect automatically after it comes back, without a new prompt, within 5 minutes. | given restart granted, when the viewer restarts the host and it is back in 2 minutes, then the session resumes without a prompt |

## Examples

- prompt unanswered 30 s → `denied`
- permanent password correct → session, no prompt
- host key mismatch → `host_key_changed`
- both behind strict firewalls → path relay
