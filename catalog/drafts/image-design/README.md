---
specfork: 1
name: "@specfork/image-design"
summary: Create social posts, flyers, banners and presentations from templates in a drag-and-drop editor, with text, photos, shapes, brand kits, resize to other formats, sharing and export.
license: CC-BY-4.0
tags: [design, graphics, templates, marketing, no-code]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Image design

People who aren't designers make good-looking graphics: they pick a size (a square social post,
a poster, a banner), start from a template, swap in their own text and photos, and keep to
their brand's colors, fonts and logos. A design can be resized into other formats, shared for
editing or comments, and exported for print or the web.

Inspired by apps like Canva.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [designs.md](specs/designs.md) | DSN | Designs, pages, elements, text, images, editing tools |
| [templates.md](specs/templates.md) | TPL | Template gallery, brand kits, uploads, element library |
| [output.md](specs/output.md) | OUT | Resize, export formats, sharing, comments, folders |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
