# Format

**Status:** Live · **Prefix:** FMT

## Purpose

What makes a GitHub repo a Specfork spec, and how it describes itself.

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| FMT-1 | A spec repo has the GitHub topic `specfork` and a root `README.md` whose YAML front matter has `specfork: 1`. | TestFrontMatterSchema, TestUnclaimed |
| FMT-2 | Front matter fields: `name` (required, `@scope/name`, `[a-z0-9-]`, ≤ 64 chars), `summary` (required, ≤ 200 chars), `license` (required, SPDX id), `requires` (map name → range), `base` (`{spec: name@version, relation: fork\|extends}`), `derived_from` (`{repo, commit, url, license}`), `overrides` (map global ID → `removed` or replacement text), `tags` (≤ 5, each `[a-z0-9-]`, ≤ 24 chars; e.g. `saas`, `personal`, `desktop`, `base`). Unknown fields → lint warning. | TestFrontMatterSchema, TestLintAreas, TestLintTags |
| FMT-3 | Requirements live in `specs/*.md`, one area per file, each with `**Status:**`, `**Prefix:**`, and a table `ID \| Requirement \| Verified by`. | TestLintAreas |
| FMT-4 | IDs are `PREFIX-n`; prefixes unique within a repo; IDs unique within a repo; never reused; a dropped row says `Removed`. | TestLintAreas |
| FMT-5 | `Verified by` is a stack-free acceptance check: inputs → expected outcome, a scenario name, or `manual: <what to look at>`. Never empty. | TestLintAreas, TestLintVerifiedByRequired |
| FMT-6 | A version is a git tag `vMAJOR.MINOR.PATCH` (semver); the index stores tag + commit SHA. Untagged repos resolve only as `@head`. | TestFieldsRead |
| FMT-7 | Global requirement ID = `name:ID`, e.g. `@specfork/auth:AUTH-3`. | TestBundleLayoutAndRewrite |
| FMT-8 | An implementation repo has topic `specfork-impl` and README front matter `implements: name@version`, `stack: [..]`, optional `url` (live deployment). The spec never lists its implementations. | TestDetectImplRepo, TestImplAttach |
| FMT-9 | References to another spec are global IDs in backticks (`` `@specfork/teams:TEAM-5` ``) or the bare name; never relative paths across repos. | TestLintAreas |
| FMT-10 | (Draft) Cheap-buildable: an area that stores or exchanges data has a `## Data model` section listing every entity with each field's type, whether required, and its limits. | TestLintCheapDataModel |
| FMT-11 | (Draft) Cheap-buildable: an area has a `## Examples` section with at least one worked example per non-trivial row group: concrete input values → exact expected output. | TestLintCheapExamples |
| FMT-12 | (Draft) Cheap-buildable: every `Verified by` is an executable scenario (`given … when … then …` with concrete values, or a command with expected exit code/output); `manual:` is not allowed. | TestLintCheapExecutable |
| FMT-13 | (Draft) Cheap-buildable: an area has ≤ 15 rows and ≤ 60 lines; larger areas are split. | TestLintCheapSize |
| FMT-14 | (Draft) Cheap-buildable: every optional field, limit, ordering and error case states its default or behaviour in the row or data model; none is left to the builder's judgement. | TestLintCheapDefaults |
| FMT-15 | A spec can offer choices, each asked as one plain question. An area may have a `## Options` section with a table `Option \| Question \| Values \| Default`: `Option` is `[a-z0-9-]`, ≤ 24 chars, unique within the repo; `Question` is one sentence a non-programmer can answer, ending in `?`; `Values` is `one of: a, b` (exactly one) or `any of: a, b` (one or more), each value `[a-z0-9-]`; `Default` is one of the values (a comma list for `any of`). | TestLintOptions: given `Values` `one of: on, off` and `Default` `maybe`, when linted, then error FMT-15 |
| FMT-16 | A requirement that applies only under some choice says so at its start. A Requirement cell may begin with tags in backticks: `` `[option: value]` `` for this spec's option, `` `[@scope/name option: value]` `` for an option of a spec in `requires`; `value` may be `a or b`. The row applies only when every tag matches the chosen values (for `any of`, when the value is among those chosen). Untagged rows always apply. A tag naming an unknown option or value → error. | TestLintOptionTags: given a row tagged `[sign-in: fax]` and no such value, when linted, then error FMT-16 |
| FMT-17 | A row must not silently depend on a row that may be absent. When a row references a tagged row by ID and does not carry tags that imply the referenced row applies, lint warns and names both IDs; `--runnable` ([CLI-21](cli.md)) turns the warning into an error. The same holds for a scenario ([FMT-19](format.md)) that covers a tagged row without a `when` that implies it. | TestLintOptionRefs: given untagged `X-1` citing `X-2` tagged `[2fa: on]`, when linted, then a warning names `X-1` and `X-2` |
| FMT-18 | An area can state what must always be true, whatever sequence of actions happens. A `## Invariants` section has a table `ID \| Always true \| Attacked by`: IDs are `PREFIX-In` (`TEAM-I1`), never reused; cells may carry FMT-16 tags; `Attacked by` lists one or more scenario ids ([FMT-19](format.md)), the word `model` ([FMT-20](format.md)), or both; never empty. | TestLintInvariants: given an invariant with an empty `Attacked by`, when linted, then error FMT-18 |
| FMT-19 | Checks can be run by a program, not only read by a person. An area may have a `## Operations` section, a table `Operation \| Inputs \| Result \| Errors` of stack-free actions (`sign_up`, `invite`), and a file `checks/<area>.yaml`: a list of scenarios `{id, covers: [IDs], when?: {option: value}, steps: [{do, name?, as?, with?, expect}]}`. A `when` key is an option of this spec, or `@scope/name:option` for a spec in `requires`; its value is one value or a list of which any may be chosen. `do` names an operation declared in this spec, in a spec it requires, or a reserved one (`reset`, `advance_time` with `seconds`); `expect` is `{ok: true, result?: {...}}` or `{error: code}`; a `with` value `$name.field` reuses an earlier step's result, where a step's name is its `name` or, when unique in the scenario, its `do`; `as` names the acting person. Scenario ids are `[a-z0-9-]`, unique within the repo. `lint` sees one repo: an operation it cannot find is an error in a spec without `requires` and a warning otherwise; `resolve`, with every spec at hand, makes it an error. | TestLintScenarios: given a step with `do: fly` and no such operation, when linted, then error FMT-19 |
| FMT-20 | A stateful area can ship a small model that a tool searches for a sequence of actions breaking an invariant. `models/<area>.qnt` is a Quint module; every invariant whose `Attacked by` says `model` has a Quint invariant of the same ID with `-` written as `_` (`TEAM_I1`); the model's header comment lists, per action, the row IDs it models, and states the size searched on a line `// bound: users=3, steps=8` (`steps` is passed to the tool; without it 10). A missing or misnamed invariant → error. | TestLintModels: given `TEAM-I1` attacked by `model` and no `TEAM_I1` in `models/teams.qnt`, when linted, then error FMT-20 |
| FMT-21 | Runnable profile: every applicable row and invariant is covered by at least one scenario, for every combination of option values, or its `Verified by` starts with `inspect:` and says what a reviewer looks at (stored hash format, wording on a page). `manual:` is not allowed. | TestLintRunnableCoverage: given row `X-3` in no scenario's `covers` and not `inspect:`, when linted with `--runnable`, then error FMT-21 names `X-3` |

## Out of scope

- Mandatory depth rules for all specs: FMT-10..14 apply only to specs that opt in (lint profile, see Decisions).
- Non-GitHub hosts.
- Proving that a build's code matches the spec (Dafny, Lean, Verus): builds come in any stack; [CHK](check.md) checks behaviour instead.
- Models for areas without real state (screens, export formats): FMT-20 is optional per area.

## Decisions

- Front matter in README, not a separate manifest: one file fewer, and people read the README (Hugging Face model cards).
- Children declare parents (`base`, `implements`); the index inverts the links. No author maintains a list.
- FMT-10..14 are a separate lint profile ("cheap-buildable"), checked per spec and reported as pass/fail, not forced on every spec: existing seeds and hand-written specs stay valid. Rules 12 and 14 are partly judgement; the lint checks the mechanical part (no `manual:`, sections present, size, scenario shape), and build results ([IDX-10](index.md)) are the real test.
- Stack-free still holds: examples and scenarios use values and behaviour, never frameworks, languages or file layouts.
- Areas reuse this repo's own spec format, so a spec repo looks like any `specs/` folder.
- Options are tags at the start of a row, not a fourth column or a separate mapping table: the condition sits next to the rule it limits, the three-column table every tool reads stays, and a bundle can drop a row without consulting another file.
- Questions are written for people who do not program ("How do people sign in?"), because the options are what a non-technical builder actually decides; the values and tags are for tools.
- Invariants are separate from requirements: a requirement says what one action does, an invariant says what no sequence of actions may ever break. A 3-user model of `@specfork/teams` showed why: every row's own check passed while "invite a second owner, then leave" left a team with no owner.
- Scenarios live in YAML next to the area, not in the `Verified by` cell: the cell stays one readable line (FMT-12), the file holds what a runner needs. `covers` ties them together and FMT-21 keeps them complete.
- Quint for models: readable by programmers who have never seen TLA+, one npm package, simulation and exhaustive checking from the same file. The format names one tool so a stamp means the same thing for every spec.
- Three opt-in profiles, each adding to the one before: base (FMT-1..9), cheap-buildable (FMT-10..14), runnable (FMT-15..21). Specfork's own `@specfork` specs aim for runnable; nobody else's spec is forced.
