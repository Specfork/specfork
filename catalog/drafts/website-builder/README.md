---
specfork: 1
name: "@specfork/website-builder"
summary: Build a website from templates and sections in a visual editor that works on phones too, with navigation, a blog, contact forms, a custom domain, SEO settings and visitor stats.
license: CC-BY-4.0
tags: [website, no-code, cms, blog, small-business]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/web-analytics": "^0.1.0"
---

# Website builder

Small businesses, artists and clubs make a good-looking website without code. They pick a
template, then add and edit sections (hero, gallery, text, pricing, contact) in a visual
editor that previews desktop and phone. Pages go into a navigation menu, a blog publishes
posts, forms collect messages, and the site goes live on the owner's domain with sensible
search engine settings and basic visitor stats.

Inspired by apps like Wix and Squarespace.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [editor.md](specs/editor.md) | EDIT | Templates, pages, sections, blocks, styles, responsive layout, drafts |
| [content.md](specs/content.md) | CONT | Blog, forms, media library, navigation |
| [publishing.md](specs/publishing.md) | PUB | Publishing, domains, SEO, redirects, visitor stats, collaborators |

Site owners sign in with `@specfork/auth`; contributors join as a team (`@specfork/teams`);
visitor stats follow `@specfork/web-analytics`.
