# Compose

**Status:** Live · **Prefix:** CMP

## Purpose

Turn a spec plus everything it requires into one flat bundle an agent can build from.

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CMP-1 | `requires` ranges: exact `1.2.3`, caret `^1.2` (same major; same minor when major is 0), or `head` (the default branch head; wins over any version). | TestParseRanges |
| CMP-2 | Minimal version selection: each range picks the lowest published version satisfying it; per name, the highest pick across the tree (including the requirements of every picked version) is selected. One version per name; it must satisfy every range ([CMP-3](compose.md)). | TestMVS |
| CMP-3 | A cycle in `requires` or an unsatisfiable range → error naming the path. | TestCycleError |
| CMP-4 | `overrides` may target only global IDs of specs in the spec's own transitive `requires`; value `removed` or replacement text. Any other target → error. | TestOverrideTargets |
| CMP-5 | Two specs overriding the same ID differently → error, unless the root spec overrides it too; the root wins. | TestOverrideConflict |
| CMP-6 | `specfork.lock` (JSON `{root, specs: {name: {version, sha, repo}}}`) pins every resolved name; resolving the same root with a lock present uses the pinned SHAs; `--update` ignores it. | TestLockfile |
| CMP-7 | Bundle layout: `specfork-bundle/BUNDLE.md` (order, versions, SHAs, overrides applied, licences, attributions) and one folder per spec, `<scope>/<name>/` with its `README.md` and `specs/`; `BUNDLE.md` lists them in dependency order, root last, and tells the agent to build the root and treat dependencies as part of it. | TestBundleLayoutAndRewrite |
| CMP-8 | In the bundle, every ID is rewritten to its global ID; overridden rows show the new text and `(override by <name>)`; removed rows show `Removed (by <name>)`. | TestBundleLayoutAndRewrite |
| CMP-9 | In-repo links (`[AUTH-3](auth.md)`) and global ID references ([FMT-9](format.md)) are rewritten to bundle paths. | TestBundleLayoutAndRewrite |
| CMP-10 | Whoever builds chooses the options; anything not chosen takes its default. `resolve`/`add` accept `--set <spec>:<option>=<value>[,<value>]` any number of times; an unknown spec, option or value, two values for a `one of` option, or none for an `any of` option → error naming it, exit 2. | TestOptionsSet: given `--set @specfork/auth:sign-in=fax`, when resolved, then exit 2 and the message names `fax` |
| CMP-11 | A spec can fix an option of a spec it requires when it cannot work otherwise. Front matter `options: {"<name>": {<option>: <value or list>}}`, only for names in its transitive `requires`. `--set` against a fixed option → error naming the spec that fixes it. Two specs fixing one option differently → error, unless the root spec fixes it too; the root wins ([CMP-5](compose.md)). | TestOptionsFixed: given root requires A and B which fix `@specfork/auth:signup` to different values, when resolved, then error naming A and B |
| CMP-12 | The bundle holds only what applies to the chosen options. Rows, invariants and scenarios whose tags or `when` do not match are left out; tags are removed from the rows kept; `BUNDLE.md` lists every option with its question and chosen value, and the left-out IDs under "Not in this build"; a reference to a left-out ID is rewritten to the ID followed by "(not in this build)". Each spec's applicable scenarios are written to `<scope>/<name>/checks/`, and `bundle.json` holds what a program needs: `{root, specs: [{name, version, sha, dir, options, not_in_this_build}]}`. | TestBundleOptions: given `2fa=off`, when resolved, then no row tagged `[2fa: on]` is in the bundle and `BUNDLE.md` lists them as not in this build |
| CMP-13 | The lock remembers the choices. `specfork.lock` entries gain `options: {option: value or list}` with defaults written out; resolving with a lock reuses them; `--set` changes them; `--update` keeps them unless an option or value no longer exists, which is an error naming it. | TestLockOptions: given a lock with `sign-in: [password]`, when resolved with no `--set`, then the bundle is built with `password` only |

## Out of scope

- `provides`/`expects` interface checks (e.g. "something provides `User`"): after real compositions show the need.
- Merging two specs' areas into one file.

## Decisions

- Minimal version selection (Go modules): deterministic, no solver, no surprise upgrades.
- Overrides hold only IDs and new text, so a public spec can override a paid one without leaking it.
- Options are resolved at bundle time, not left for the agent to read as "if you chose…": a row that is not in the bundle cannot be half-built, and the requirement count a person sees is the count the agent gets.
- Options stay few: they pick between rows the spec already has. Changing what a row says is still an override (CMP-4) or a fork.
