package spec

import (
	"strings"
	"testing"
)

const optArea = `# Doors

**Status:** Draft · **Prefix:** X

## Options

| Option | Question | Values | Default |
|---|---|---|---|
| 2fa | Can people add a second step? | one of: on, off | on |
| sign-in | How do people sign in? | any of: password, link | password, link |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| X-1 | Anyone can sign up. | given nobody, when ann signs up, then ann exists |
| X-2 | ` + "`[2fa: on]`" + ` A code is asked after the first step. | given 2FA on, when ann signs in, then a code is asked |
| X-3 | ` + "`[sign-in: password]`" + ` Passwords are at least 10 chars. | inspect: the stored hash is argon2id |

## Invariants

| ID | Always true | Attacked by |
|---|---|---|
| X-I1 | Nobody is signed in without an account. | no-ghosts |

## Operations

| Operation | Inputs | Result | Errors |
|---|---|---|---|
| sign_up | email | user_id | ` + "`taken`" + ` |
| sign_in | email | session | ` + "`bad_credentials`" + ` |
`

const optChecks = `- id: no-ghosts
  covers: [X-I1, X-1]
  steps:
    - {do: sign_in, with: {email: a@x.test}, expect: {error: bad_credentials}}
    - {do: sign_up, with: {email: a@x.test}, expect: {ok: true}}
- id: code-asked
  covers: [X-2]
  when: {2fa: "on"}
  steps:
    - {do: sign_up, with: {email: a@x.test}, expect: {ok: true}}
    - {do: sign_in, with: {email: a@x.test, user: $sign_up.user_id}, expect: {ok: true}}
`

const optReadme = "---\nspecfork: 1\nname: \"@x/doors\"\nsummary: Doors.\nlicense: MIT\n---\n# Doors\n"

func optRepo(area, checks string) Repo {
	r := Repo{Readme: []byte(optReadme), Areas: []Area{ParseArea("specs/doors.md", []byte(area))}, Checks: map[string][]byte{}, Models: map[string][]byte{}}
	if checks != "" {
		r.Checks["checks/doors.yaml"] = []byte(checks)
	}
	return r
}

func rules(issues []Issue) string {
	var out []string
	for _, i := range issues {
		out = append(out, i.String())
	}
	return strings.Join(out, "\n")
}

func wantIssue(t *testing.T, got string, parts ...string) {
	t.Helper()
	for _, line := range strings.Split(got, "\n") {
		all := true
		for _, p := range parts {
			all = all && strings.Contains(line, p)
		}
		if all {
			return
		}
	}
	t.Errorf("no issue with %q in:\n%s", parts, got)
}

func TestOptionsClean(t *testing.T) {
	r := optRepo(optArea, optChecks)
	if got := rules(Lint(r)); got != "" {
		t.Fatalf("clean spec has issues:\n%s", got)
	}
	if got := rules(LintRunnable(r)); got != "" {
		t.Fatalf("runnable:\n%s", got)
	}
	a := r.Areas[0]
	if len(a.Options) != 2 || !a.Options[1].Many || len(a.Rows[1].Tags) != 1 || a.Rows[1].Text != "A code is asked after the first step." {
		t.Fatalf("parsed %+v / %+v", a.Options, a.Rows[1])
	}
}

// FMT-15
func TestLintOptions(t *testing.T) {
	got := rules(Lint(optRepo(strings.Replace(optArea, "one of: on, off | on |", "one of: on, off | maybe |", 1), optChecks)))
	wantIssue(t, got, "error FMT-15", `Default "maybe"`)
	got = rules(Lint(optRepo(strings.Replace(optArea, "Can people add a second step?", "Second step", 1), optChecks)))
	wantIssue(t, got, "error FMT-15", "ending in `?`")
	got = rules(Lint(optRepo(strings.Replace(optArea, "one of: on, off | on |", "on or off | on |", 1), optChecks)))
	wantIssue(t, got, "error FMT-15", "Values must be")
}

// FMT-16
func TestLintOptionTags(t *testing.T) {
	got := rules(Lint(optRepo(strings.Replace(optArea, "`[sign-in: password]`", "`[sign-in: fax]`", 1), optChecks)))
	wantIssue(t, got, "error FMT-16", "X-3", `"fax"`)
	got = rules(Lint(optRepo(strings.Replace(optArea, "`[2fa: on]`", "`[@x/auth 2fa: on]`", 1), optChecks)))
	wantIssue(t, got, "error FMT-16", "@x/auth is not in `requires`")
	tags, rest := ParseTags("`[@x/auth 2fa: on]` `[sign-in: password or link]` Text `[a-z]`.")
	if len(tags) != 2 || tags[0].Key() != "@x/auth:2fa" || len(tags[1].Values) != 2 || rest != "Text `[a-z]`." {
		t.Fatalf("tags %+v rest %q", tags, rest)
	}
	c := Choices{"sign-in": {"link"}, "@x/auth:2fa": {"off"}}
	if Applies(tags, c) || !Applies(tags[1:], c) {
		t.Fatal("Applies is wrong")
	}
}

// FMT-17
func TestLintOptionRefs(t *testing.T) {
	area := strings.Replace(optArea, "Anyone can sign up.", "Anyone can sign up; then X-2 applies.", 1)
	got := rules(Lint(optRepo(area, optChecks)))
	wantIssue(t, got, "warning FMT-17", "X-1", "X-2")
	wantIssue(t, rules(LintRunnable(optRepo(area, optChecks))), "error FMT-17", "X-1", "X-2")
	// A scenario covering a tagged row needs a matching `when`.
	got = rules(Lint(optRepo(optArea, strings.Replace(optChecks, "  when: {2fa: \"on\"}\n", "", 1))))
	wantIssue(t, got, "warning FMT-17", "code-asked", "X-2")
}

// FMT-18
func TestLintInvariants(t *testing.T) {
	got := rules(Lint(optRepo(strings.Replace(optArea, "| no-ghosts |", "| |", 1), optChecks)))
	wantIssue(t, got, "error FMT-18", "X-I1", "empty Attacked by")
	got = rules(Lint(optRepo(strings.Replace(optArea, "| no-ghosts |", "| nope |", 1), optChecks)))
	wantIssue(t, got, "error FMT-18", `"nope"`)
	got = rules(Lint(optRepo(strings.Replace(optArea, "| X-I1 |", "| X-9 |", 1), optChecks)))
	wantIssue(t, got, "error FMT-18", "PREFIX-In")
}

// FMT-19
func TestLintScenarios(t *testing.T) {
	got := rules(Lint(optRepo(optArea, strings.Replace(optChecks, "do: sign_in, with: {email: a@x.test}", "do: fly, with: {}", 1))))
	wantIssue(t, got, "error FMT-19", `"fly"`)
	got = rules(Lint(optRepo(optArea, strings.Replace(optChecks, "$sign_up.user_id", "$nobody.user_id", 1))))
	wantIssue(t, got, "error FMT-19", "$nobody.user_id")
	got = rules(Lint(optRepo(optArea, strings.Replace(optChecks, "covers: [X-2]", "covers: [X-77]", 1))))
	wantIssue(t, got, "error FMT-19", "X-77")
	got = rules(Lint(optRepo(optArea, strings.Replace(optChecks, "expect: {error: bad_credentials}", "expect: {}", 1))))
	wantIssue(t, got, "error FMT-19", "`expect` must be")
	got = rules(Lint(optRepo(optArea, strings.Replace(optChecks, "id: code-asked", "id: no-ghosts", 1))))
	wantIssue(t, got, "error FMT-19", "also used")
}

// FMT-20
func TestLintModels(t *testing.T) {
	area := strings.Replace(optArea, "| no-ghosts |", "| no-ghosts, model |", 1)
	r := optRepo(area, optChecks)
	wantIssue(t, rules(Lint(r)), "error FMT-20", "X-I1", "models/doors.qnt does not exist")
	r.Models["models/doors.qnt"] = []byte("module doors {\n  val X_I2 = true\n}\n")
	wantIssue(t, rules(Lint(r)), "error FMT-20", "no invariant named X_I1")
	r.Models["models/doors.qnt"] = []byte("module doors {\n  val X_I1 = true\n}\n")
	if got := rules(Lint(r)); got != "" {
		t.Fatalf("model present, still:\n%s", got)
	}
}

// FMT-21
func TestLintRunnableCoverage(t *testing.T) {
	// X-3 is `inspect:`; make it an ordinary row with no scenario.
	area := strings.Replace(optArea, "inspect: the stored hash is argon2id", "given a 9-char password, when ann signs up, then `too_short`", 1)
	wantIssue(t, rules(LintRunnable(optRepo(area, optChecks))), "error FMT-21", "X-3", "covered by no scenario")
	// A scenario that runs only under one value leaves the others uncovered.
	checks := strings.Replace(optChecks, "  covers: [X-I1, X-1]\n", "  covers: [X-I1, X-1]\n  when: {sign-in: link}\n", 1)
	wantIssue(t, rules(LintRunnable(optRepo(optArea, checks))), "error FMT-21", "X-1 has no scenario when", "sign-in=password")
	wantIssue(t, rules(LintRunnable(optRepo(optArea, ""))), "error FMT-21", "no checks/*.yaml")
}
