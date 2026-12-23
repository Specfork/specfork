// Package model checks a spec's invariants against its Quint models (FMT-20, CLI-20).
package model

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/specfork/specfork/internal/spec"
)

// ErrNoQuint means `quint` is not on PATH (CLI-20, exit 3).
var ErrNoQuint = errors.New("quint is not installed: `npm install -g @informalsystems/quint`, then run again")

// DefaultSteps bounds the search when the model states no bound.
const DefaultSteps = 10

var stepsRe = regexp.MustCompile(`(?m)^\s*//.*\bbound:.*\bsteps\s*=\s*([0-9]+)`)
var boundRe = regexp.MustCompile(`(?m)^\s*//.*\bbound:\s*(.+)$`)

// Result is the outcome for one invariant.
type Result struct {
	Invariant string // AUTH-I1
	File      string // models/auth.qnt
	Bound     string // as the model states it, e.g. "users=3, steps=8"
	Holds     bool
	Output    string
}

// Run checks every invariant attacked by `model` in the spec repo at dir.
// It returns one result per invariant; an error means the check could not run.
func Run(dir string, out io.Writer) ([]Result, error) {
	r, err := spec.LoadDir(dir)
	if err != nil {
		return nil, err
	}
	type job struct{ id, file string }
	var jobs []job
	for _, a := range r.Areas {
		for _, inv := range a.Invariants {
			if _, model := inv.Attackers(); model {
				jobs = append(jobs, job{inv.ID, "models/" + strings.TrimSuffix(filepath.Base(a.File), ".md") + ".qnt"})
			}
		}
	}
	sort.SliceStable(jobs, func(i, j int) bool { return jobs[i].file < jobs[j].file })
	if len(jobs) == 0 {
		fmt.Fprintln(out, "no invariant is attacked by `model`: nothing to check")
		return nil, nil
	}
	for _, j := range jobs {
		if _, ok := r.Models[j.file]; !ok {
			return nil, fmt.Errorf("%s is attacked by `model`, but %s does not exist (FMT-20)", j.id, j.file)
		}
	}
	quint, err := exec.LookPath("quint")
	if err != nil {
		return nil, ErrNoQuint
	}
	var results []Result
	for _, j := range jobs {
		src := r.Models[j.file]
		steps := fmt.Sprint(DefaultSteps)
		if m := stepsRe.FindSubmatch(src); m != nil {
			steps = string(m[1])
		}
		bound := "steps=" + steps
		if m := boundRe.FindSubmatch(src); m != nil {
			bound = strings.TrimSpace(string(m[1]))
		}
		name := strings.ReplaceAll(j.id, "-", "_")
		cmd := exec.Command(quint, "verify", "--invariant="+name, "--max-steps="+steps, filepath.Join(dir, filepath.FromSlash(j.file)))
		b, runErr := cmd.CombinedOutput()
		res := Result{Invariant: j.id, File: j.file, Bound: bound, Output: string(b), Holds: runErr == nil}
		switch {
		case runErr == nil:
			fmt.Fprintf(out, "holds   %s  %s (%s)\n", j.id, j.file, bound)
		case strings.Contains(res.Output, "[violation]"):
			fmt.Fprintf(out, "BROKEN  %s  %s (%s)\n%s\n", j.id, j.file, bound, strings.TrimRight(res.Output, "\n"))
		default:
			return results, fmt.Errorf("quint could not check %s in %s:\n%s", j.id, j.file, strings.TrimRight(res.Output, "\n"))
		}
		results = append(results, res)
	}
	return results, nil
}
