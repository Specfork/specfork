package resolve

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/specfork/specfork/internal/index"
)

const authArea = `# Auth

**Status:** Draft · **Prefix:** AUTH

## Options

| Option | Question | Values | Default |
|---|---|---|---|
| 2fa | Can people add a second step? | one of: on, off | on |
| sign-in | How do people sign in? | any of: password, link | password, link |
| signup | Who can sign up? | one of: anyone, owner-only | anyone |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| AUTH-1 | Anyone can sign up. With 2FA see [AUTH-2](auth.md) and AUTH-2. | ok |
| AUTH-2 | ` + "`[2fa: on]`" + ` A code is asked after the first step. | ok |
| AUTH-3 | ` + "`[sign-in: password]`" + ` Passwords are at least 10 chars. | inspect: hash |
| AUTH-4 | ` + "`[sign-in: link]`" + ` A link is sent by email. | ok |

## Invariants

| ID | Always true | Attacked by |
|---|---|---|
| AUTH-I1 | ` + "`[2fa: on]`" + ` No session without a code. | code-asked |

## Operations

| Operation | Inputs | Result | Errors |
|---|---|---|---|
| sign_up | email | user_id | taken |
`

const authChecks = `# scenarios
- id: signs-up
  covers: [AUTH-1]
  steps:
    - {do: sign_up, with: {email: a@x.test}, expect: {ok: true}}
- id: code-asked
  covers: [AUTH-I1, AUTH-2]
  when: {2fa: "on"}
  steps:
    - {do: sign_up, with: {email: a@x.test}, expect: {ok: true}}
`

const teamArea = `# Teams

**Status:** Draft · **Prefix:** TEAM

| ID | Requirement | Verified by |
|---|---|---|
| TEAM-1 | Teams exist. | ok |
| TEAM-2 | ` + "`[@x/auth 2fa: on]`" + ` A team can require 2FA, see ` + "`@x/auth:AUTH-2`" + `. | ok |

## Operations

| Operation | Inputs | Result | Errors |
|---|---|---|---|
| create_team | name | team_id | taken |
`

const teamChecks = `- id: makes-team
  covers: [TEAM-1]
  steps:
    - {do: sign_up, with: {email: a@x.test}, expect: {ok: true}}
    - {do: create_team, with: {name: Acme}, expect: {ok: true}}
`

// files writes a spec repo from path → content and returns its repo name.
func (f *fx) files(t *testing.T, name, frontMatter string, files map[string]string) string {
	t.Helper()
	repo := "o/" + strings.ReplaceAll(strings.TrimPrefix(name, "@"), "/", "-") + "-" + filepath.Base(t.TempDir())
	d := filepath.Join(t.TempDir(), "r")
	files["README.md"] = "---\nspecfork: 1\nname: \"" + name + "\"\n" + frontMatter + "---\n# " + name + "\n"
	for p, c := range files {
		os.MkdirAll(filepath.Dir(filepath.Join(d, p)), 0o755)
		os.WriteFile(filepath.Join(d, p), []byte(c), 0o644)
	}
	f.dir[repo] = d
	return repo
}

func optVer(v string, req map[string]string, area string, checks ...string) index.Version {
	return index.Version{Version: v, SHA: "sha-" + v, Snapshot: index.Snapshot{Requires: req, Files: []string{area}, Checks: checks}}
}

// authTeams is @x/teams requiring @x/auth, both with scenarios.
func authTeams(t *testing.T) *fx {
	f := newFx()
	ra := f.files(t, "@x/auth", "", map[string]string{"specs/auth.md": authArea, "checks/auth.yaml": authChecks})
	rt := f.files(t, "@x/teams", "", map[string]string{"specs/teams.md": teamArea, "checks/teams.yaml": teamChecks})
	f.spec("@x/auth", ra, optVer("0.1.0", nil, "specs/auth.md", "checks/auth.yaml"))
	f.spec("@x/teams", rt, optVer("0.1.0", map[string]string{"@x/auth": "^0.1"}, "specs/teams.md", "checks/teams.yaml"))
	return f
}

func buildWith(t *testing.T, f *fx, root string, bo BuildOptions) (*Bundle, error) {
	t.Helper()
	sel, err := Select(f.ix, root, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	return Build(sel, f.dir, bo)
}

// CMP-10
func TestOptionsSet(t *testing.T) {
	f := authTeams(t)
	for set, want := range map[string]string{
		"@x/auth:sign-in=fax":      `"fax"`,
		"@x/auth:colour=red":       `no option "colour"`,
		"@x/nobody:2fa=on":         "@x/nobody is not part of this bundle",
		"@x/auth:2fa=on,off":       "exactly one value",
		"@x/auth:sign-in=":         "at least one value",
		"2fa=off":                  "want <spec>:<option>=<value>",
		"@x/auth:sign-in=password": "",
	} {
		_, err := buildWith(t, f, "@x/teams", BuildOptions{Set: []string{set}})
		var oe *OptionError
		switch {
		case want == "" && err != nil:
			t.Errorf("--set %s: %v", set, err)
		case want != "" && (!errors.As(err, &oe) || !strings.Contains(err.Error(), want)):
			t.Errorf("--set %s: got %v, want an option error with %q", set, err, want)
		}
	}
}

// CMP-11
func TestOptionsFixed(t *testing.T) {
	f := authTeams(t)
	ra := f.files(t, "@x/a", "options:\n  \"@x/auth\":\n    signup: owner-only\n", map[string]string{"specs/a.md": "# A\n\n**Status:** Draft · **Prefix:** A\n\n| ID | Requirement | Verified by |\n|---|---|---|\n| A-1 | a | ok |\n"})
	rb := f.files(t, "@x/b", "options:\n  \"@x/auth\":\n    signup: anyone\n", map[string]string{"specs/b.md": "# B\n\n**Status:** Draft · **Prefix:** B\n\n| ID | Requirement | Verified by |\n|---|---|---|\n| B-1 | b | ok |\n"})
	req := map[string]string{"@x/auth": "^0.1"}
	f.spec("@x/a", ra, optVer("0.1.0", req, "specs/a.md"))
	f.spec("@x/b", rb, optVer("0.1.0", req, "specs/b.md"))
	both := map[string]string{"@x/a": "^0.1", "@x/b": "^0.1"}
	plain := map[string]string{"specs/r.md": "# R\n\n**Status:** Draft · **Prefix:** R\n\n| ID | Requirement | Verified by |\n|---|---|---|\n| R-1 | r | ok |\n"}
	rr := f.files(t, "@x/root", "", plain)
	f.spec("@x/root", rr, optVer("0.1.0", both, "specs/r.md"))
	if _, err := buildWith(t, f, "@x/root", BuildOptions{}); err == nil || !strings.Contains(err.Error(), "@x/a and @x/b fix @x/auth:signup") {
		t.Fatalf("conflict: %v", err)
	}
	// The root wins.
	rw := f.files(t, "@x/wins", "options:\n  \"@x/auth\":\n    signup: owner-only\n", map[string]string{"specs/r.md": plain["specs/r.md"]})
	f.spec("@x/wins", rw, optVer("0.1.0", both, "specs/r.md"))
	b, err := buildWith(t, f, "@x/wins", BuildOptions{})
	if err != nil || b.Options["@x/auth"]["signup"].Values[0] != "owner-only" {
		t.Fatalf("root wins: %v %+v", err, b)
	}
	// --set against a fixed option names the spec that fixes it.
	_, err = buildWith(t, f, "@x/a", BuildOptions{Set: []string{"@x/auth:signup=anyone"}})
	var oe *OptionError
	if !errors.As(err, &oe) || !strings.Contains(err.Error(), "@x/a fixes @x/auth:signup") {
		t.Fatalf("set against fixed: %v", err)
	}
}

// CMP-12
func TestBundleOptions(t *testing.T) {
	f := authTeams(t)
	b, err := buildWith(t, f, "@x/teams", BuildOptions{Set: []string{"@x/auth:2fa=off", "@x/auth:sign-in=link"}})
	if err != nil {
		t.Fatal(err)
	}
	auth := string(b.Files["x/auth/specs/auth.md"])
	for _, gone := range []string{"| @x/auth:AUTH-2 |", "| @x/auth:AUTH-3 |", "| @x/auth:AUTH-I1 |", "`[sign-in: link]`"} {
		if strings.Contains(auth, gone) {
			t.Errorf("auth area still has %q:\n%s", gone, auth)
		}
	}
	for _, kept := range []string{
		"| @x/auth:AUTH-1 | Anyone can sign up. With 2FA see @x/auth:AUTH-2 (not in this build) and AUTH-2 (not in this build). | ok |",
		"| @x/auth:AUTH-4 | A link is sent by email. | ok |",
	} {
		if !strings.Contains(auth, kept) {
			t.Errorf("auth area lacks %q:\n%s", kept, auth)
		}
	}
	teams := string(b.Files["x/teams/specs/teams.md"])
	if strings.Contains(teams, "TEAM-2") || !strings.Contains(teams, "| @x/teams:TEAM-1 |") {
		t.Errorf("a row tagged on another spec's option must go:\n%s", teams)
	}
	md := string(b.Files["BUNDLE.md"])
	for _, want := range []string{
		"| @x/auth | 2fa | Can people add a second step? | off |",
		"| @x/auth | sign-in | How do people sign in? | link |",
		"## Not in this build",
		"- @x/auth: AUTH-2, AUTH-3, AUTH-I1",
		"- @x/teams: TEAM-2",
		"`x/auth/checks/auth.yaml`",
	} {
		if !strings.Contains(md, want) {
			t.Errorf("BUNDLE.md lacks %q:\n%s", want, md)
		}
	}
	checks := string(b.Files["x/auth/checks/auth.yaml"])
	if !strings.Contains(checks, "signs-up") || strings.Contains(checks, "code-asked") {
		t.Errorf("scenarios not filtered:\n%s", checks)
	}
	var man Manifest
	if err := json.Unmarshal(b.Files[ManifestFile], &man); err != nil || man.Root != "@x/teams" || len(man.Specs) != 2 ||
		man.Specs[0].Options["2fa"].Values[0] != "off" || strings.Join(man.Specs[0].Left, ",") != "AUTH-2,AUTH-3,AUTH-I1" {
		t.Fatalf("manifest %v %+v", err, man)
	}
	if strings.Contains(b.Markdown(), `"root"`) {
		t.Error("the one-document bundle must not carry bundle.json")
	}

	// Defaults keep everything and strip the tags.
	b, err = buildWith(t, f, "@x/teams", BuildOptions{})
	if err != nil {
		t.Fatal(err)
	}
	auth = string(b.Files["x/auth/specs/auth.md"])
	if !strings.Contains(auth, "| @x/auth:AUTH-2 | A code is asked after the first step. | ok |") || !strings.Contains(auth, "| @x/auth:AUTH-I1 | No session without a code. | code-asked |") ||
		strings.Contains(string(b.Files["BUNDLE.md"]), "Not in this build") {
		t.Errorf("defaults:\n%s", auth)
	}
	if !strings.Contains(string(b.Files["x/teams/specs/teams.md"]), "[`@x/auth:AUTH-2`](../../auth/specs/auth.md)") {
		t.Errorf("kept reference lost its link:\n%s", b.Files["x/teams/specs/teams.md"])
	}

	// FMT-19: an operation nobody declares is caught when every spec is at hand.
	bad := f.files(t, "@x/bad", "", map[string]string{"specs/teams.md": teamArea, "checks/teams.yaml": strings.Replace(teamChecks, "do: sign_up", "do: fly", 1)})
	f.spec("@x/bad", bad, optVer("0.1.0", map[string]string{"@x/auth": "^0.1"}, "specs/teams.md", "checks/teams.yaml"))
	if _, err := buildWith(t, f, "@x/bad", BuildOptions{}); err == nil || !strings.Contains(err.Error(), `operation "fly"`) {
		t.Fatalf("unknown operation: %v", err)
	}
}

// CMP-13
func TestLockOptions(t *testing.T) {
	f := authTeams(t)
	sel, _ := Select(f.ix, "@x/teams", "", nil)
	b, err := Build(sel, f.dir, BuildOptions{Set: []string{"@x/auth:sign-in=password"}})
	if err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "specfork.lock")
	if err := WriteLock(p, sel.Lock(b.Options)); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(p)
	for _, want := range []string{`"2fa": "on"`, `"sign-in": [`, `"signup": "anyone"`} {
		if !strings.Contains(string(raw), want) {
			t.Errorf("lock lacks %s:\n%s", want, raw)
		}
	}
	lock, _ := ReadLock(p)
	sel2, _ := Select(f.ix, "@x/teams", "", lock)
	b2, err := Build(sel2, f.dir, BuildOptions{Locked: lock.LockedOptions()})
	if err != nil {
		t.Fatal(err)
	}
	auth := string(b2.Files["x/auth/specs/auth.md"])
	if strings.Contains(auth, "AUTH-4") || !strings.Contains(auth, "AUTH-3") {
		t.Errorf("lock choices not reused:\n%s", auth)
	}
	// --set changes a remembered choice.
	b3, _ := Build(sel2, f.dir, BuildOptions{Locked: lock.LockedOptions(), Set: []string{"@x/auth:sign-in=link"}})
	if got := b3.Options["@x/auth"]["sign-in"].Values; len(got) != 1 || got[0] != "link" {
		t.Errorf("--set over lock: %v", got)
	}
	// A remembered value that no longer exists is an error naming it.
	locked := lock.LockedOptions()
	locked["@x/auth"]["sign-in"] = OptValue{Values: []string{"fax"}, Many: true}
	if _, err := Build(sel2, f.dir, BuildOptions{Locked: locked}); err == nil || !strings.Contains(err.Error(), `"fax"`) {
		t.Fatalf("stale lock value: %v", err)
	}
}

// CHK-11: a spec with no scenarios and no stamps still resolves.
func TestNoStampStillResolves(t *testing.T) {
	f := newFx()
	r := f.repo(t, "@x/plain", "P", "| P-1 | plain | ok |")
	f.spec("@x/plain", r, ver("0.1.0", nil, nil))
	b, err := buildWith(t, f, "@x/plain", BuildOptions{})
	if err != nil || len(b.Files["x/plain/specs/a.md"]) == 0 {
		t.Fatalf("got %v", err)
	}
}
