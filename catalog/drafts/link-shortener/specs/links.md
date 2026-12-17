# Links

**Status:** Draft · **Prefix:** LINK

## Purpose

Make short links that redirect fast and safely, on the team's own domains.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Domain | id, team, hostname, verified, root_redirect, not_found_url | ids, text, bool, url, url | yes | a shared default domain exists |
| Link | id, domain, slug, target, title, tags, created_by, created_at | ids, text, url, text, list, id, time | yes | slug `[A-Za-z0-9_-]{1,100}`, unique per domain, case-sensitive; generated slugs 7 chars |
| Link | expires_at, max_clicks, expired_url, password_hash, redirect_code | time, int, url, hash, enum | no | code: 301, 302 (default), 307 |
| Rule | link, kind, value, target, position | ids, enum, text, url, index | no | kind: device (ios, android, desktop), country, language |
| Utm | link, source, medium, campaign, term, content | ids, text | no | appended to the target |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| LINK-1 | A link without a custom slug gets a random 7-character slug; a custom slug already used on that domain is refused with `slug_taken`. | given /spring on go.example.test, when another link asks for spring, then the error is `slug_taken` |
| LINK-2 | Visiting a short link redirects to its target with the link's status code within 50 ms at the 95th percentile, adding the visitor's query parameters to the target's. | given target https://x.test/?a=1 and a visit with ?b=2, when redirected, then the location is https://x.test/?a=1&b=2 |
| LINK-3 | Rules are checked in order and the first match decides the target; no match uses the main target. | given a rule iOS → app store URL, when an iPhone visits, then it goes to the app store URL |
| LINK-4 | After expires_at or max_clicks, the link goes to expired_url or shows "link expired". | given max_clicks 100 reached, when visited, then "link expired" shows |
| LINK-5 | A password link shows a password page first; a wrong password is refused, with 5 tries per minute per visitor. | given a wrong password, when submitted, then the page shows an error and doesn't redirect |
| LINK-6 | Targets are checked against a list of known harmful sites on creation and daily; flagged links show a warning page instead of redirecting. | given a target flagged as phishing, when visited, then a warning page shows |
| LINK-7 | Editing the target keeps the slug and stats; deleting frees the slug after 30 days. | given a target changed, when visited, then it goes to the new target |
| LINK-8 | Each link has a QR code (PNG or SVG, chosen colors and optional center logo) that encodes the short URL. | given a QR in SVG, when scanned, then it opens the short URL |
| LINK-9 | Links can be created in bulk from CSV (target, slug, tags) and through an API with an API key; link events go out as webhooks. | given a CSV of 100 rows, when imported, then 100 links exist |
| LINK-10 | A custom domain's root and unknown slugs redirect to the domain's chosen URLs. | given root_redirect set, when go.example.test/ is visited, then it redirects there |

## Examples

- spring taken → `slug_taken`
- ?b=2 on target ?a=1 → ?a=1&b=2
- iPhone rule → app store
- max clicks reached → "link expired"
