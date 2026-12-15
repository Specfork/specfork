# Catalog

**Status:** Draft · **Prefix:** CAT

## Purpose

Offer one spec per app category (team chat, forms, file sync…), built from what the best-known open-source apps in that category do, so someone looking for a recipe of an app they already know finds one, and can take all of it or only the parts they need.

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CAT-1 | The planned categories are one list in `catalog/list.md`, about 15 entries. Each entry is a row `Order \| Name \| Inspired by apps like \| Built from \| Generalizes` under a `## <group>` heading: a generic spec name (`[a-z0-9-]`), the well-known products people search for, 2–4 open-source apps with their licence, and the existing Specfork spec it replaces, if any. Rows under `## Reserve` are spares. | TestCatalogList: given the list, when parsed, then every field filled, names unique and generic, 12–18 entries |
| CAT-2 | Categories are chosen by how often people look for an open alternative, and the apps by how famous and widely used they are (GitHub stars, downloads, years in use). An app's code is read only if it has an OSI licence; other apps (source-available, `ee/` folders) are described from public docs only, or left out ([EXT-2](extract.md)). | manual: owner review of the list PR |
| CAT-3 | No category spec is written until the owner approves the list; approval is merging the PR that adds it. Later changes (dropping an entry, promoting a spare, swapping an app) are list PRs too. | manual: the first category PR is opened after the list PR is merged |
| CAT-4 | A category spec is built by reading each of its apps, and every feature is decided on its own. The apps are shallow-cloned into `.sources/` and only read ([EXT-1](extract.md)). Concepts most of the apps share become core areas; a standout feature of one or more apps that makes the product better becomes a module area; the rest goes under Out of scope. The README has a `## Features` table `Feature \| Area \| <one column per app>` (✓ or blank) so reviewers see where each choice came from. | TestCatalogDrafts: given a draft without the Features table, then it fails; manual: review of the choices |
| CAT-5 | Each area says whether it is core or an optional module, and which other areas it needs. The area header line gets `· **Kind:** core\|module` (absent means core) and `· **Needs:** PREFIX, PREFIX` (prefixes of areas in the same spec). `specfork lint` reports an unknown kind or a need that names no area as an error, and a link from one area to an area outside its needs as a warning. | TestLintAreaKinds: given `**Needs:** XYZ` with no area XYZ, then error; given a module linking to an area it doesn't need, then a warning |
| CAT-6 | Someone can take only part of a spec: `specfork resolve <name> --areas <list>` bundles the root spec with only the listed areas plus everything they need; `core` in the list stands for all core areas. Without `--areas` the whole spec is bundled, as today. MCP `resolve_spec` takes the same optional `areas`. An unknown prefix → usage error (exit 2) naming it. Specs the root `requires` are bundled whole. | TestResolveAreas: given areas CHN (core), MSG (core, needs CHN), THR (module, needs MSG), SRC (module), when `--areas THR`, then the bundle has CHN, MSG, THR and not SRC; when `--areas core`, then CHN and MSG |
| CAT-7 | A partial bundle says what was left out. `BUNDLE.md` lists the areas included and the areas omitted; links from an included area to an omitted one become plain text marked `(not in this bundle)`. | TestResolveAreas: given `--areas core`, then BUNDLE.md lists THR and SRC as omitted and no link points to them |
| CAT-8 | Each category spec passes Specfork's checks and keeps its sources honest. Drafted as a full spec repo in `catalog/drafts/<name>/`: `specfork lint --cheap` reports no errors; `license: CC-BY-4.0`; `derived_from` names the app the spec follows most; the README has one line `Inspired by apps like <A>, <B>.` naming the well-known products from its list entry, a `## Sources` table `App \| Repo \| Commit \| Licence` for every app read, and says it is not affiliated with or endorsed by any of their owners ([EXT-10](extract.md)). Written in Specfork's own words: the copy check ([EXT-9](extract.md)) passes against every source; only Markdown files; no product name outside the inspired-by line and the Sources and Features tables; no language, framework, database or cloud vendor named; generic parts `require`d from base specs ([EXT-4](extract.md)). | TestCatalogDrafts: given a draft with a brand in a requirement, a framework name, a `.png`, or no Sources table, then it fails; manual: `python3 -I .claude/skills/extract-spec/overlap.py .sources/<repo> catalog/drafts/<name>` for each source |
| CAT-9 | Where a category already has a Specfork spec built from one app, the category spec becomes its next minor version under the same name, not a second spec. Requirements whose meaning stays keep their IDs, dropped ones are marked `Removed`, new ones take new IDs ([FMT-4](format.md)). | manual: diff the draft's IDs against the published version; every ID missing from the draft is a `Removed` row, and no kept ID changed meaning |
| CAT-10 | Category specs are reviewed one category per PR and published only after it is merged, the way existing specs are. A PR adds `catalog/drafts/<name>/` and changes nothing else, except removing drafts already published. After merge the draft becomes the repo `Specfork/<name>` (topic `specfork`) tagged `v0.1.0`, or the next minor tag of the existing repo; a new name is claimed by PR in `registry/names.json`; the list links the name to its spec page. A spec that fails its checks or review stays unpublished. | manual: after the index updates, `npx specfork search <name>` lists it and `npx specfork resolve @specfork/<name>` writes its bundle at the new version |

## Out of scope

- Reverse-engineering closed-source apps, or using anything that isn't public.
- Rebuilding each category spec in code ([EXT-7](extract.md)); builds can follow.
- Areas shared across specs, and picking parts of required specs: `--areas` applies to the root spec only.
- A list-valued `derived_from`: it would break older CLIs reading `index.json`; the README's Sources table carries the full list.

## Decisions

- One spec per category instead of one per product: the shared concepts are what make a recipe reusable, and a few strong specs beat many thin ones. The original plan of 100 commercial-app specs was replaced at the owner's request.
- Sub-specs are areas in one spec, not separate specs: one name to find and resolve per category; `--areas` gives the modularity.
- Each feature is decided on its own (core, module or out), not by a fixed vote rule: a feature one app has can still be worth a module.
- Core vs module is metadata on the area, and needs are declared, so a partial bundle is complete by construction rather than by the reader's judgement.
- Generalizing an existing spec in place keeps its name, its dependents and its claim; a minor version bump is allowed to change behaviour while the major is 0.
- Drafts are committed under `catalog/drafts/` for review instead of the gitignored `seeds/` ([EXT-6](extract.md)), so a category can be reviewed before anything is published.
- The inspired-by line names the products people search for (often commercial); the Sources table names the open-source apps actually read.
