package spec

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Option is one row of an area's `## Options` table (FMT-15).
type Option struct {
	Name     string
	Question string
	Many     bool // `any of`: one or more values; otherwise exactly one
	Values   []string
	Default  []string
	File     string
	Line     int

	rawValues, rawDefault string
}

// Tag limits a row to some option values (FMT-16). Spec is empty for the row's own spec.
type Tag struct {
	Spec   string
	Option string
	Values []string
}

// Key names the option a tag or a scenario's `when` refers to: "option" for the
// spec's own, "@scope/name:option" for an option of a required spec.
func (t Tag) Key() string {
	if t.Spec == "" {
		return t.Option
	}
	return t.Spec + ":" + t.Option
}

// Invariant is one row of an area's `## Invariants` table (FMT-18).
type Invariant struct {
	ID         string
	Text       string
	AttackedBy string
	Tags       []Tag
	Line       int
}

// Attackers splits the Attacked by cell into scenario ids and whether a model attacks it.
func (i Invariant) Attackers() (scenarios []string, model bool) {
	for _, p := range strings.Split(i.AttackedBy, ",") {
		switch p = strings.Trim(strings.TrimSpace(p), "`"); p {
		case "":
		case "model":
			model = true
		default:
			scenarios = append(scenarios, p)
		}
	}
	return scenarios, model
}

// Operation is one row of an area's `## Operations` table (FMT-19).
type Operation struct {
	Name string
	Line int
}

// Choices holds chosen option values by Tag.Key.
type Choices map[string][]string

var (
	OptionNameRe = regexp.MustCompile(`^[a-z0-9-]{1,24}$`)
	valueRe      = regexp.MustCompile(`^[a-z0-9-]+$`)
	InvIDRe      = regexp.MustCompile(`^([A-Z][A-Z0-9]*)-I([0-9]+)$`)
	// AnyIDRe matches a requirement or invariant ID.
	AnyIDRe      = regexp.MustCompile(`^[A-Z][A-Z0-9]*-I?[0-9]+$`)
	tagInnerRe   = regexp.MustCompile(`^(?:(@[a-z0-9-]+/[a-z0-9-]+) )?([a-z0-9-]+): ([a-z0-9-]+(?: or [a-z0-9-]+)*)$`)
	valuesCellRe = regexp.MustCompile(`^(one|any) of:\s*(.+)$`)
	ScenarioIDRe = regexp.MustCompile(`^[a-z0-9-]+$`)
	stepRefRe    = regexp.MustCompile(`^\$([A-Za-z0-9_-]+)\.([A-Za-z0-9_.-]+)$`)
)

// Reserved operations every driver understands (FMT-19).
var ReservedOps = map[string]bool{"reset": true, "advance_time": true}

// ParseTags splits leading `[option: value]` tags off a cell (FMT-16).
func ParseTags(cell string) (tags []Tag, rest string) {
	rest = strings.TrimSpace(cell)
	for strings.HasPrefix(rest, "`[") {
		end := strings.Index(rest, "]`")
		if end < 0 {
			break
		}
		m := tagInnerRe.FindStringSubmatch(rest[2:end])
		if m == nil {
			break
		}
		tags = append(tags, Tag{Spec: m[1], Option: m[2], Values: strings.Split(m[3], " or ")})
		rest = strings.TrimSpace(rest[end+2:])
	}
	return tags, rest
}

// Applies reports whether every tag matches the choices: a tag matches when one of
// its values is among those chosen for its option.
func Applies(tags []Tag, c Choices) bool {
	for _, t := range tags {
		if !intersects(t.Values, c[t.Key()]) {
			return false
		}
	}
	return true
}

func intersects(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y {
				return true
			}
		}
	}
	return false
}

// Implies reports whether tags a guarantee tags b: for each tag of b, a has a tag
// on the same option whose values are all allowed by b (FMT-17).
func Implies(a, b []Tag) bool {
	for _, tb := range b {
		ok := false
		for _, ta := range a {
			if ta.Key() == tb.Key() && subset(ta.Values, tb.Values) {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func subset(a, b []string) bool {
	for _, x := range a {
		if !intersects([]string{x}, b) {
			return false
		}
	}
	return true
}

func splitList(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.Trim(strings.TrimSpace(p), "`"); p != "" {
			out = append(out, p)
		}
	}
	return out
}

// tableRows returns the data rows of the first table under "## title": cells and line numbers.
func tableRows(lines []string, title string, header ...string) (rows [][]string, at []int, found bool) {
	body, start, ok := sectionOf(lines, title)
	if !ok {
		return nil, nil, false
	}
	seenHeader := false
	for i, l := range body {
		cells := SplitRow(l)
		if cells == nil || sepRowRe.MatchString(strings.TrimSpace(l)) {
			continue
		}
		if !seenHeader {
			seenHeader = true
			if len(cells) > 0 && strings.EqualFold(cells[0], header[0]) {
				continue
			}
		}
		rows = append(rows, cells)
		at = append(at, start+1+i)
	}
	return rows, at, true
}

// parseExtras fills an area's options, invariants and operations.
func (a *Area) parseExtras() {
	lines := strings.Split(a.Raw, "\n")
	rows, at, _ := tableRows(lines, "Options", "Option")
	for i, c := range rows {
		for len(c) < 4 {
			c = append(c, "")
		}
		o := Option{Name: strings.Trim(c[0], "`"), Question: c[1], File: a.File, Line: at[i], rawValues: c[2], rawDefault: c[3]}
		if m := valuesCellRe.FindStringSubmatch(c[2]); m != nil {
			o.Many = m[1] == "any"
			o.Values = splitList(m[2])
		}
		o.Default = splitList(c[3])
		a.Options = append(a.Options, o)
	}
	rows, at, _ = tableRows(lines, "Invariants", "ID")
	for i, c := range rows {
		for len(c) < 3 {
			c = append(c, "")
		}
		tags, text := ParseTags(c[1])
		a.Invariants = append(a.Invariants, Invariant{ID: c[0], Text: text, AttackedBy: strings.Join(c[2:], " | "), Tags: tags, Line: at[i]})
	}
	rows, at, _ = tableRows(lines, "Operations", "Operation")
	for i, c := range rows {
		a.Operations = append(a.Operations, Operation{Name: strings.Trim(c[0], "`"), Line: at[i]})
	}
}

// Step is one action of a scenario (FMT-19).
type Step struct {
	Do     string
	Name   string
	As     string
	With   map[string]any
	Expect Expect
}

// Expect is what the runner compares a step's answer with; the driver never sees it (CHK-3).
type Expect struct {
	OK     bool
	Result map[string]any
	Error  string
	Set    bool
}

// Scenario is one entry of checks/<area>.yaml (FMT-19).
type Scenario struct {
	ID     string
	Covers []string
	When   []Tag
	Steps  []Step
	File   string
}

// RefName is the name later steps use for this step's result: its name, or its operation.
func (s Step) RefName() string {
	if s.Name != "" {
		return s.Name
	}
	return s.Do
}

type rawScenario struct {
	ID     string         `yaml:"id"`
	Covers []string       `yaml:"covers"`
	When   map[string]any `yaml:"when"`
	Steps  []struct {
		Do     string         `yaml:"do"`
		Name   string         `yaml:"name"`
		As     string         `yaml:"as"`
		With   map[string]any `yaml:"with"`
		Expect map[string]any `yaml:"expect"`
	} `yaml:"steps"`
}

// WhenTags turns a scenario's `when` mapping into tags. A key is "option" or
// "@scope/name:option"; a value is one value or a list of allowed values.
func WhenTags(when map[string]any) []Tag {
	keys := make([]string, 0, len(when))
	for k := range when {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out []Tag
	for _, k := range keys {
		t := Tag{Option: k}
		if i := strings.LastIndex(k, ":"); i > 0 {
			t.Spec, t.Option = k[:i], k[i+1:]
		}
		switch v := when[k].(type) {
		case []any:
			for _, x := range v {
				t.Values = append(t.Values, fmt.Sprint(x))
			}
		default:
			t.Values = []string{fmt.Sprint(v)}
		}
		out = append(out, t)
	}
	return out
}

// ParseScenarios reads one checks/*.yaml file. Shape problems come back as FMT-19 issues.
func ParseScenarios(file string, content []byte) ([]Scenario, []Issue) {
	var raw []rawScenario
	if err := yaml.Unmarshal(content, &raw); err != nil {
		return nil, []Issue{{File: file, Rule: "FMT-19", Message: "not a list of scenarios: " + err.Error()}}
	}
	var out []Scenario
	var issues []Issue
	bad := func(format string, args ...any) {
		issues = append(issues, Issue{File: file, Rule: "FMT-19", Message: fmt.Sprintf(format, args...)})
	}
	for n, r := range raw {
		s := Scenario{ID: r.ID, Covers: r.Covers, When: WhenTags(r.When), File: file}
		label := r.ID
		if !ScenarioIDRe.MatchString(r.ID) {
			label = fmt.Sprintf("scenario %d", n+1)
			bad("%s: id %q must be [a-z0-9-]", label, r.ID)
		}
		if len(r.Covers) == 0 {
			bad("%s: `covers` lists no requirement or invariant", label)
		}
		if len(r.Steps) == 0 {
			bad("%s: no steps", label)
		}
		for i, rs := range r.Steps {
			st := Step{Do: rs.Do, Name: rs.Name, As: rs.As, With: rs.With}
			if rs.Do == "" {
				bad("%s step %d: missing `do`", label, i+1)
			}
			okv, hasOK := rs.Expect["ok"]
			errv, hasErr := rs.Expect["error"]
			switch {
			case hasOK && hasErr, !hasOK && !hasErr:
				bad("%s step %d: `expect` must be {ok: true} or {error: code}", label, i+1)
			case hasOK:
				if b, _ := okv.(bool); !b {
					bad("%s step %d: `expect.ok` must be true; expect a failure with {error: code}", label, i+1)
				}
				st.Expect = Expect{OK: true, Set: true}
				if res, ok := rs.Expect["result"].(map[string]any); ok {
					st.Expect.Result = res
				}
			default:
				st.Expect = Expect{Error: fmt.Sprint(errv), Set: true}
			}
			s.Steps = append(s.Steps, st)
		}
		out = append(out, s)
	}
	return out, issues
}

// StepRefs lists the "$name.field" references in a step's inputs and expected result.
func StepRefs(v any) [][2]string {
	var out [][2]string
	switch x := v.(type) {
	case string:
		if m := stepRefRe.FindStringSubmatch(x); m != nil {
			out = append(out, [2]string{m[1], m[2]})
		}
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			out = append(out, StepRefs(x[k])...)
		}
	case []any:
		for _, e := range x {
			out = append(out, StepRefs(e)...)
		}
	}
	return out
}
