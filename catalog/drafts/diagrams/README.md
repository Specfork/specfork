---
specfork: 1
name: "@specfork/diagrams"
summary: Draw flowcharts, org charts, network and architecture diagrams from shape libraries with smart connectors, layers and pages, edit together, and export to SVG, PNG and PDF.
license: CC-BY-4.0
tags: [diagrams, flowcharts, visualization, collaboration, design]
requires:
  "@specfork/auth": "^0.3.0"
  "@specfork/teams": "^0.3.0"
  "@specfork/notifications": "^0.1.0"
---

# Diagrams

People draw structured pictures: process flows, org charts, network maps, floor plans,
software architecture. Shapes come from libraries, connectors stay attached and route around
shapes when things move, and layers and pages keep big diagrams tidy. Diagrams are edited
together, commented on, and exported for documents and slides.

Inspired by apps like Lucidchart and Microsoft Visio.
Written in Specfork's own words from what these products publicly do; not affiliated with or endorsed by their owners.

| Area | Prefix | Covers |
|---|---|---|
| [shapes.md](specs/shapes.md) | SHP | Documents, pages, shapes, libraries, text, styles, data on shapes |
| [connectors.md](specs/connectors.md) | CON | Connection points, routing, arrows, labels |
| [arrange.md](specs/arrange.md) | ARR | Grid and snapping, align and distribute, layers, groups, automatic layout |
| [output.md](specs/output.md) | OUT | Sharing, co-editing, comments, versions, import and export |

A workspace is a team (`@specfork/teams`); people sign in with `@specfork/auth`.
