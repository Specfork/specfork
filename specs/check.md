# Check

**Status:** Draft · **Prefix:** CHK

## Purpose

Say when a spec counts as proven: its scenarios run against a real build by a program the builder did not write, and its invariants survive a model search. Specfork writes its own specs and proves them this way; the stamps are what a reader can trust.

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHK-1 | The runner plays every scenario in a bundle against a build and reports which requirements hold. `specfork check` ([CLI-19](cli.md)) reads the bundle's `checks/*.yaml` ([FMT-19](format.md)), runs each scenario from a clean state (`reset` first), and marks a row or invariant passed only when every scenario covering it passed. | TestCheckRowsFromScenarios: given row `X-1` covered by two scenarios of which one fails, when checked, then `X-1` is failed |
| CHK-2 | The runner talks to the build through a driver, a small program that turns stack-free operations into whatever the build understands. The runner starts the driver command once, writes one JSON line per step `{"op", "as", "with"}` to its stdin and reads one JSON line back: `{"ok": true, "result": {...}}` or `{"ok": false, "error": "<code>"}`. No answer within 30 s, a line that is not JSON, or the driver exiting → that scenario fails and the runner restarts the driver for the next. | TestDriverProtocol: given a driver that hangs on step 2, when checked, then the scenario fails after 30 s and the next scenario still runs |
| CHK-3 | The driver never sees what the right answer is. Only `op`, `as` and `with` are sent; `expect` stays in the runner, which compares `ok`, `error` and every field named in `expect.result` (other fields are ignored). | TestDriverNoExpect: given a scenario expecting `error: taken`, when its steps are sent, then no line written to the driver contains `taken` |
| CHK-4 | A build that cannot do an operation fails it; nothing is skipped. An `{"ok": false, "error": "unsupported"}` answer fails the scenario unless the scenario expects exactly that error. | TestUnsupportedFails: given a driver answering `unsupported` to `advance_time`, when checked, then every scenario using it fails |
| CHK-5 | Time is moved by the runner, so a 30-day rule is checked in seconds. Scenarios use `advance_time`; a build must offer its driver a way to move its clock, and scenarios never sleep. | TestAdvanceTime: given a scenario advancing 31 days, when run against the reference driver, then it finishes in under 5 s |
| CHK-6 | Every run leaves a record a machine can read. `specfork-check.json`: `{spec, version_sha, options, ran_at, scenarios: [{spec, id, covers, passed, failed_step?, got?, why?}], rows: {passed, failed, inspect, unchecked, total}, failed_rows?, unchecked_rows?}`; IDs are global; rows marked `inspect:` ([FMT-21](format.md)) are counted under `inspect` and rows no scenario covers under `unchecked`, never as passed. | TestCheckJSON: given 3 rows of which 1 is `inspect:` and 2 pass, when checked, then `rows` is `{passed: 2, failed: 0, inspect: 1, unchecked: 0, total: 3}` |
| CHK-7 | (Draft) Stamp `checkable`: the spec passes `specfork lint --runnable` ([CLI-21](cli.md)) at that commit. | TestStampCheckable: given a spec failing FMT-21, when stamps are computed, then `checkable` is absent |
| CHK-8 | (Draft) Stamp `model-checked`: every invariant attacked by `model` holds under `specfork model` ([CLI-20](cli.md)) at that commit, run in the spec repo's CI; the stamp carries the bound searched (users, steps) as the model states it. | TestStampModel: given a model run with one broken invariant, when stamps are computed, then `model-checked` is absent |
| CHK-9 | (Draft) Stamp `built`: at least one build made from the bundle alone passed every row. A build counts when an agent started in an empty workspace with only the bundle, the runner (not the agent's own tests) produced `rows.failed == 0` with `rows.passed > 0`, and the record is in `builds.json` ([IDX-10](index.md)) with `checks_passed`/`checks_total` taken from `rows.passed`/`rows.total − rows.inspect` (so a row with no scenario counts against the build) and the `options` used. | TestStampBuilt: given a build record with `rows.failed` 1, when stamps are computed, then `built` is absent |
| CHK-10 | (Draft) Stamps belong to one exact text. They are keyed by commit SHA and option values; a new version, or options nobody has built with, shows "not yet measured", never a stamp carried over. | TestStampsPerSha: given `built` at version 0.3.0 and a new 0.4.0, when stamps are computed for 0.4.0, then there are none |
| CHK-11 | The same rules apply to every spec, Specfork's own included; a spec nobody has checked is listed without stamps and stays resolvable. | TestNoStampStillResolves: given a spec with no stamps, when resolved, then the bundle is written |

## Out of scope

- Computing stamps: CHK-7..10 say what each stamp means, and no command computes them yet; the runner, the model check and `lint --runnable` produce what they will be computed from.
- Showing stamps on the site and in `index.json`: follows with the site change; [IDX-11..12](index.md) already carry `builds_with`.
- Running builds: nothing here starts one. Each build costs model spend and begins only when Majid says ([IDX](index.md)).
- Checks a program cannot observe from outside (hash formats, wording, visual layout): they stay `inspect:` rows.
- Proofs about a build's source code.

## Decisions

- A driver per build instead of fixing an HTTP API in every spec: specs stay stack-free ([FMT](format.md) decision), and the same scenarios check a web app, a CLI or a desktop app.
- The builder writes the driver, so it could cheat by answering from its own logic instead of the app. CHK-3 removes the cheap way (it never sees expected answers), and a driver that re-implements the rules is itself an implementation of them. Reviewing the driver is part of accepting a build; it should be a few lines per operation.
- The agent's own tests do not count for `built`: a builder that writes both the code and its tests grades its own work. The first rebuild (`scheduling-rebuild`) had a test per requirement and still surfaced 41 gaps only because a person read its findings.
- Three stamps instead of one score: each says one checkable thing (the text is complete, its rules do not contradict, someone built it), and a spec can honestly have some and not others.
- `model-checked` states its bound: an exhaustive search for 3 users and 8 steps is evidence, not a proof for every size.
