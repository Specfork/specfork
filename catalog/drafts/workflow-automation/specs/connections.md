# Connections

**Status:** Draft · **Prefix:** CONN

## Purpose

Connectors describe what an app can do; connections hold a team's credentials for it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Connector | key, name, version | text | yes | key `[a-z0-9-]`, unique |
| Connector | auth | enum + config | yes | none, api_key {placement: header or query, name}, basic, oauth2 {authorize_url, token_url, scopes} |
| Connector | operations | list | yes | ≥ 1 |
| Operation | key, kind, name | text, enum, text | yes | kind: trigger (pollable list), action |
| Operation | inputs | list of {key, label, type, required, options?} | yes | types: text, number, bool, date, select, json |
| Operation | request, output_sample | template, json | yes | how to call the app; sample for mapping |
| Connection | id, team, connector, name, owner | ids, text | yes | name 1–60 |
| Connection | secret | encrypted json | yes | never returned |
| Connection | status, last_tested_at | enum, time | yes | ok, failing |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CONN-1 | Connectors are data an admin installs from a file in this format; installing validates it, and a newer `version` replaces the old one for new step edits only. | given connector v1 in use, when v2 is installed, then published workflows keep running on v1 |
| CONN-2 | Creating a connection asks for the connector's credentials, tests them with the connector's test operation, and is refused with `connection_failed` if the test fails. | given a wrong API key, when I create the connection, then the error is `connection_failed` |
| CONN-3 | OAuth2 connections use the authorization-code flow with PKCE and a single-use `state`; access tokens are refreshed when they have under 5 minutes left. | given a token expiring in 4 minutes, when a step uses it, then it is refreshed first |
| CONN-4 | A refresh rejected by the app sets the connection `failing` and notifies its owner (`@specfork/notifications`, type `connection_failing`); steps using it fail with `connection_failing` and are not retried. | given a revoked refresh token, when a step runs, then the step fails with `connection_failing` |
| CONN-5 | Secrets are write-only and are never written to run records, logs or exports; inputs that contain a secret are shown masked. | given a run using connection C, when I view its step input, then no part of C's secret appears |
| CONN-6 | Connections are shared within the team: any member can use them in steps; only the owner or an admin edits or deletes one. | given Ana's connection, when Ben (member) deletes it, then the error is `forbidden` |
| CONN-7 | Deleting a connection that published workflows use is refused with `in_use` listing them. | given connection C used by workflow W, when I delete C, then the error is `in_use` naming W |
| CONN-8 | The step editor offers fields from the operation's `output_sample` for mapping, as paths per [FLOW-5](workflows.md). | given output sample `{"id":1,"email":"a@x.io"}`, when I map from it, then `id` and `email` are offered |

## Examples

- wrong API key → `connection_failed`
- token expires in 4 min, step runs → refreshed first
- revoked refresh token → connection `failing`, step fails, owner notified
- delete connection used by W → `in_use` [W]
