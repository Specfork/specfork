---
specfork: 1
name: "@specfork/api-client"
summary: Build and send HTTP requests, keep them in shared collections with environments and variables, assert on responses, run collections with data files, import from curl and OpenAPI.
license: CC-BY-4.0
tags: [developer-tools, api, testing]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
---

# API client

Developers compose HTTP requests (method, URL, parameters, headers, body, authentication),
send them and inspect the response. Requests live in collections with folders, shared with
the team. Variables and environments switch between local, staging and production;
assertions and extracted values turn collections into test suites that a runner executes,
also from a command line in CI.

Inspired by apps like Postman.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [requests.md](specs/requests.md) | REQ | Request parts, auth, sending, response, history |
| [collections.md](specs/collections.md) | COLL | Collections, folders, inheritance, sharing, import and export |
| [variables.md](specs/variables.md) | VAR | Variables, environments, scopes, secrets |
| [tests.md](specs/tests.md) | TST | Assertions, extraction, collection runner, command-line runs |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
