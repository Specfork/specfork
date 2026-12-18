# Variables

**Status:** Draft · **Prefix:** VAR

## Purpose

Reuse values across requests and switch between environments.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Variable | scope, key, value, secret | enum, text, text, bool | yes | scope: global, collection, environment, run; key `[A-Za-z0-9_.-]{1,100}` |
| Environment | id, team, name | ids, text | yes | name 1–60, unique per team |
| Environment | variables | list of Variable | yes | ≤ 500 |
| Selection | user, active_environment | ids | no | per user |
| Local value | user, variable, value | ids, text | no | private to the user, overrides the shared value |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| VAR-1 | `{{key}}` in URL, params, headers, body and auth fields is replaced before sending, in one pass; replaced values are not scanned again. | given a = "{{b}}" and b = "x", when "{{a}}" is sent, then it is sent as "{{b}}" |
| VAR-2 | When a key exists in several scopes, the narrowest wins: run, then environment, then collection, then global. | given global host = g and environment host = e, when sent with that environment active, then host is e |
| VAR-3 | A key defined nowhere stays as written and the request view marks it as unresolved. | given "{{missing}}" in the URL, when sent, then the URL contains "{{missing}}" and a warning lists "missing" |
| VAR-4 | Each user picks their active environment; others are unaffected. | given Ana picks staging, when Ben sends, then Ben's active environment is unchanged |
| VAR-5 | A user's local value overrides the shared value for that user only and is never synced to others. | given shared token = "shared" and Ana's local "mine", when Ben sends, then Ben uses "shared" |
| VAR-6 | Secret values show as dots, are left blank in exports and shared views, and appear only to the user who set them unless they reveal them to themselves. | given secret apiKey, when Ben (not the setter) opens the environment, then the value shows as dots |
| VAR-7 | Built-in dynamic values: `{{$guid}}` a random UUID v4, `{{$timestamp}}` Unix seconds, `{{$isoTimestamp}}` UTC ISO 8601, `{{$randomInt}}` 0–1,000; a new value per use. | given URL "/x/{{$guid}}/{{$guid}}", when sent, then the two parts differ |

## Examples

- global host g, env host e, env active → e
- a = "{{b}}", b = "x", send "{{a}}" → "{{b}}"
- "{{missing}}" → kept, warning
- "{{$guid}}" twice → two different UUIDs
