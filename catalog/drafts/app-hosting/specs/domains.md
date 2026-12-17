# Domains

**Status:** Draft · **Prefix:** DOM

## Purpose

Serve a project on its default address and on the team's own domains, always over HTTPS.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Domain | id, project, hostname, status | ids, text, enum | yes | status: pending, verified, active, error; ≤ 50 per project |
| Domain | redirect_to | hostname | no | 301 to another domain of the project |
| Domain | target | enum or branch | yes | production (default) or a fixed branch's latest preview |
| Certificate | domain, issued_at, expires_at, status | ids, time, time, enum | yes | renewed 30 days before expiry |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| DOM-1 | Every project gets a default address `<slug>.<platform domain>`; previews get `<slug>-<branch or deploy id>.<platform domain>`. | given slug shop and branch fix, when the preview is ready, then it answers at shop-fix.<platform domain> |
| DOM-2 | Adding a custom domain shows the DNS record to create (CNAME for a subdomain, A record for an apex); the domain becomes `verified` once the record resolves to the platform. | given www.shop.test added, when its CNAME points to the platform, then status is verified |
| DOM-3 | A hostname can belong to only one project on the platform; adding one already in use is refused with `domain_taken` unless a TXT record proves ownership, which moves it. | given shop.test on another team's project, when added with a valid TXT record, then it moves to the new project |
| DOM-4 | A certificate is issued automatically once a domain is verified, and renewed 30 days before expiry; a failed renewal sets `error` and notifies admins 14 days before expiry. | given a cert expiring in 29 days, when the renewal job runs, then a new cert is issued |
| DOM-5 | Plain HTTP requests are redirected to HTTPS with 308. | given a GET on http://shop.test/a, when served, then the response is 308 to https://shop.test/a |
| DOM-6 | A domain with `redirect_to` answers every path with a 301 to the same path on the other domain. | given shop.test redirecting to www.shop.test, when /p?x=1 opens, then it redirects to https://www.shop.test/p?x=1 |
| DOM-7 | A wildcard domain `*.shop.test` serves every subdomain not added on its own; it needs DNS verification by TXT record. | given *.shop.test active, when a.shop.test opens, then the project answers |
| DOM-8 | Removing a domain stops serving it within 60 s; the hostname is free for other projects at once. | given shop.test removed, when another team adds it, then it is accepted |

## Examples

- www.shop.test CNAME → platform → verified → certificate issued
- http://shop.test/a → 308 → https://shop.test/a
- shop.test redirect_to www → 301 keeping path and query
- cert expiring in 29 days → renewed
