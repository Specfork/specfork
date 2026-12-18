# Governance

**Status:** Draft · **Prefix:** GOV

## Purpose

Decide who builds and who uses each tool, ship changes safely, and record what people did.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| AppAccess | app or folder, group, level | ids, enum | yes | level: none, use, edit, own |
| Release | app, version, notes, by, at, snapshot | ids, semver, text, id, time, json | yes | — |
| AuditEvent | id, team, user, app, kind, query, params, resource, result, at, ip | ids, enum, text, json, id, enum, time, ip | yes | kept 1 year; kind: open_app, run_query, edit_app, release, change_access |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| GOV-1 | Groups get none, use, edit or own per app or folder; folder access applies to the apps inside unless an app sets its own. | given Ben with use on folder Ops, when he opens an Ops app's editor, then the error is `forbidden` |
| GOV-2 | Using an app never gives more than its resources allow: a query on a resource Ben can't use fails for Ben. | given Ben without use on resource Billing, when he runs an app query on it, then the error is `forbidden` |
| GOV-3 | Builders release a version with notes; users see the latest release; rolling back makes an earlier release current at once. | given releases 1.2 and 1.3, when rolled back to 1.2, then users get 1.2 |
| GOV-4 | Two builders editing the same app see each other; saving over someone's newer change is refused with `conflict`. | given Ana saved after Ben opened, when Ben saves, then the error is `conflict` |
| GOV-5 | Every query run records the user, app, query name, parameters (secret values hidden), resource, result (ok or error) and time. | given Ben runs refundOrder with id 7, when the audit log loads, then the entry shows Ben, refundOrder, id 7, ok |
| GOV-6 | Team admins search the audit log by user, app, resource, kind and time, and export it as CSV. | given a filter by app Refunds, when searched, then only its events are listed |
| GOV-7 | Apps can be exported as JSON (without credentials) and imported into another team, mapping resources by name. | given an export imported, when a resource of the same name exists, then queries use it |

## Examples

- use on folder → no editor access
- rollback 1.3 → 1.2 → users get 1.2
- refundOrder by Ben with id 7 → audit entry
- export → no credentials inside
