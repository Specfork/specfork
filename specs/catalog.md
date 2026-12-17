# Catalog

**Status:** Draft · **Prefix:** CAT

## Purpose

Add 100 specs modeled on what well-known closed-source apps do, so someone looking for an open recipe of an app they already know (a task board, a team chat, a booking page) finds one.

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CAT-1 | The planned specs are one list of exactly 100 entries in `catalog/list.md`, grouped by category. Each entry is a row `Rank \| Name \| Inspired by apps like \| What it does \| Open alternatives` under a `## <category>` heading; ranks are 1..100, each once; names are `[a-z0-9-]`, unique, contain no product name, and are in `registry/names.json` only once published, when the name links to its spec page. Rows under `## Reserve` are spares, not part of the 100; a `## Batches` section lists each batch's names. | TestCatalogList, TestCatalogListChecks: given a duplicate rank, an empty field, a brand in a name or an unlinked registered name, then it fails |
| CAT-2 | Entries are chosen and ranked by how often people look for an open alternative to the products named, judged from public signals: listings in alternative-app directories and the popularity (GitHub stars, downloads) of existing open alternatives, which the entry names. An entry that overlaps a published spec says how it differs. | manual: owner review of the list PR |
| CAT-3 | No spec is written until the owner approves the list; approval is merging the PR that adds `catalog/list.md`. Later changes (dropping an entry, promoting a spare) are list PRs too. | manual: the first batch PR is opened after the list PR is merged |
| CAT-4 | Specs come in batches of ten, in rank order (batch n holds ranks 10n−9..10n), one PR per batch. A batch PR adds each spec as a full spec repo in `catalog/drafts/<name>/` and changes nothing else, except marking entries in the list and removing drafts of an earlier batch that are already published. Base specs a batch needs ([CAT-9](catalog.md)) come in the same PR in `catalog/bases/<name>/` and don't count toward the 100. | TestCatalogDrafts: given a draft whose name is not in the list, then it fails; manual: PR file list |
| CAT-5 | Every draft passes Specfork's checks, including the cheap-buildable profile: `specfork lint --cheap` reports no errors. Front matter: `name: "@specfork/<name>"`, `license: CC-BY-4.0`, a `summary`, no `derived_from` (no source code was read), `requires` only names that are published or drafted in the same batch. | TestCatalogDrafts, TestCatalogDraftChecks: given a draft missing `## Examples`, then it fails |
| CAT-6 | Each spec's README says in one line which products inspired it, and that it is not affiliated with them. Body has exactly one line `Inspired by apps like <A>, <B>.` with the products from its list entry, and right after it a line saying the spec is written from what those products publicly do and is not affiliated with or endorsed by their owners ([EXT-10](extract.md)). | TestCatalogDrafts: given a README without the inspired-by line or the note, then it fails |
| CAT-7 | Product names appear only in the inspired-by line. The products named in the list never appear in a spec's name, `summary`, `tags`, file names, or any other line of the README or area files (`kanban-board`, not a brand). Brands that are also ordinary words (Make, Slack, Loom, Pitch…) are matched case-sensitively in names and front matter only and left to review in the body. | TestCatalogDrafts: given a brand in the summary, a tag, a file name or a requirement, then it fails; given it only in the inspired-by line, then it passes |
| CAT-8 | Specs are written in Specfork's own words from what the products publicly do (public docs, help pages, using the product): no copied text, and no screenshots, logos, icons or other assets. A draft contains only Markdown files. | TestCatalogDrafts: given a draft with a `.png`, then it fails; manual: batch review for copied text |
| CAT-9 | Specs are stack-independent and reuse base specs. No requirement names a language, framework, database or cloud vendor; generic parts (accounts, teams, webhooks, notifications, payments, file storage…) are `require`d from `@specfork` base specs ([EXT-4](extract.md)), and a missing base is drafted in the batch that first needs it. A base passes the same checks as a draft, but has no inspired-by line, names no product anywhere, and doesn't share a name with a list entry. | TestCatalogDrafts, TestCatalogDraftChecks: given a requirement naming a framework, or a base named like a list entry, then it fails; manual: review of `requires` |
| CAT-10 | A batch is published only after its PR is merged (the owner's approval), and published the way existing specs are. Each draft becomes the repo `Specfork/<name>` (topic `specfork`, tag `v0.1.0`), one claim PR adds the ten names to `registry/names.json`, and the list marks them published. A batch that fails its checks or review stays unpublished. | manual: after the claim merges and the index updates, `npx specfork search <name>` lists it and `npx specfork resolve @specfork/<name>` writes its bundle at v0.1.0 |

## Out of scope

- Reverse-engineering closed-source apps, or using anything that isn't public (leaked docs, decompiled code, private APIs).
- Rebuilding each spec in code ([EXT-7](extract.md)); builds can follow, and the cheap profile plus build tiers ([IDX-10](index.md)) report quality meanwhile.
- Paid search-volume data for the ranking.

## Decisions

- The list is approved once, as its own PR, so the owner reviews 100 names together rather than inside ten batches.
- One ranking across categories, batches straight down it: the most wanted recipes ship first; the category only groups the list for reading.
- Drafts are committed under `catalog/drafts/` for review instead of the gitignored `seeds/` used by [EXT-6](extract.md): a batch must be reviewable before anything is published. After publishing, `Specfork/<name>` is the source of truth and the draft is removed in the next catalog PR.
- No `derived_from`: it points at a source repo and commit, and these specs have none. The inspired-by line carries the reference instead.
- The cheap-buildable profile is required, not optional, for these specs: they start from public behaviour rather than code, so explicit data models, examples and executable checks are what make them buildable.
- Naming the products is allowed only in the inspired-by line: it is what people search for, and it states a fact rather than using a brand as a name.
- Quality over count: a short or failing batch waits; it is never padded or published to reach 100.
