package spec

import (
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

// maxCombos bounds the option combinations FMT-21 enumerates.
const maxCombos = 20000

var bareIDRe = regexp.MustCompile(`\b[A-Z][A-Z0-9]*-[0-9]+\b`)

// extras is what LintExtras learns about a repo and LintRunnable reuses.
type extras struct {
	options   map[string]Option // by name
	rows      map[string]Row    // live rows by ID
	rowFile   map[string]string
	invs      map[string]Invariant
	invFile   map[string]string
	ops       map[string]bool
	scenarios []Scenario
	requires  map[string]string
}

func gather(r Repo) (extras, []Issue) {
	e := extras{options: map[string]Option{}, rows: map[string]Row{}, rowFile: map[string]string{},
		invs: map[string]Invariant{}, invFile: map[string]string{}, ops: map[string]bool{}}
	if fm, err := ParseFrontMatter(r.Readme); err == nil {
		e.requires = fm.Requires
	}
	var issues []Issue
	for _, a := range r.Areas {
		for _, o := range a.Options {
			if _, dup := e.options[o.Name]; !dup {
				e.options[o.Name] = o
			}
		}
		for _, row := range a.Rows {
			if !row.Removed() {
				e.rows[row.ID] = row
				e.rowFile[row.ID] = a.File
			}
		}
		for _, inv := range a.Invariants {
			e.invs[inv.ID] = inv
			e.invFile[inv.ID] = a.File
		}
		for _, op := range a.Operations {
			e.ops[op.Name] = true
		}
	}
	files := make([]string, 0, len(r.Checks))
	for f := range r.Checks {
		files = append(files, f)
	}
	sort.Strings(files)
	for _, f := range files {
		sc, is := ParseScenarios(f, r.Checks[f])
		e.scenarios = append(e.scenarios, sc...)
		issues = append(issues, is...)
	}
	return e, issues
}

// LintExtras checks FMT-15..20 for the sections and files a repo has (CLI-21).
// FMT-17 findings are warnings here; LintRunnable makes them errors.
func LintExtras(r Repo) []Issue {
	e, out := gather(r)
	add := func(file string, line int, rule, msg string) {
		out = append(out, Issue{File: file, Line: line, Rule: rule, Message: msg})
	}

	// FMT-15
	seen := map[string]string{}
	for _, a := range r.Areas {
		for _, o := range a.Options {
			if !OptionNameRe.MatchString(o.Name) {
				add(a.File, o.Line, "FMT-15", fmt.Sprintf("option %q must be [a-z0-9-], 1-24 chars", o.Name))
			}
			if other, dup := seen[o.Name]; dup {
				add(a.File, o.Line, "FMT-15", fmt.Sprintf("option %s is also defined in %s", o.Name, other))
			}
			seen[o.Name] = a.File
			if !strings.HasSuffix(strings.TrimSpace(o.Question), "?") {
				add(a.File, o.Line, "FMT-15", fmt.Sprintf("option %s: Question must be one sentence ending in `?`", o.Name))
			}
			if len(o.Values) == 0 {
				add(a.File, o.Line, "FMT-15", fmt.Sprintf("option %s: Values must be `one of: a, b` or `any of: a, b`, got %q", o.Name, o.rawValues))
				continue
			}
			for _, v := range o.Values {
				if !valueRe.MatchString(v) {
					add(a.File, o.Line, "FMT-15", fmt.Sprintf("option %s: value %q must be [a-z0-9-]", o.Name, v))
				}
			}
			switch {
			case len(o.Default) == 0:
				add(a.File, o.Line, "FMT-15", fmt.Sprintf("option %s has no Default", o.Name))
			case !o.Many && len(o.Default) > 1:
				add(a.File, o.Line, "FMT-15", fmt.Sprintf("option %s is `one of` but Default names %d values", o.Name, len(o.Default)))
			}
			for _, d := range o.Default {
				if !intersects([]string{d}, o.Values) {
					add(a.File, o.Line, "FMT-15", fmt.Sprintf("option %s: Default %q is not one of its values", o.Name, d))
				}
			}
		}
	}

	// FMT-16
	checkTags := func(file string, line int, what string, tags []Tag, rule string) {
		for _, t := range tags {
			if t.Spec != "" {
				if _, ok := e.requires[t.Spec]; !ok {
					add(file, line, rule, fmt.Sprintf("%s: %s is not in `requires`", what, t.Spec))
				}
				continue // the other spec's values are checked when resolved (CMP-10)
			}
			o, ok := e.options[t.Option]
			if !ok {
				add(file, line, rule, fmt.Sprintf("%s: no option %q in this spec", what, t.Option))
				continue
			}
			for _, v := range t.Values {
				if !intersects([]string{v}, o.Values) {
					add(file, line, rule, fmt.Sprintf("%s: option %s has no value %q", what, t.Option, v))
				}
			}
		}
	}
	for _, a := range r.Areas {
		for _, row := range a.Rows {
			checkTags(a.File, row.Line, row.ID, row.Tags, "FMT-16")
		}
		for _, inv := range a.Invariants {
			checkTags(a.File, inv.Line, inv.ID, inv.Tags, "FMT-16")
		}
	}

	// FMT-17: a reference to a row that may be absent.
	tagsOf := func(id string) ([]Tag, bool) {
		if row, ok := e.rows[id]; ok {
			return row.Tags, true
		}
		if inv, ok := e.invs[id]; ok {
			return inv.Tags, true
		}
		return nil, false
	}
	warn17 := func(file string, line int, from string, fromTags []Tag, text string) {
		done := map[string]bool{}
		for _, id := range bareIDRe.FindAllString(text, -1) {
			tags, ok := tagsOf(id)
			if !ok || id == from || done[id] || len(tags) == 0 || Implies(fromTags, tags) {
				continue
			}
			done[id] = true
			out = append(out, Issue{File: file, Line: line, Rule: "FMT-17", Warning: true,
				Message: fmt.Sprintf("%s refers to %s, which applies only under %s; tag %s the same way or say what happens without it", from, id, tagText(tags), from)})
		}
	}
	for _, a := range r.Areas {
		for _, row := range a.Rows {
			if !row.Removed() {
				warn17(a.File, row.Line, row.ID, row.Tags, row.Text)
			}
		}
		for _, inv := range a.Invariants {
			warn17(a.File, inv.Line, inv.ID, inv.Tags, inv.Text)
		}
	}

	// FMT-18
	scenarioIDs := map[string]bool{}
	for _, s := range e.scenarios {
		scenarioIDs[s.ID] = true
	}
	invSeen := map[string]bool{}
	for _, a := range r.Areas {
		for _, inv := range a.Invariants {
			m := InvIDRe.FindStringSubmatch(inv.ID)
			switch {
			case m == nil:
				add(a.File, inv.Line, "FMT-18", fmt.Sprintf("invariant ID %q must be PREFIX-In, like %s-I1", inv.ID, a.Prefix))
			case a.Prefix != "" && m[1] != a.Prefix:
				add(a.File, inv.Line, "FMT-18", fmt.Sprintf("%s doesn't use the area prefix %s", inv.ID, a.Prefix))
			}
			if invSeen[inv.ID] {
				add(a.File, inv.Line, "FMT-18", inv.ID+" is defined twice")
			}
			invSeen[inv.ID] = true
			if strings.TrimSpace(inv.Text) == "" {
				add(a.File, inv.Line, "FMT-18", inv.ID+" has no text")
			}
			sc, model := inv.Attackers()
			if len(sc) == 0 && !model {
				add(a.File, inv.Line, "FMT-18", inv.ID+" has an empty Attacked by: name a scenario id, `model`, or both")
			}
			for _, id := range sc {
				if !scenarioIDs[id] {
					add(a.File, inv.Line, "FMT-18", fmt.Sprintf("%s is attacked by %q, but no scenario in checks/ has that id", inv.ID, id))
				}
			}
			// FMT-20
			if model {
				file := "models/" + strings.TrimSuffix(path.Base(a.File), ".md") + ".qnt"
				name := strings.ReplaceAll(inv.ID, "-", "_")
				src, ok := r.Models[file]
				switch {
				case !ok:
					add(a.File, inv.Line, "FMT-20", fmt.Sprintf("%s is attacked by `model`, but %s does not exist", inv.ID, file))
				case !regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`).Match(src):
					add(a.File, inv.Line, "FMT-20", fmt.Sprintf("%s is attacked by `model`, but %s has no invariant named %s", inv.ID, file, name))
				}
			}
		}
	}

	// FMT-19
	idSeen := map[string]string{}
	for _, s := range e.scenarios {
		if other, dup := idSeen[s.ID]; dup {
			add(s.File, 0, "FMT-19", fmt.Sprintf("scenario id %s is also used in %s", s.ID, other))
		}
		idSeen[s.ID] = s.File
		checkTags(s.File, 0, "scenario "+s.ID+" `when`", s.When, "FMT-19")
		for _, id := range s.Covers {
			tags, ok := tagsOf(id)
			if !ok {
				add(s.File, 0, "FMT-19", fmt.Sprintf("scenario %s covers %s, which this spec does not define", s.ID, id))
			} else if !Implies(s.When, tags) {
				out = append(out, Issue{File: s.File, Rule: "FMT-17", Warning: true,
					Message: fmt.Sprintf("scenario %s covers %s, which applies only under %s; give the scenario a matching `when`", s.ID, id, tagText(tags))})
			}
		}
		names := map[string]int{}
		for _, st := range s.Steps {
			names[st.RefName()]++
		}
		earlier := map[string]bool{}
		for i, st := range s.Steps {
			if st.Do != "" && !e.ops[st.Do] && !ReservedOps[st.Do] {
				msg := fmt.Sprintf("scenario %s step %d: no operation %q in this spec's `## Operations`", s.ID, i+1, st.Do)
				if len(e.requires) > 0 {
					// It may belong to a required spec; resolve checks that with every spec at hand.
					out = append(out, Issue{File: s.File, Rule: "FMT-19", Warning: true, Message: msg + "; it must be an operation of a required spec"})
				} else {
					add(s.File, 0, "FMT-19", msg)
				}
			}
			refs := append(StepRefs(mapAny(st.With)), StepRefs(mapAny(st.Expect.Result))...)
			for _, ref := range refs {
				switch {
				case !earlier[ref[0]]:
					add(s.File, 0, "FMT-19", fmt.Sprintf("scenario %s step %d: $%s.%s refers to no earlier step", s.ID, i+1, ref[0], ref[1]))
				case names[ref[0]] > 1:
					add(s.File, 0, "FMT-19", fmt.Sprintf("scenario %s step %d: $%s is ambiguous, %d steps share that name; give them a `name`", s.ID, i+1, ref[0], names[ref[0]]))
				}
			}
			earlier[st.RefName()] = true
		}
	}
	return out
}

func mapAny(m map[string]any) any {
	if m == nil {
		return nil
	}
	return m
}

func tagText(tags []Tag) string {
	var parts []string
	for _, t := range tags {
		parts = append(parts, "`["+strings.TrimSpace(t.Spec+" "+t.Option)+": "+strings.Join(t.Values, " or ")+"]`")
	}
	return strings.Join(parts, " ")
}

// LintRunnable checks the runnable profile on top of the others: FMT-17 findings
// become errors and every row and invariant needs a scenario under every
// combination of option values, or an `inspect:` check (FMT-21).
func LintRunnable(r Repo) []Issue {
	e, _ := gather(r)
	var out []Issue
	for _, i := range LintExtras(r) {
		if i.Rule == "FMT-17" {
			i.Warning = false
			out = append(out, i)
		}
	}
	if len(r.Checks) == 0 {
		out = append(out, Issue{File: "checks/", Rule: "FMT-21", Message: "no checks/*.yaml: the runnable profile needs scenarios"})
	}

	// Dimensions: this spec's options, plus every option of another spec that a tag or `when` names.
	type dim struct {
		key    string
		values [][]string
	}
	var dims []dim
	names := make([]string, 0, len(e.options))
	for n := range e.options {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		o := e.options[n]
		d := dim{key: n}
		if o.Many {
			for mask := 1; mask < 1<<len(o.Values); mask++ {
				var set []string
				for i, v := range o.Values {
					if mask&(1<<i) != 0 {
						set = append(set, v)
					}
				}
				d.values = append(d.values, set)
			}
		} else {
			for _, v := range o.Values {
				d.values = append(d.values, []string{v})
			}
		}
		if len(d.values) > 0 {
			dims = append(dims, d)
		}
	}
	foreign := map[string]map[string]bool{}
	note := func(tags []Tag) {
		for _, t := range tags {
			if t.Spec == "" {
				continue
			}
			if foreign[t.Key()] == nil {
				foreign[t.Key()] = map[string]bool{}
			}
			for _, v := range t.Values {
				foreign[t.Key()][v] = true
			}
		}
	}
	for _, row := range e.rows {
		note(row.Tags)
	}
	for _, inv := range e.invs {
		note(inv.Tags)
	}
	for _, s := range e.scenarios {
		note(s.When)
	}
	fkeys := make([]string, 0, len(foreign))
	for k := range foreign {
		fkeys = append(fkeys, k)
	}
	sort.Strings(fkeys)
	for _, k := range fkeys {
		d := dim{key: k, values: [][]string{{"(another value)"}}}
		vals := make([]string, 0, len(foreign[k]))
		for v := range foreign[k] {
			vals = append(vals, v)
		}
		sort.Strings(vals)
		for _, v := range vals {
			d.values = append(d.values, []string{v})
		}
		dims = append(dims, d)
	}
	total := 1
	for _, d := range dims {
		total *= len(d.values)
		if total > maxCombos {
			return append(out, Issue{File: "specs/", Rule: "FMT-21", Message: fmt.Sprintf("more than %d combinations of option values: too many to check, use fewer options", maxCombos)})
		}
	}

	type target struct {
		id, file string
		line     int
		tags     []Tag
	}
	var targets []target
	for id, row := range e.rows {
		if !row.Inspect() {
			targets = append(targets, target{id, e.rowFile[id], row.Line, row.Tags})
		}
	}
	for id, inv := range e.invs {
		targets = append(targets, target{id, e.invFile[id], inv.Line, inv.Tags})
	}
	sort.Slice(targets, func(i, j int) bool {
		if targets[i].file != targets[j].file {
			return targets[i].file < targets[j].file
		}
		return targets[i].line < targets[j].line
	})
	covering := map[string][]Scenario{}
	for _, s := range e.scenarios {
		for _, id := range s.Covers {
			covering[id] = append(covering[id], s)
		}
	}
	for _, t := range targets {
		if len(covering[t.id]) == 0 {
			out = append(out, Issue{File: t.file, Line: t.line, Rule: "FMT-21", Message: t.id + " is covered by no scenario; add one to checks/ or start its Verified by with `inspect:`"})
			continue
		}
		idx := make([]int, len(dims))
		for n := 0; n < total; n++ {
			c := Choices{}
			for i, d := range dims {
				c[d.key] = d.values[idx[i]]
			}
			if Applies(t.tags, c) {
				ok := false
				for _, s := range covering[t.id] {
					if Applies(s.When, c) {
						ok = true
						break
					}
				}
				if !ok {
					var parts []string
					for _, d := range dims {
						parts = append(parts, d.key+"="+strings.Join(c[d.key], ","))
					}
					out = append(out, Issue{File: t.file, Line: t.line, Rule: "FMT-21", Message: fmt.Sprintf("%s has no scenario when %s", t.id, strings.Join(parts, " "))})
					break
				}
			}
			for i := range idx {
				if idx[i]++; idx[i] < len(dims[i].values) {
					break
				}
				idx[i] = 0
			}
		}
	}
	return out
}
