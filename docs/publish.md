# Publish a spec

Any public GitHub repo can be a Specfork spec. You keep the repo and the licence; Specfork indexes it and shows it with credit.

## 1. Write it

The repo needs a `README.md` that starts with front matter, and one `specs/*.md` file per area:

```yaml
---
specfork: 1
name: "@your-login/booking"
summary: One line, at most 200 characters.
license: CC-BY-4.0
tags: [saas]
requires:
  "@specfork/auth": "^0.3.0"
overrides:
  "@specfork/auth:AUTH-8": removed
---
```

Each area file has a title, `**Status:**` and `**Prefix:**`, a short purpose, and a requirements table:

```markdown
| ID | Requirement | Verified by |
|---|---|---|
| BOOK-1 | A booking has a start, an end and an organizer. | create without end → rejected |
```

One testable rule per row. `Verified by` is an acceptance check that doesn't depend on a stack: inputs and the expected outcome.

## 2. Check it

```bash
specfork lint .
```

### Optional: cheap-buildable

Specs precise enough for small, cheap models to build are easier to choose and to trust. `specfork lint --cheap .` also checks, per area:

- a `## Data model` section: every entity and field with type, required or not, limits (write `None.` if the area stores nothing);
- an `## Examples` section with worked examples, each as input → exact output;
- every `Verified by` is a `given … when … then …` scenario with concrete values, or a command with its expected result; no `manual`;
- at most 15 rows and 60 lines per area;
- no vague wording in a requirement (`usually`, `reasonable`, `etc`): state the default or behaviour.

This is a mechanical check. Whether a cheap model really builds the spec is measured separately: once builds are recorded, the site and `specfork info` show `builds with: <tier>` (the cheapest model tier that got every acceptance check green, with its cost), or `not yet measured`. Results belong to one version, so a new version starts unmeasured.

### Optional: options, invariants and runnable checks

A spec can go further, so that a program, not only a reader, can tell whether a build is right.

- **Options.** Give an area a `## Options` table (`Option | Question | Values | Default`) and start a requirement that applies only under some answer with a tag: `` `[2fa: on]` ``. Whoever builds chooses with `specfork resolve <name> --set <name>:2fa=off`; the bundle then holds only the requirements that apply.
- **Invariants.** A `## Invariants` table (`ID | Always true | Attacked by`) states what no sequence of actions may break, like "a team always has an owner".
- **Scenarios.** List the actions of the area in a `## Operations` table and write scenarios in `checks/<area>.yaml`. `specfork check --driver "<command>"` plays them against a build through a small driver program and reports which requirements hold.
- **Models.** For an area with real state, `models/<area>.qnt` is a [Quint](https://quint-lang.org) model; `specfork model` searches it for a sequence of actions that breaks an invariant.

`specfork lint` checks whatever of this a spec has. `specfork lint --runnable .` also requires that every requirement and invariant is covered by a scenario under every combination of option values, or is marked `inspect:` for a reviewer. The exact shapes are in [format.md](https://github.com/Specfork/specfork/blob/main/specs/format.md) (FMT-15 to FMT-21).

## 3. Release it

Add the topic `specfork` to the repo, then tag a version:

```bash
git tag v0.1.0 && git push --tags
```

## 4. Claim the name

Names are claimed by pull request: see [Claim a name](claim.md). The site lists the spec within the hour.

## Licences

Specs under an open licence (CC BY, CC0, MIT, Apache-2.0, BSD, ISC, MPL-2.0) are shown in full on the site, with credit. Others are listed with a link to the repo.

## Publish an implementation

Built an app from a spec? Add the topic `specfork-impl` and front matter to its README, and it appears on the spec's page:

```yaml
---
implements: "@specfork/scheduling@0.2.0"
stack: [go, sqlite]
url: https://your-live-app.example
---
```
