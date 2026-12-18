# Resources

**Status:** Draft · **Prefix:** RES

## Purpose

Connect the data the tools work on, once, with the right credentials for each environment.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Resource | id, team, name, kind | ids, text, enum | yes | kind: sql_database, document_database, rest_api, graphql_api, object_storage |
| ResourceConfig | resource, environment, host, port, database, base_url, auth, headers, secret | ids, text, values, encrypted | yes | one per environment |
| Environment | id, team, name, color | ids, text, color | yes | production and staging exist; ≤ 10 |
| ResourceAccess | resource, group, level | ids, enum | yes | level: none, use, edit |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| RES-1 | A resource is set up once per team and used by every app; saving tests the connection and shows the error if it fails. | given wrong credentials, when saved, then the test error is shown and the user can save anyway or fix it |
| RES-2 | Each resource has a config per environment; an app run in staging uses the staging config of every resource. | given an app opened with env=staging, when a query runs, then it hits the staging database |
| RES-3 | Credentials are kept encrypted on the server and never sent to the browser; queries run on the server. | given a running app, when its network traffic is inspected, then no database password or API key appears |
| RES-4 | API resources support basic, bearer, API key and OAuth 2 (client credentials or per-user sign-in, where each user connects their own account). | given per-user OAuth, when Ben runs a query, then it uses Ben's token |
| RES-5 | Groups get none, use (run queries in apps) or edit (change the resource) access per resource. | given Ben with use access, when he opens the resource settings, then the error is `forbidden` |
| RES-6 | A resource can be limited to read-only: write statements are refused before they are sent. | given a read-only resource, when an UPDATE query runs, then the error is `read_only_resource` |
| RES-7 | Outgoing connections can use a fixed list of IP addresses or an SSH tunnel so databases can allow them through firewalls. | given an SSH tunnel config, when a query runs, then it connects through the tunnel |

## Examples

- env=staging → staging database
- browser traffic → no credentials
- UPDATE on a read-only resource → `read_only_resource`
- per-user OAuth → Ben's token for Ben
