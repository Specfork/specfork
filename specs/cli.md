# CLI

**Status:** Live · **Prefix:** CLI

## Purpose

`specfork`, for people and agents.

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CLI-1 | `specfork search <query>` prints matching names, summary, latest version, stars, implementation count; `--json` for machines. Matches name and summary, case-insensitive, all words. | TestSearch |
| CLI-2 | `specfork info <name>` prints versions, requires, required-by, implementations with live URLs, licence, attribution; `--json`. | TestInfo |
| CLI-3 | `specfork resolve <name>[@range] [--out dir]` writes the bundle ([CMP-7](compose.md)) and `specfork.lock` in the current directory; default out `./specfork-bundle`. | TestResolve |
| CLI-4 | `specfork lint [dir]` checks [FMT-1..5, FMT-9](format.md) on a local spec repo; exit 1 on errors; warnings don't fail. | TestLint |
| CLI-5 | The index is fetched from `https://specfork.dev/index.json` (overridable by `SPECFORK_INDEX`, a URL or file path), cached in the user cache dir for 10 minutes. | TestIndexFetch |
| CLI-6 | Spec files are fetched from `raw.githubusercontent.com` at the resolved commit SHA; no API calls, no token needed. | TestFetchBySHA |
| CLI-7 | Written in Go, no cgo; `go install github.com/specfork/specfork/cmd/specfork@latest` always works (other ways to install: CLI-12..15). | CI: `go build ./...` with `CGO_ENABLED=0` |
| CLI-8 | `specfork mcp` runs the MCP server on stdio ([MCP](mcp.md)). | TestMCPTools |
| CLI-9 | Exit codes: 0 ok, 1 lint errors or not found, 2 usage error, 3 network or index error. | TestExitCodes |
| CLI-10 | Releases are versioned: release-please opens a release PR from Conventional Commits; merging it creates the `v*` tag, `CHANGELOG.md` and a GitHub release. The release workflow approves the CI runs GitHub holds on its release PR (MajidBabaeifar/ci REPO-5), so the PR gets `ci-ok`. | manual: merge a release PR, check tag and release |
| CLI-11 | Each GitHub release has static binaries (`CGO_ENABLED=0`) for linux, darwin and windows on amd64 and arm64, a `checksums.txt` (SHA-256) and GitHub build-provenance attestations. | CI: release workflow; manual: `gh attestation verify` on one asset |
| CLI-12 | `npx specfork <args>` and `npm i -g specfork` run the matching prebuilt binary: the `specfork` package depends optionally on `@specfork/cli-<os>-<arch>` packages (one per CLI-11 target), a small launcher picks the one for the host and passes arguments, stdin, stdout and exit code through; no postinstall script, no download at install or run time. | TestNpmLauncher; CI: `npm pack` of every package, run `--version` on the host one |
| CLI-13 | All npm packages carry the release version and are published from the release workflow with npm trusted publishing (OIDC, provenance on), with no stored npm token; platform packages go first, `specfork` last. npm stages each upload, and a version goes live only when the owner approves it on npmjs.com with 2FA (platform packages first, `specfork` last), so a green release job means staged, not live. | CI: release workflow; manual: `npm view specfork dist.attestations` |
| CLI-14 | `brew install specfork/tap/specfork` installs the release binary from `Specfork/homebrew-tap`; each release updates the formula (version, URLs, SHA-256) automatically. | CI: tap update step; manual: `brew install` on macOS and Linux |
| CLI-15 | `install.sh` detects OS and architecture, downloads the matching CLI-11 asset, refuses to install unless its SHA-256 matches `checksums.txt`, installs to `$SPECFORK_INSTALL` or `~/.local/bin`, never uses `sudo`, and prints how to add the directory to `PATH` when it is missing. `SPECFORK_VERSION` pins a release; default is the latest. | TestInstallScript (sh, fake release server): ok, bad checksum, unsupported OS, custom dir |
| CLI-16 | `specfork --version` prints the release version (`dev` for a source build) and exits 0. | TestVersion |
| CLI-17 | `specfork add <name>[@range] [--out dir]` is an alias of `specfork resolve` with identical flags, output and exit codes; `resolve` stays. | TestAddAlias |
| CLI-18 | `resolve` and `add` take `--set <spec>:<option>=<value>` ([CMP-10](compose.md)); `specfork info <name>` lists each option with its question, values and default; `--json` includes them. | TestInfoOptions: given a spec with option `2fa`, when `specfork info` runs, then the output has its question and default |
| CLI-19 | `specfork check [bundle-dir] --driver "<command>"` runs the bundle's scenarios against a build ([CHK](check.md)), prints one line per scenario and a row total, and writes `specfork-check.json` (`--out` to change the path). `bundle-dir` defaults to `./specfork-bundle`; the driver command is split into words, quotes group. Exit 0 no scenario failed, 1 a scenario failed or the bundle has none, 2 usage error or not a bundle, 3 the driver cannot be started. | TestCheckExitCodes: given a driver that fails one scenario, when checked, then exit 1 and the scenario id is printed |
| CLI-20 | `specfork model [dir]` checks every invariant attacked by `model` ([FMT-18](format.md)) with `quint verify --invariant=<NAME> --max-steps=<steps>` (`quint` from `PATH`) and prints, for a broken invariant, the sequence of actions quint found. Exit 0 all hold, 1 one is broken, 3 `quint` is missing. | TestModelExitCodes: given a model whose `TEAM_I1` can be broken, when checked, then exit 1 and the action sequence is printed |
| CLI-21 | `specfork lint --runnable` checks [FMT-15..21](format.md) on top of `--cheap`; without the flag, FMT-15..20 are checked only for sections and files that exist. | TestLintRunnable: given a spec with no `checks/` folder, when linted with `--runnable`, then error FMT-21 |

## Out of scope

- `specfork claim` (opens the registry PR).
- Scoop, winget and homebrew-core: later; the npm package covers Windows for now.

## Decisions

- Fetch by SHA, not tag: tags can be moved; SHAs can't.
- Go, not TypeScript: one static binary, installable from GitHub with no package-registry account; the crawler and MCP server share the same code. Packaging (npm, brew, curl) only changes how the binary is delivered.
- Per-platform npm packages, not a postinstall download: works with `--ignore-scripts`, offline caches and locked-down CI.
- Release workflows are synced copies of the ones in `ci` (public repo).
- Versions start at 0.1.0 and stay below 1.0 until the CLI is declared stable; below 1.0 a breaking change bumps the minor version (release-please `bump-minor-pre-major`). The first release is pinned with a `Release-As: 0.1.0` footer, because release-please otherwise read the SpecHub rename as a reason for 1.0.0.
