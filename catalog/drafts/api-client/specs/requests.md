# Requests

**Status:** Draft · **Prefix:** REQ

## Purpose

Compose an HTTP request, send it and read the response.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Request | id, collection, folder, name | ids, text | yes | name 1–200 chars |
| Request | method | enum or text | yes | GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS, or a custom token |
| Request | url | text | yes | ≤ 8,000 chars; may hold `{{variables}}` |
| Request | params, headers | list of {key, value, enabled} | no | ≤ 200 each |
| Request | body | {mode, content} | no | mode: none, json, text, form_urlencoded, multipart, binary |
| Request | auth | {type, fields} | no | inherit (default), none, basic, bearer, api_key {in: header or query}, oauth2_client_credentials |
| Request | settings | {timeout_ms, follow_redirects, verify_tls} | yes | 30,000; true; true |
| Response | status, headers, body, size_bytes, time_ms | int, list, bytes, int, int | yes | body kept ≤ 10 MB |
| HistoryEntry | user, request snapshot, response summary, at | ids, json, time | yes | last 1,000 per user |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| REQ-1 | Enabled params are appended to the URL's query string in order, URL-encoded; editing the URL's query updates the params list and the other way round. | given URL "https://x.io/a" and param q = "a b", when sent, then the request line is "/a?q=a%20b" |
| REQ-2 | Body modes set Content-Type unless a header already does: json `application/json`, text `text/plain`, form_urlencoded `application/x-www-form-urlencoded`, multipart with a boundary. | given a json body and no Content-Type header, when sent, then Content-Type is application/json |
| REQ-3 | A json body that doesn't parse after variable substitution is still sent, with a warning shown. | given body "{a:1}", when sent, then the request goes out and a warning says invalid JSON |
| REQ-4 | Auth basic sends `Authorization: Basic base64(user:password)`; bearer sends `Authorization: Bearer <token>`; api_key adds the key to the header or query named; oauth2_client_credentials fetches a token from the token URL and caches it until 30 s before expiry. | given basic user "a" password "b", when sent, then the header is "Authorization: Basic YTpi" |
| REQ-5 | Auth `inherit` uses the nearest folder's or the collection's auth ([COLL-3](collections.md)). | given collection bearer "t" and request inherit, when sent, then the header is "Authorization: Bearer t" |
| REQ-6 | A request is cancelled with `timeout` when no response completes within `timeout_ms`; redirects are followed up to 10 when on. | given timeout 1,000 ms and a server answering after 2 s, when sent, then the result is `timeout` |
| REQ-7 | With `verify_tls` off, invalid certificates are accepted and the response is marked "TLS not verified". | given a self-signed server and verify off, when sent, then the response shows and is marked TLS not verified |
| REQ-8 | The response shows status, time, size, headers, cookies and the body pretty-printed for JSON, XML and HTML, raw otherwise; bodies over 10 MB are cut with a note. | given a JSON response, when shown, then it is indented with 2 spaces |
| REQ-9 | Every send adds a history entry for the sender; opening one restores the request as it was sent. | given 1,000 history entries, when I send again, then the oldest is dropped |
| REQ-10 | "Copy as curl" produces a one-line curl command with method, URL, headers and body after variable substitution, secrets included only if the user confirms. | given GET https://x.io with header A: 1, when copied, then the text is `curl -X GET 'https://x.io' -H 'A: 1'` |

## Examples

- q = "a b" → "?q=a%20b"
- basic a:b → "Authorization: Basic YTpi"
- json body, no Content-Type → application/json
- GET https://x.io, A: 1 → `curl -X GET 'https://x.io' -H 'A: 1'`
