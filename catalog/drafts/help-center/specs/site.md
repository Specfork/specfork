# Site

**Status:** Draft · **Prefix:** SITE

## Purpose

Publish a fast, branded help site that search engines and customers can find answers on.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Center | id, team, name, domain, locales, default_locale, theme, logo | ids, text, hostname, list, text, json, image | yes | — |
| Redirect | center, from_path, to_article | ids, text, id | no | — |
| SearchLog | center, query, results, clicked_article, at | ids, text, int, id, time | yes | kept 1 year |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| SITE-1 | The site shows a home with search and categories, category and section pages, article pages with a table of contents from headings, and related articles. | given an article with 4 headings, when shown, then its table of contents has 4 entries |
| SITE-2 | Article URLs contain the locale, id and a slug; changing the title keeps old URLs redirecting. | given a renamed article, when the old URL opens, then it redirects |
| SITE-3 | Search matches titles, bodies and labels in the visitor's locale, with typo tolerance; titles rank highest. | given "pasword reset", when searched, then "Reset your password" is first |
| SITE-4 | The contact form suggests up to 5 articles from the subject as the customer types, and records when one was opened instead of submitting. | given subject "change email", when typed, then matching articles are suggested |
| SITE-5 | Each article page has a meta description, canonical URL, language alternates and is listed in a sitemap. | given 2 locales, when an article is fetched, then it has alternate links for both |
| SITE-6 | The theme sets colors, fonts, logo and header links; a custom domain is served over HTTPS. | given a custom domain set, when verified, then the site answers there |
| SITE-7 | The whole site can be limited to signed-in users. | given sign-in required, when an anonymous visitor opens it, then they see the sign-in |

## Examples

- 4 headings → TOC of 4
- "pasword reset" → "Reset your password"
- renamed article → old URL redirects
- "change email" → suggestions
