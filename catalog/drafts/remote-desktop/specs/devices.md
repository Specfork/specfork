# Devices

**Status:** Draft · **Prefix:** DEV

## Purpose

How a computer is found and how it proves who may connect.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Device | id | text | yes | 9 digits, shown as "123 456 789", unique, never reused |
| Device | public_key | key | yes | generated on first start, kept on the device |
| Device | alias | text | no | 1–40 chars, unique among the system's devices |
| Device | one_time_password | text | yes | 6 chars from `a-z2-9` without `l`, `o`, `0`, `1` |
| Device | permanent_password_hash | hash | no | set for unattended access |
| Device | online, last_seen | bool, time | yes | — |
| Device | team, assigned_by | ids | no | for account-based access |
| AddressBookEntry | team, device, name, tags | ids, text, list | yes | name 1–60; ≤ 10 tags |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DEV-1 | On first start the host gets a new device ID from the server and keeps it across restarts and updates; reinstalling with the same stored key keeps the ID. | given a host restarted 3 times, when it starts, then its ID is unchanged |
| DEV-2 | The one-time password is shown on the host, changes after every session that used it and on request, and is compared without case. | given password "k7mq2x" used for a session, when that session ends, then the host shows a different password |
| DEV-3 | A permanent password needs ≥ 10 characters, is set only at the host by its local user, and is stored as a slow salted hash. | given "short", when I set it as permanent password, then the error is `password_too_short` |
| DEV-4 | Wrong passwords for one device ID are limited: after 5 failures in 10 minutes from anywhere, attempts are refused with `blocked` for 10 minutes. | given 5 wrong passwords in 2 minutes, when a 6th attempt comes with the right password, then it is refused `blocked` |
| DEV-5 | A host sends a heartbeat every 30 s; it counts as offline 90 s after the last one. | given a host whose last heartbeat was 91 s ago, when its status is read, then it is offline |
| DEV-6 | A host can be assigned to a team by a signed-in team admin at the host; team members with the `connect_unattended` permission then connect without a password. | given host H assigned to team T, when a member with the permission connects, then no password is asked |
| DEV-7 | The address book lists the team's entries with online status, searchable by name, ID and tag. | given entries "Front desk" (online) and "Lab" (offline), when I search "lab", then "Lab" is listed as offline |
| DEV-8 | Team permission rows (`@specfork/teams:TEAM-10`): read address book member+, edit entries member+, `connect_unattended` admin+ by default and grantable to members, view session logs admin+. | given a member without the grant, when they connect unattended, then a password is asked |
| DEV-9 | The host can turn off incoming connections entirely; connecting then fails with `host_unavailable` without revealing whether the ID exists. | given incoming turned off, when someone connects, then the error is `host_unavailable` |

## Examples

- host restarts → same ID "123 456 789"
- one-time password used, session ends → new password
- 5 wrong passwords in 2 min, then right one → `blocked` for 10 min
- last heartbeat 91 s ago → offline
