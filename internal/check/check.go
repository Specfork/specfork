// Package check plays a bundle's scenarios against a build through a driver (CHK).
package check

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/specfork/specfork/internal/resolve"
	"github.com/specfork/specfork/internal/spec"
)

// Timeout is how long the runner waits for one answer (CHK-2).
var Timeout = 30 * time.Second

// ErrDriver means the driver command could not be started (CLI-19, exit 3).
var ErrDriver = errors.New("driver cannot be started")

// Scenario is one scenario of the bundle, with global IDs in Covers.
type Scenario struct {
	Spec   string
	ID     string
	Covers []string
	Steps  []spec.Step
}

// Bundle is what the runner needs from a bundle folder.
type Bundle struct {
	Manifest  resolve.Manifest
	Scenarios []Scenario
	Rows      []string        // global IDs of every live requirement and invariant
	Inspect   map[string]bool // rows a reviewer checks (FMT-21)
}

// ScenarioResult is one scenario's outcome (CHK-6).
type ScenarioResult struct {
	Spec       string   `json:"spec"`
	ID         string   `json:"id"`
	Covers     []string `json:"covers"`
	Passed     bool     `json:"passed"`
	FailedStep int      `json:"failed_step,omitempty"`
	Got        any      `json:"got,omitempty"`
	Why        string   `json:"why,omitempty"`
}

// Rows counts requirements and invariants by outcome (CHK-6).
type Rows struct {
	Passed    int `json:"passed"`
	Failed    int `json:"failed"`
	Inspect   int `json:"inspect"`
	Unchecked int `json:"unchecked"`
	Total     int `json:"total"`
}

// Record is specfork-check.json (CHK-6).
type Record struct {
	Spec       string                                 `json:"spec"`
	VersionSHA string                                 `json:"version_sha"`
	Options    map[string]map[string]resolve.OptValue `json:"options"`
	RanAt      string                                 `json:"ran_at"`
	Scenarios  []ScenarioResult                       `json:"scenarios"`
	Rows       Rows                                   `json:"rows"`
	FailedRows []string                               `json:"failed_rows,omitempty"`
	Unchecked  []string                               `json:"unchecked_rows,omitempty"`
}

// Load reads a bundle written by `specfork resolve`.
func Load(dir string) (*Bundle, error) {
	mb, err := os.ReadFile(filepath.Join(dir, resolve.ManifestFile))
	if err != nil {
		return nil, fmt.Errorf("%s has no %s: make the bundle again with `specfork resolve`", dir, resolve.ManifestFile)
	}
	b := &Bundle{Inspect: map[string]bool{}}
	if err := json.Unmarshal(mb, &b.Manifest); err != nil {
		return nil, fmt.Errorf("%s: %w", resolve.ManifestFile, err)
	}
	for _, s := range b.Manifest.Specs {
		root := filepath.Join(dir, filepath.FromSlash(s.Dir))
		areas, _ := filepath.Glob(filepath.Join(root, "specs", "*.md"))
		sort.Strings(areas)
		for _, f := range areas {
			c, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			// Bundled rows carry global IDs (CMP-8); the parser reads local ones.
			a := spec.ParseArea(f, []byte(strings.ReplaceAll(string(c), "| "+s.Name+":", "| ")))
			for _, row := range a.Rows {
				if row.Removed() {
					continue
				}
				b.Rows = append(b.Rows, s.Name+":"+row.ID)
				if row.Inspect() {
					b.Inspect[s.Name+":"+row.ID] = true
				}
			}
			for _, inv := range a.Invariants {
				b.Rows = append(b.Rows, s.Name+":"+inv.ID)
			}
		}
		checks, _ := filepath.Glob(filepath.Join(root, "checks", "*.yaml"))
		sort.Strings(checks)
		for _, f := range checks {
			c, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			scs, issues := spec.ParseScenarios(f, c)
			if len(issues) > 0 {
				return nil, errors.New(issues[0].String())
			}
			for _, sc := range scs {
				out := Scenario{Spec: s.Name, ID: sc.ID, Steps: sc.Steps}
				for _, id := range sc.Covers {
					out.Covers = append(out.Covers, s.Name+":"+id)
				}
				b.Scenarios = append(b.Scenarios, out)
			}
		}
	}
	return b, nil
}

type answer struct {
	OK     bool           `json:"ok"`
	Result map[string]any `json:"result,omitempty"`
	Error  any            `json:"error,omitempty"`
}

type line struct {
	b   []byte
	err error
}

type driver struct {
	cmd   *exec.Cmd
	in    io.WriteCloser
	lines chan line
}

func start(argv []string) (*driver, error) {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stderr = os.Stderr
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDriver, err)
	}
	d := &driver{cmd: cmd, in: in, lines: make(chan line, 1)}
	go func() {
		r := bufio.NewReaderSize(out, 1<<20)
		for {
			b, err := r.ReadBytes('\n')
			d.lines <- line{b, err}
			if err != nil {
				return
			}
		}
	}()
	return d, nil
}

func (d *driver) stop() {
	d.in.Close()
	d.cmd.Process.Kill()
	d.cmd.Wait()
}

// ask sends one step and reads the answer. Only op, as and with are sent (CHK-3).
func (d *driver) ask(op, as string, with map[string]any) (answer, error) {
	msg := map[string]any{"op": op}
	if as != "" {
		msg["as"] = as
	}
	if with != nil {
		msg["with"] = with
	}
	b, _ := json.Marshal(msg)
	if _, err := d.in.Write(append(b, '\n')); err != nil {
		return answer{}, fmt.Errorf("the driver stopped: %v", err)
	}
	select {
	case l := <-d.lines:
		if l.err != nil && len(strings.TrimSpace(string(l.b))) == 0 {
			return answer{}, errors.New("the driver exited without answering")
		}
		var a answer
		if err := json.Unmarshal(l.b, &a); err != nil {
			return answer{}, fmt.Errorf("the driver's answer is not a JSON line: %q", strings.TrimSpace(string(l.b)))
		}
		return a, nil
	case <-time.After(Timeout):
		return answer{}, fmt.Errorf("no answer within %s", Timeout)
	}
}

// SplitCommand splits a driver command into words; single and double quotes group.
func SplitCommand(s string) []string {
	var out []string
	var cur strings.Builder
	var quote rune
	has := false
	for _, r := range s {
		switch {
		case quote != 0:
			if r == quote {
				quote = 0
			} else {
				cur.WriteRune(r)
			}
		case r == '"' || r == '\'':
			quote, has = r, true
		case r == ' ' || r == '\t':
			if has {
				out = append(out, cur.String())
				cur.Reset()
				has = false
			}
		default:
			cur.WriteRune(r)
			has = true
		}
	}
	if has {
		out = append(out, cur.String())
	}
	return out
}

// norm round-trips a value through JSON so YAML and JSON numbers compare equal.
func norm(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return v
	}
	var out any
	json.Unmarshal(b, &out)
	return out
}

// fill replaces "$name.field" references with earlier results (FMT-19).
func fill(v any, results map[string]map[string]any) (any, error) {
	switch x := v.(type) {
	case string:
		refs := spec.StepRefs(x)
		if len(refs) == 0 {
			return x, nil
		}
		res, ok := results[refs[0][0]]
		if !ok {
			return nil, fmt.Errorf("$%s.%s: no earlier step named %s gave a result", refs[0][0], refs[0][1], refs[0][0])
		}
		var cur any = res
		for _, part := range strings.Split(refs[0][1], ".") {
			m, ok := cur.(map[string]any)
			if !ok || m[part] == nil {
				return nil, fmt.Errorf("$%s.%s: that step's result has no %q", refs[0][0], refs[0][1], part)
			}
			cur = m[part]
		}
		return cur, nil
	case map[string]any:
		out := map[string]any{}
		for k, e := range x {
			f, err := fill(e, results)
			if err != nil {
				return nil, err
			}
			out[k] = f
		}
		return out, nil
	case []any:
		out := make([]any, len(x))
		for i, e := range x {
			f, err := fill(e, results)
			if err != nil {
				return nil, err
			}
			out[i] = f
		}
		return out, nil
	}
	return v, nil
}

// play runs one scenario from a clean state. It returns the failed step (0 = reset), the
// answer received there, and why; ok is true when every step matched.
func play(d *driver, sc Scenario) (ok bool, failed int, got any, why string, broken bool) {
	a, err := d.ask("reset", "", nil)
	if err != nil {
		return false, 0, nil, "reset: " + err.Error(), true
	}
	if !a.OK {
		return false, 0, a, fmt.Sprintf("reset: the driver answered error %v", a.Error), false
	}
	results := map[string]map[string]any{}
	for i, st := range sc.Steps {
		n := i + 1
		withAny, err := fill(mapOrNil(st.With), results)
		if err != nil {
			return false, n, nil, err.Error(), false
		}
		with, _ := withAny.(map[string]any)
		a, err := d.ask(st.Do, st.As, with)
		if err != nil {
			return false, n, nil, st.Do + ": " + err.Error(), true
		}
		switch {
		case st.Expect.OK && !a.OK:
			return false, n, a, fmt.Sprintf("%s: expected ok, got error %v", st.Do, a.Error), false
		case !st.Expect.OK && a.OK:
			return false, n, a, fmt.Sprintf("%s: expected error %s, got ok", st.Do, st.Expect.Error), false
		case !st.Expect.OK && fmt.Sprint(norm(a.Error)) != st.Expect.Error:
			return false, n, a, fmt.Sprintf("%s: expected error %s, got error %v", st.Do, st.Expect.Error, a.Error), false
		}
		if st.Expect.OK {
			wantAny, err := fill(mapOrNil(st.Expect.Result), results)
			if err != nil {
				return false, n, a, err.Error(), false
			}
			want, _ := norm(wantAny).(map[string]any)
			for _, k := range sortedKeys(want) {
				if !reflect.DeepEqual(norm(a.Result[k]), want[k]) {
					return false, n, a, fmt.Sprintf("%s: expected result.%s = %v, got %v", st.Do, k, want[k], a.Result[k]), false
				}
			}
			results[st.RefName()] = a.Result
		}
	}
	return true, 0, nil, "", false
}

func mapOrNil(m map[string]any) any {
	if m == nil {
		return nil
	}
	return m
}

func sortedKeys(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Run plays every scenario and reports per scenario and per row (CHK-1).
func Run(b *Bundle, command string, out io.Writer, now time.Time) (*Record, error) {
	argv := SplitCommand(command)
	if len(argv) == 0 {
		return nil, fmt.Errorf("%w: empty command", ErrDriver)
	}
	rec := &Record{Spec: b.Manifest.Root, RanAt: now.UTC().Format(time.RFC3339), Options: map[string]map[string]resolve.OptValue{}, Scenarios: []ScenarioResult{}}
	for _, s := range b.Manifest.Specs {
		if s.Name == b.Manifest.Root {
			rec.VersionSHA = s.SHA
		}
		if len(s.Options) > 0 {
			rec.Options[s.Name] = s.Options
		}
	}
	var d *driver
	defer func() {
		if d != nil {
			d.stop()
		}
	}()
	passed, failed := map[string]bool{}, map[string]bool{}
	for _, sc := range b.Scenarios {
		if d == nil {
			var err error
			if d, err = start(argv); err != nil {
				return nil, err
			}
		}
		ok, step, got, why, broken := play(d, sc)
		res := ScenarioResult{Spec: sc.Spec, ID: sc.ID, Covers: sc.Covers, Passed: ok}
		if ok {
			fmt.Fprintf(out, "ok    %s %s\n", sc.Spec, sc.ID)
		} else {
			res.FailedStep, res.Got, res.Why = step, got, why
			fmt.Fprintf(out, "FAIL  %s %s: step %d, %s\n", sc.Spec, sc.ID, step, why)
		}
		for _, id := range sc.Covers {
			if ok {
				passed[id] = true
			} else {
				failed[id] = true
			}
		}
		rec.Scenarios = append(rec.Scenarios, res)
		if broken { // CHK-2: a silent or dead driver is restarted for the next scenario
			d.stop()
			d = nil
		}
	}
	for _, id := range b.Rows {
		rec.Rows.Total++
		switch {
		case failed[id]:
			rec.Rows.Failed++
			rec.FailedRows = append(rec.FailedRows, id)
		case passed[id]:
			rec.Rows.Passed++
		case b.Inspect[id]:
			rec.Rows.Inspect++
		default:
			rec.Rows.Unchecked++
			rec.Unchecked = append(rec.Unchecked, id)
		}
	}
	fmt.Fprintf(out, "rows: %d passed, %d failed, %d for a reviewer to inspect, %d with no scenario, %d total\n",
		rec.Rows.Passed, rec.Rows.Failed, rec.Rows.Inspect, rec.Rows.Unchecked, rec.Rows.Total)
	if len(rec.FailedRows) > 0 {
		fmt.Fprintf(out, "failed: %s\n", strings.Join(rec.FailedRows, ", "))
	}
	return rec, nil
}

// Failed reports whether the run should exit 1: a scenario or a row failed, or nothing ran.
func (r *Record) Failed() bool {
	for _, s := range r.Scenarios {
		if !s.Passed {
			return true
		}
	}
	return r.Rows.Failed > 0 || len(r.Scenarios) == 0
}
