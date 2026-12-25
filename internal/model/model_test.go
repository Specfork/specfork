package model

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const area = `# Teams

**Status:** Draft · **Prefix:** TEAM

| ID | Requirement | Verified by |
|---|---|---|
| TEAM-1 | Teams exist. | ok |

## Invariants

| ID | Always true | Attacked by |
|---|---|---|
| TEAM-I1 | A team has an owner. | model |
| TEAM-I2 | A pending member sees nothing. | model |
| TEAM-I3 | Checked by a scenario only. | some-scenario |
`

// fakeQuint stands in for quint: TEAM_I1 can be broken, everything else holds.
const fakeQuint = `#!/bin/sh
echo "$@" >> "$QUINT_ARGS"
case "$*" in
  *"--invariant=TEAM_I1 "*) echo "[violation] Found an issue"; echo "State 1: invite(ann, ben)"; echo "State 2: leave(ann)"; exit 1 ;;
  *broken.qnt*) echo "error: [QNT000] parse error"; exit 1 ;;
esac
echo "[ok] No violation found"
`

func repo(t *testing.T) string {
	t.Helper()
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "specs"), 0o755)
	os.MkdirAll(filepath.Join(d, "models"), 0o755)
	os.WriteFile(filepath.Join(d, "README.md"), []byte("---\nspecfork: 1\nname: \"@x/teams\"\n---\n"), 0o644)
	os.WriteFile(filepath.Join(d, "specs/teams.md"), []byte(area), 0o644)
	os.WriteFile(filepath.Join(d, "models/teams.qnt"), []byte("// bound: users=3, steps=8\nmodule teams {\n  val TEAM_I1 = true\n  val TEAM_I2 = true\n}\n"), 0o644)
	return d
}

func TestRun(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in quint is a shell script")
	}
	d := repo(t)
	t.Setenv("PATH", t.TempDir())
	if _, err := Run(d, &bytes.Buffer{}); !errors.Is(err, ErrNoQuint) {
		t.Fatalf("no quint: %v", err)
	}
	bin := t.TempDir()
	os.WriteFile(filepath.Join(bin, "quint"), []byte(fakeQuint), 0o755)
	args := filepath.Join(t.TempDir(), "args")
	t.Setenv("QUINT_ARGS", args)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+"/usr/bin"+string(os.PathListSeparator)+"/bin")
	var out bytes.Buffer
	res, err := Run(d, &out)
	if err != nil || len(res) != 2 || res[0].Holds || !res[1].Holds || res[0].Bound != "users=3, steps=8" {
		t.Fatalf("%v %+v\n%s", err, res, out.String())
	}
	for _, want := range []string{"BROKEN  TEAM-I1", "State 2: leave(ann)", "holds   TEAM-I2  models/teams.qnt (users=3, steps=8)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
	sent, _ := os.ReadFile(args)
	if !strings.Contains(string(sent), "verify --invariant=TEAM_I1 --max-steps=8 ") || strings.Contains(string(sent), "TEAM_I3") {
		t.Fatalf("quint was called with:\n%s", sent)
	}
	// A model quint cannot read is an error, not a broken invariant.
	os.Rename(filepath.Join(d, "models/teams.qnt"), filepath.Join(d, "models/broken.qnt"))
	if _, err := Run(d, &out); err == nil || !strings.Contains(err.Error(), "models/teams.qnt does not exist") {
		t.Fatalf("missing model: %v", err)
	}
}
