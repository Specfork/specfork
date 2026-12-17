# Articles

**Status:** Draft · **Prefix:** ART

## Purpose

Write, review and organise help articles, in every language the customers use.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Category | id, center, name, description, position | ids, text, text, index | yes | — |
| Section | id, category, parent, name, position | ids, id, text, index | yes | nested up to 3 levels |
| Article | id, section, author, owner, status, labels, promoted, visibility | ids, id, id, enum, list, bool, enum | yes | status: draft, in_review, published, archived; visibility: everyone, signed_in, groups |
| Translation | article, locale, title, body, status, updated_at, outdated | ids, text, text, rich text, enum, time, bool | yes | — |
| Version | translation, body, author, at | ids, rich text, id, time | yes | — |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| ART-1 | Articles sit in sections inside categories, ordered by position; promoted articles show first in their section. | given a promoted article, when the section shows, then it is first |
| ART-2 | Writers save drafts; with review on, publishing needs an approver; published articles keep showing their last published version while a new draft is edited. | given a draft of a published article, when visitors read it, then they see the published version |
| ART-3 | Every publish keeps a version; any version can be compared and restored as a new draft. | given 3 versions, when version 1 is restored, then a draft equal to version 1 exists |
| ART-4 | Each article has one translation per locale; when the source language changes, other translations are marked outdated until updated. | given the English text changed, when saved, then the German translation is marked outdated |
| ART-5 | Visitors get the translation for their locale, falling back to the default locale with a notice. | given no French translation, when a French visitor opens it, then the default version shows with a notice |
| ART-6 | Articles link to other articles by id, so links survive renames and moves; links to archived articles are reported. | given a link to an archived article, when the link report runs, then it is listed |
| ART-7 | Each article has an owner who is reminded to review it every 6 months. | given last review 6 months ago, when the check runs, then the owner is reminded |
| ART-8 | Articles visible to groups need sign-in, and are hidden from search for others. | given a groups-only article, when an anonymous visitor searches its title, then it isn't found |

## Examples

- promoted → first in section
- draft of a published article → visitors see published
- English changed → German outdated
- no French → default with notice
