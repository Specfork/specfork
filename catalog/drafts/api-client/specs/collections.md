# Collections

**Status:** Draft · **Prefix:** COLL

## Purpose

Group requests into shared collections with folders, settings they inherit, and import and export.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Collection | id, team, name, description | ids, text | yes | name 1–100; description ≤ 20,000 (Markdown) |
| Collection | auth, variables | as in REQ and VAR | no | — |
| Folder | id, collection, parent, name, position | ids, text, index | yes | ≤ 10 levels deep |
| Folder | auth | as in REQ | no | — |
| Item order | position | fractional index | yes | among siblings |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| COLL-1 | A collection holds folders and requests in a tree, at most 5,000 requests; moving and reordering keep everything else in place. | given requests A, B, C, when I move C before A, then the order is C, A, B |
| COLL-2 | Collections are shared with the whole team: viewer reads and sends, member edits, admin deletes (`@specfork/teams:TEAM-10` rows). | given a viewer, when they edit a request, then the error is `forbidden` |
| COLL-3 | Auth inheritance: a request's `inherit` takes its folder's auth, a folder's `inherit` takes its parent's, up to the collection's; none set anywhere means no auth. | given collection bearer t and folder basic a:b, when a request in the folder inherits, then it uses basic a:b |
| COLL-4 | Two people editing the same request: the later save is refused with `conflict` and shows the other's version until the user reloads or overwrites. | given Ana and Ben opened request R, when Ana saves and then Ben saves, then Ben gets `conflict` |
| COLL-5 | Duplicating a request or folder copies it below the original with " copy" appended. | given request "Login", when duplicated, then "Login copy" is right after it |
| COLL-6 | Export writes a collection as one JSON document with format version, folders, requests, auth and variables, with secret values blank; import of that document recreates it as a new collection. | given a collection with a secret variable, when exported and imported, then the copy has the variable with an empty value |
| COLL-7 | Importing an OpenAPI 3 document creates one folder per tag and one request per operation, with path parameters as `{{name}}`, the first server URL as variable `baseUrl`, and example bodies when given. | given an operation `GET /users/{id}` tagged users, when imported, then folder "users" has request "GET {{baseUrl}}/users/{{id}}" |
| COLL-8 | Pasting a curl command into the URL bar fills method, URL, headers, body and basic auth; unknown flags are ignored and listed. | given `curl -X POST https://x.io -d 'a=1' --foo`, when pasted, then the request is POST with form body a=1 and "--foo ignored" is shown |
| COLL-9 | The collection's description and each request's description show as rendered documentation, with example responses saved by users. | given a saved example 200 response, when the docs view opens, then the example is shown under the request |

## Examples

- inherit; folder basic a:b; collection bearer t → basic a:b
- OpenAPI GET /users/{id} (tag users) → users / "GET {{baseUrl}}/users/{{id}}"
- curl -X POST https://x.io -d 'a=1' --foo → POST, body a=1, "--foo ignored"
- export secret var → value blank
