# Publishing

**Status:** Draft · **Prefix:** PUB

## Purpose

Put the site online on the owner's domain so people and search engines find it.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Domain | site, hostname, primary, verified | ids, text, bool, bool | no | default subdomain always works |
| Seo | page or post, title, description, share_image, noindex | ids, text, text, image, bool | no | title ≤ 70, description ≤ 160 |
| Redirect | site, from, to, code | ids, path, path or url, enum | no | 301, 302 |
| Collaborator | site, user, role | ids, enum | yes | role: owner, admin, editor, blogger (posts only) |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| PUB-1 | Publishing makes the current draft live within 30 s; earlier published versions are kept and can be restored. | given version 3 restored, when published, then the site shows version 3's content |
| PUB-2 | A custom domain is connected by DNS records shown to the owner; HTTPS is set up automatically; other hostnames redirect to the primary one. | given www and apex domains, when both point here, then one redirects to the primary |
| PUB-3 | Every page has a title, description and share image (defaulting from content), a canonical URL, and appears in the sitemap unless noindex is set. | given noindex on a page, when the sitemap loads, then the page isn't in it |
| PUB-4 | Changing a page's slug offers to add a 301 redirect from the old one. | given slug changed from /about to /team, when accepted, then /about redirects to /team |
| PUB-5 | Pages load fast: each published page is static HTML with critical styles inline, scores at least 90 on a standard performance test on a mid-range phone. | given a template page, when tested, then the performance score is ≥ 90 |
| PUB-6 | Visitor stats (page views, visitors, sources, devices) follow `@specfork/web-analytics`, without cookies. | given a page view, when counted, then no cookie is set |
| PUB-7 | Collaborators get roles; bloggers can write and publish posts only. | given a blogger, when they edit a page, then the error is `forbidden` |

## Examples

- restore version 3 → live
- noindex → not in sitemap
- /about → /team redirect
- blogger edits a page → `forbidden`
