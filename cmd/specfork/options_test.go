package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/specfork/specfork/internal/index"
	"github.com/specfork/specfork/internal/source"
)

const doorsArea = `# Doors

**Status:** Draft · **Prefix:** X

## Options

| Option | Question | Values | Default |
|---|---|---|---|
| 2fa | Can people add a second step? | one of: on, off | on |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| X-1 | Anyone can sign up. | given nobody, when ann signs up, then ann exists |
| X-2 | ` + "`[2fa: on]`" + ` A code is asked after the first step. | given 2FA on, when ann signs in, then a code is asked |

## Invariants

| ID | Always true | Attacked by |
|---|---|---|
| X-I1 | Nobody signs in without an account. | model |

## Operations

| Operation | Inputs | Result | Errors |
|---|---|---|---|
| sign_up | email | user_id | ` + "`taken`" + ` |
`

const doorsChecks = `- id: signs-up
  covers: [X-1]
  steps:
    - {do: sign_up, with: {email: a@x.test}, expect: {ok: true}}
    - {do: sign_up, with: {email: a@x.test}, expect: {error: taken}}
`

// doorsApp serves one spec, @x/doors, from a temp repo; the returned dir is the repo.
func doorsApp(t *testing.T) (*app, *bytes.Buffer, *bytes.Buffer, string) {
	t.Helper()
	d := t.TempDir()
	for p, c := range map[string]string{
		"README.md":         "---\nspecfork: 1\nname: \"@x/doors\"\nsummary: Doors.\nlicense: MIT\n---\n# Doors\n",
		"specs/doors.md":    doorsArea,
		"checks/doors.yaml": doorsChecks,
		"models/doors.qnt":  "// bound: users=2, steps=5\nmodule doors {\n  val X_I1 = true\n}\n",
	} {
		os.MkdirAll(filepath.Dir(filepath.Join(d, p)), 0o755)
		os.WriteFile(filepath.Join(d, p), []byte(c), 0o644)
	}
	snap := index.Snapshot{Files: []string{"specs/doors.md"}, Checks: []string{"checks/doors.yaml"}}
	ix := &index.Index{Specs: []index.Spec{{Name: "@x/doors", Repo: "o/doors", State: "active", Summary: "Doors.", License: "MIT",
		HeadSHA: "head", Head: snap, Versions: []index.Version{{Version: "0.1.0", SHA: "sha", Snapshot: snap}}}}}
	var out, errb bytes.Buffer
	a := &app{stdout: &out, stderr: &errb, fetcher: source.Dir{"o/doors": d}, loadIndex: func() (*index.Index, error) { return ix, nil }}
	t.Chdir(t.TempDir())
	return a, &out, &errb, d
}

// CLI-18
func TestInfoOptions(t *testing.T) {
	a, out, _, _ := doorsApp(t)
	if code := a.run([]string{"info", "@x/doors"}); code != exitOK || !strings.Contains(out.String(), "2fa  Can people add a second step?  one of: on, off  (default on)") {
		t.Fatalf("exit %d\n%s", code, out)
	}
	out.Reset()
	a.run([]string{"info", "@x/doors", "--json"})
	var got struct {
		Options []map[string]any `json:"options"`
	}
	if err := json.Unmarshal(out.Bytes(), &got); err != nil || len(got.Options) != 1 || got.Options[0]["question"] != "Can people add a second step?" {
		t.Fatalf("json %v %s", err, out)
	}
}

// CLI-18, CMP-10, CMP-13
func TestResolveSet(t *testing.T) {
	a, out, errb, _ := doorsApp(t)
	if code := a.run([]string{"resolve", "@x/doors", "--set", "@x/doors:2fa=maybe"}); code != exitUsage || !strings.Contains(errb.String(), `"maybe"`) {
		t.Fatalf("bad value: exit %d\n%s", code, errb)
	}
	if code := a.run([]string{"resolve", "@x/doors", "--set", "@x/doors:2fa=off"}); code != exitOK {
		t.Fatalf("exit %d\n%s%s", code, out, errb)
	}
	area, _ := os.ReadFile("specfork-bundle/x/doors/specs/doors.md")
	lock, _ := os.ReadFile("specfork.lock")
	if strings.Contains(string(area), "X-2") || !strings.Contains(string(lock), `"2fa": "off"`) {
		t.Fatalf("area:\n%s\nlock:\n%s", area, lock)
	}
	// The lock remembers the choice, also across --update.
	for _, args := range [][]string{{"resolve", "@x/doors"}, {"resolve", "@x/doors", "--update"}} {
		if code := a.run(args); code != exitOK {
			t.Fatalf("%v: exit %d\n%s", args, code, errb)
		}
		if area, _ := os.ReadFile("specfork-bundle/x/doors/specs/doors.md"); strings.Contains(string(area), "X-2") {
			t.Fatalf("%v forgot the choice:\n%s", args, area)
		}
	}
}

// TestHelperDriver is not a test: it is the driver TestCheckExitCodes starts. It keeps accounts.
func TestHelperDriver(t *testing.T) {
	if os.Getenv("SPECFORK_TEST_DRIVER") == "" {
		t.Skip("helper process")
	}
	users := map[string]bool{}
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		var msg struct {
			Op   string         `json:"op"`
			With map[string]any `json:"with"`
		}
		json.Unmarshal(in.Bytes(), &msg)
		email, _ := msg.With["email"].(string)
		switch {
		case msg.Op == "reset":
			users = map[string]bool{}
			fmt.Println(`{"ok":true}`)
		case msg.Op == "sign_up" && users[email] && os.Getenv("SPECFORK_TEST_DRIVER") != "allows-twice":
			fmt.Println(`{"ok":false,"error":"taken"}`)
		default:
			users[email] = true
			fmt.Println(`{"ok":true,"result":{"user_id":1}}`)
		}
	}
	os.Exit(0)
}

// CLI-19
func TestCheckExitCodes(t *testing.T) {
	a, out, errb, _ := doorsApp(t)
	if code := a.run([]string{"resolve", "@x/doors"}); code != exitOK {
		t.Fatalf("resolve: exit %d\n%s", code, errb)
	}
	driver := os.Args[0] + " -test.run=^TestHelperDriver$"
	t.Setenv("SPECFORK_TEST_DRIVER", "ok")
	out.Reset()
	if code := a.run([]string{"check", "--driver", driver}); code != exitOK || !strings.Contains(out.String(), "ok    @x/doors signs-up") ||
		!strings.Contains(out.String(), "rows: 1 passed, 0 failed, 0 for a reviewer to inspect, 2 with no scenario, 3 total") {
		t.Fatalf("pass: exit %d\n%s%s", code, out, errb)
	}
	rec, err := os.ReadFile("specfork-check.json")
	if err != nil || !strings.Contains(string(rec), `"version_sha": "sha"`) || !strings.Contains(string(rec), `"2fa": "on"`) {
		t.Fatalf("record %v\n%s", err, rec)
	}
	t.Setenv("SPECFORK_TEST_DRIVER", "allows-twice")
	out.Reset()
	if code := a.run([]string{"check", "specfork-bundle", "--driver", driver}); code != exitFail || !strings.Contains(out.String(), "FAIL  @x/doors signs-up: step 2, sign_up: expected error taken, got ok") {
		t.Fatalf("fail: exit %d\n%s", code, out)
	}
	if code := a.run([]string{"check"}); code != exitUsage {
		t.Errorf("no driver: exit %d", code)
	}
	if code := a.run([]string{"check", "--driver", "/no/such/driver"}); code != exitNetwork {
		t.Errorf("driver that cannot start: exit %d", code)
	}
	if code := a.run([]string{"check", t.TempDir(), "--driver", driver}); code != exitUsage {
		t.Errorf("not a bundle: exit %d", code)
	}
}

// CLI-20
func TestModelExitCodes(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in quint is a shell script")
	}
	a, out, _, repo := doorsApp(t)
	t.Setenv("PATH", t.TempDir())
	if code := a.run([]string{"model", repo}); code != exitNetwork {
		t.Fatalf("no quint: exit %d", code)
	}
	bin := t.TempDir()
	script := "#!/bin/sh\nif [ -n \"$BREAK\" ]; then echo '[violation] Found an issue'; echo 'State 1: sign_in(ghost)'; exit 1; fi\necho '[ok] No violation found'\n"
	os.WriteFile(filepath.Join(bin, "quint"), []byte(script), 0o755)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	if code := a.run([]string{"model", repo}); code != exitOK || !strings.Contains(out.String(), "holds   X-I1  models/doors.qnt (users=2, steps=5)") {
		t.Fatalf("holds: exit %d\n%s", code, out)
	}
	t.Setenv("BREAK", "1")
	out.Reset()
	if code := a.run([]string{"model", repo}); code != exitFail || !strings.Contains(out.String(), "BROKEN  X-I1") || !strings.Contains(out.String(), "State 1: sign_in(ghost)") {
		t.Fatalf("broken: exit %d\n%s", code, out)
	}
}

// CLI-21
func TestLintRunnable(t *testing.T) {
	a, out, _, repo := doorsApp(t)
	if code := a.run([]string{"lint", repo}); code != exitOK {
		t.Fatalf("base lint: exit %d\n%s", code, out)
	}
	out.Reset()
	// X-2 and X-I1 have no scenario.
	if code := a.run([]string{"lint", "--runnable", repo}); code != exitFail || !strings.Contains(out.String(), "error FMT-21: X-2 is covered by no scenario") || !strings.Contains(out.String(), "FMT-10") {
		t.Fatalf("runnable: exit %d\n%s", code, out)
	}
	os.RemoveAll(filepath.Join(repo, "checks"))
	out.Reset()
	if code := a.run([]string{"lint", "--runnable", repo}); code != exitFail || !strings.Contains(out.String(), "error FMT-21: no checks/*.yaml") {
		t.Fatalf("no checks: exit %d\n%s", code, out)
	}
}
