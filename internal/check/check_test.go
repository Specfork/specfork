package check

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestHelperDriver is not a test: it is the reference driver the other tests start.
// It keeps notes: `put {key, value}`, `get {key}` → {value}; a note expires after 30 days.
func TestHelperDriver(t *testing.T) {
	mode := os.Getenv("SPECFORK_TEST_DRIVER")
	if mode == "" {
		t.Skip("helper process")
	}
	var log *os.File
	if p := os.Getenv("SPECFORK_TEST_DRIVER_LOG"); p != "" {
		log, _ = os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	}
	type note struct {
		value any
		at    float64
	}
	notes := map[string]note{}
	now, steps := 0.0, 0
	in := bufio.NewScanner(os.Stdin)
	for in.Scan() {
		if log != nil {
			log.Write(append(in.Bytes(), '\n'))
		}
		var msg struct {
			Op   string         `json:"op"`
			With map[string]any `json:"with"`
		}
		json.Unmarshal(in.Bytes(), &msg)
		answer := func(v any) {
			b, _ := json.Marshal(v)
			fmt.Println(string(b))
		}
		key, _ := msg.With["key"].(string)
		switch msg.Op {
		case "reset":
			notes, now, steps = map[string]note{}, 0, 0
			answer(map[string]any{"ok": true})
			continue
		}
		steps++
		if mode == "hang" && steps == 2 {
			time.Sleep(time.Hour)
		}
		if mode == "garbage" && steps == 2 {
			fmt.Println("not json")
			continue
		}
		switch msg.Op {
		case "put":
			if _, ok := notes[key]; ok {
				answer(map[string]any{"ok": false, "error": "taken"})
			} else {
				notes[key] = note{msg.With["value"], now}
				answer(map[string]any{"ok": true, "result": map[string]any{"key": key, "size": 1}})
			}
		case "get":
			n, ok := notes[key]
			switch {
			case !ok:
				answer(map[string]any{"ok": false, "error": 404})
			case now-n.at > 30*86400:
				answer(map[string]any{"ok": false, "error": "expired"})
			default:
				answer(map[string]any{"ok": true, "result": map[string]any{"value": n.value, "extra": "ignored"}})
			}
		case "advance_time":
			if mode == "no-clock" {
				answer(map[string]any{"ok": false, "error": "unsupported"})
			} else {
				s, _ := msg.With["seconds"].(float64)
				now += s
				answer(map[string]any{"ok": true})
			}
		default:
			answer(map[string]any{"ok": false, "error": "unsupported"})
		}
	}
	os.Exit(0)
}

func driverCmd(t *testing.T, mode string) string {
	t.Helper()
	t.Setenv("SPECFORK_TEST_DRIVER", mode)
	return os.Args[0] + " -test.run=^TestHelperDriver$"
}

const area = `# Notes

**Status:** Draft · **Prefix:** X

| ID | Requirement | Verified by |
|---|---|---|
| @x/notes:X-1 | A note can be stored and read back. | given no notes, when I put a, then get a gives it |
| @x/notes:X-2 | A key is used once. | given a, when I put a, then ` + "`taken`" + ` |
| @x/notes:X-3 | Notes are stored encrypted. | inspect: the file on disk |
| @x/notes:X-4 | A note is gone 30 days after it was stored. | given a, when 31 days pass, then ` + "`expired`" + ` |
| @x/notes:X-5 | Removed: superseded. | — |

## Invariants

| ID | Always true | Attacked by |
|---|---|---|
| @x/notes:X-I1 | A key never holds two notes. | key-once |
`

// bundle writes a one-spec bundle with the given scenarios and returns its folder.
func bundle(t *testing.T, scenarios string) string {
	t.Helper()
	d := t.TempDir()
	os.MkdirAll(filepath.Join(d, "x/notes/specs"), 0o755)
	os.MkdirAll(filepath.Join(d, "x/notes/checks"), 0o755)
	os.WriteFile(filepath.Join(d, "bundle.json"), []byte(`{"root":"@x/notes","specs":[{"name":"@x/notes","version":"0.1.0","sha":"abc","dir":"x/notes","options":{"mode":"plain","ways":["a","b"]}}]}`), 0o644)
	os.WriteFile(filepath.Join(d, "x/notes/specs/notes.md"), []byte(area), 0o644)
	os.WriteFile(filepath.Join(d, "x/notes/checks/notes.yaml"), []byte(scenarios), 0o644)
	return d
}

const stored = `- id: stored
  covers: [X-1]
  steps:
    - {do: put, as: ann, with: {key: a, value: 7}, expect: {ok: true, result: {key: a}}}
    - {do: get, with: {key: $put.key}, expect: {ok: true, result: {value: 7}}}
`

const keyOnce = `- id: key-once
  covers: [X-I1, X-2]
  steps:
    - {do: put, with: {key: a, value: 1}, expect: {ok: true}}
    - {do: put, with: {key: a, value: 2}, expect: {error: taken}}
    - {do: get, with: {key: b}, expect: {error: 404}}
`

const expires = `- id: expires
  covers: [X-4]
  steps:
    - {do: put, with: {key: a, value: 1}, expect: {ok: true}}
    - {do: advance_time, with: {seconds: 2678400}, expect: {ok: true}}
    - {do: get, with: {key: a}, expect: {error: expired}}
`

func run(t *testing.T, scenarios, mode string) (*Record, string) {
	t.Helper()
	b, err := Load(bundle(t, scenarios))
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	rec, err := Run(b, driverCmd(t, mode), &out, time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	return rec, out.String()
}

// CHK-1
func TestCheckRowsFromScenarios(t *testing.T) {
	// X-1 is covered by two scenarios; one of them expects the wrong value.
	wrong := strings.Replace(strings.Replace(stored, "id: stored", "id: stored-wrong", 1), "{value: 7}}}", "{value: 8}}}", 1)
	rec, out := run(t, stored+wrong+keyOnce, "ok")
	if !rec.Scenarios[0].Passed || rec.Scenarios[1].Passed || rec.Scenarios[1].FailedStep != 2 || !rec.Scenarios[2].Passed {
		t.Fatalf("scenarios %+v\n%s", rec.Scenarios, out)
	}
	if strings.Join(rec.FailedRows, ",") != "@x/notes:X-1" || !rec.Failed() {
		t.Fatalf("X-1 must fail: %+v", rec)
	}
	if !strings.Contains(out, "ok    @x/notes stored\n") || !strings.Contains(out, "FAIL  @x/notes stored-wrong: step 2, get: expected result.value = 8, got 7") {
		t.Fatalf("output:\n%s", out)
	}
}

// CHK-2
func TestDriverProtocol(t *testing.T) {
	Timeout = 300 * time.Millisecond
	defer func() { Timeout = 30 * time.Second }()
	one := "- id: one-step\n  covers: [X-1]\n  steps:\n    - {do: put, with: {key: a, value: 1}, expect: {ok: true}}\n"
	for _, mode := range []string{"hang", "garbage"} {
		rec, out := run(t, keyOnce+one, mode)
		if rec.Scenarios[0].Passed || rec.Scenarios[0].FailedStep != 2 || !rec.Scenarios[1].Passed {
			t.Fatalf("%s: the stuck scenario fails and the next still runs: %+v\n%s", mode, rec.Scenarios, out)
		}
	}
	if _, err := Run(&Bundle{Scenarios: []Scenario{{ID: "x"}}}, "/no/such/driver", &bytes.Buffer{}, time.Now()); err == nil || !strings.Contains(err.Error(), ErrDriver.Error()) {
		t.Fatalf("missing driver: %v", err)
	}
	if got := SplitCommand(`node "my driver.js" --port 3000 'a b'`); len(got) != 5 || got[1] != "my driver.js" || got[4] != "a b" {
		t.Fatalf("split %q", got)
	}
}

// CHK-3
func TestDriverNoExpect(t *testing.T) {
	log := filepath.Join(t.TempDir(), "sent.log")
	t.Setenv("SPECFORK_TEST_DRIVER_LOG", log)
	rec, _ := run(t, keyOnce, "ok")
	if !rec.Scenarios[0].Passed {
		t.Fatalf("%+v", rec.Scenarios)
	}
	sent, _ := os.ReadFile(log)
	if strings.Contains(string(sent), "taken") || strings.Contains(string(sent), "expect") || strings.Contains(string(sent), "covers") {
		t.Fatalf("the driver saw an expected answer:\n%s", sent)
	}
	if !strings.Contains(string(sent), `{"op":"reset"}`) || !strings.Contains(string(sent), `{"op":"put","with":{"key":"a","value":1}}`) {
		t.Fatalf("sent:\n%s", sent)
	}
}

// CHK-4
func TestUnsupportedFails(t *testing.T) {
	rec, out := run(t, expires+stored, "no-clock")
	if rec.Scenarios[0].Passed || rec.Scenarios[0].FailedStep != 2 || !rec.Scenarios[1].Passed || !strings.Contains(out, "got error unsupported") {
		t.Fatalf("%+v\n%s", rec.Scenarios, out)
	}
	// A scenario that expects exactly `unsupported` passes.
	wants := "- id: wants\n  covers: [X-1]\n  steps:\n    - {do: fly, expect: {error: unsupported}}\n"
	if rec, _ := run(t, wants, "ok"); !rec.Scenarios[0].Passed {
		t.Fatalf("%+v", rec.Scenarios)
	}
}

// CHK-5
func TestAdvanceTime(t *testing.T) {
	start := time.Now()
	rec, out := run(t, expires, "ok")
	if !rec.Scenarios[0].Passed || time.Since(start) > 5*time.Second {
		t.Fatalf("31 days must pass in seconds: %+v\n%s", rec.Scenarios, out)
	}
}

// CHK-6
func TestCheckJSON(t *testing.T) {
	rec, out := run(t, stored+keyOnce, "ok")
	want := Rows{Passed: 3, Failed: 0, Inspect: 1, Unchecked: 1, Total: 5}
	if rec.Rows != want {
		t.Fatalf("rows %+v, want %+v\n%s", rec.Rows, want, out)
	}
	b, _ := json.Marshal(rec)
	for _, s := range []string{`"spec":"@x/notes"`, `"version_sha":"abc"`, `"options":{"@x/notes":{"mode":"plain","ways":["a","b"]}}`, `"ran_at":"2026-12-23T10:00:00Z"`,
		`{"spec":"@x/notes","id":"stored","covers":["@x/notes:X-1"],"passed":true}`, `"unchecked_rows":["@x/notes:X-4"]`} {
		if !strings.Contains(string(b), s) {
			t.Errorf("record lacks %s:\n%s", s, b)
		}
	}
	if rec.Failed() {
		t.Error("no failure expected")
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Error("a folder without bundle.json is not a bundle")
	}
}
