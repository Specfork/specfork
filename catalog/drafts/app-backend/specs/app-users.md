# App users

**Status:** Draft · **Prefix:** AUSR

## Purpose

Give each app its own end-user accounts, with the sign-in methods developers turn on.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| AppUser | project, id, email, phone, verified, disabled, claims, providers, created_at, last_sign_in | ids, text, text, bool, bool, map, list, time, time | yes | claims ≤ 1 KB |
| SignInMethod | project, kind, enabled, settings | ids, enum, bool, json | yes | kind: email_password, email_link, phone_code, anonymous, oauth (per provider) |
| Token | user, access, refresh, expires_at | ids, signed token, secret, time | yes | access 1 h; refresh until revoked |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| AUSR-1 | Accounts follow the rules of `@specfork/auth` (password hashing, verification, reset, rate limits), separately for each project. | given the same email in two projects, when signed up in both, then there are two unrelated accounts |
| AUSR-2 | Only enabled sign-in methods work; others answer `method_disabled`. | given phone sign-in off, when a code is requested, then the error is `method_disabled` |
| AUSR-3 | Anonymous sign-in gives a user id at once; linking an email or provider later keeps the same id and data. | given an anonymous user with 3 records, when they link an email, then the id and records stay |
| AUSR-4 | Sign-in returns a signed access token valid 1 hour with the user id and custom claims, and a refresh token; client libraries refresh before expiry. | given an access token 55 minutes old, when a request is made, then the library refreshes first |
| AUSR-5 | Developers set custom claims (for example role = admin) with a service key; claims show up in rules as `auth.claims` after the next refresh. | given claim role = admin set, when the user's token refreshes, then rules see role admin |
| AUSR-6 | Disabling a user or revoking their sessions makes refresh fail at once; their current access token stops working when it expires. | given a disabled user, when their client refreshes, then the error is `user_disabled` |
| AUSR-7 | Account events (created, deleted, signed in) can trigger webhooks, for example to create a profile record. | given a sign-up, when it completes, then `user.created` is delivered |
| AUSR-8 | The console lists, searches, disables, deletes and imports users; imports accept common password hash formats so users keep their passwords. | given an import with bcrypt hashes, when a user signs in with their old password, then it works |

## Examples

- same email in two projects → two accounts
- anonymous + link email → same id
- claim role = admin → visible after refresh
- disabled user refreshes → `user_disabled`
