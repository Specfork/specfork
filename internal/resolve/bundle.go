package resolve

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/specfork/specfork/internal/source"
	"github.com/specfork/specfork/internal/spec"
)

// Bundle is the flattened output (CMP-7..9): file path → content, in order.
type Bundle struct {
	Paths []string
	Files map[string][]byte
	// Options are the option values the bundle was built with (CMP-12).
	Options Options
}

// ManifestFile is the bundle's machine-readable summary (CMP-12), read by `specfork check`.
const ManifestFile = "bundle.json"

// Manifest is bundle.json.
type Manifest struct {
	Root  string         `json:"root"`
	Specs []ManifestSpec `json:"specs"`
}

// ManifestSpec is one spec of a bundle.
type ManifestSpec struct {
	Name    string              `json:"name"`
	Version string              `json:"version"`
	SHA     string              `json:"sha"`
	Dir     string              `json:"dir"`
	Options map[string]OptValue `json:"options,omitempty"`
	Left    []string            `json:"not_in_this_build,omitempty"`
}

// Dir is the bundle folder of a spec: "@scope/name" → "scope/name".
func Dir(name string) string { return strings.TrimPrefix(name, "@") }

type override struct {
	value string
	by    string
}

type loaded struct {
	node    *Node
	files   map[string][]byte // repo-relative path → content
	ids     map[string]string // local requirement or invariant ID → repo-relative file
	fm      spec.FrontMatter
	areas   []spec.Area
	options []spec.Option
	ops     map[string]bool
	left    map[string]bool // local IDs that do not apply to the chosen options
}

var (
	globalRefRe = regexp.MustCompile("`(@[a-z0-9-]+/[a-z0-9-]+)(?::([A-Z][A-Z0-9]*-I?[0-9]+))?`")
	idLinkRe    = regexp.MustCompile(`\[([A-Z][A-Z0-9]*-I?[0-9]+)\]\(([^)\s#]+\.md)\)`)
)

const notInBuild = " (not in this build)"

// FetchError means a spec file could not be fetched (CLI-9, exit 3).
type FetchError struct{ err error }

func (e *FetchError) Error() string { return e.err.Error() }
func (e *FetchError) Unwrap() error { return e.err }

// Build fetches every selected spec, settles the options and writes the bundle in memory.
func Build(sel *Selection, f source.Fetcher, bo BuildOptions) (*Bundle, error) {
	specs := map[string]*loaded{}
	for _, n := range sel.Order {
		l := &loaded{node: n, files: map[string][]byte{}, ids: map[string]string{}, ops: map[string]bool{}, left: map[string]bool{}}
		for _, p := range n.paths() {
			b, err := f.File(n.Repo, n.SHA, p)
			if err != nil {
				return nil, &FetchError{fmt.Errorf("%s@%s %s: %w", n.Name, n.Version, p, err)}
			}
			l.files[p] = b
		}
		l.fm, _ = spec.ParseFrontMatter(l.files["README.md"])
		for _, p := range n.Snapshot.Files {
			a := spec.ParseArea(p, l.files[p])
			for _, row := range a.Rows {
				l.ids[row.ID] = p
			}
			for _, inv := range a.Invariants {
				l.ids[inv.ID] = p
			}
			for _, op := range a.Operations {
				l.ops[op.Name] = true
			}
			l.options = append(l.options, a.Options...)
			l.areas = append(l.areas, a)
		}
		specs[n.Name] = l
	}
	reach := reachable(sel, specs)

	effective, err := overrides(sel, specs, reach)
	if err != nil {
		return nil, err
	}
	chosen, err := choose(sel, specs, reach, bo)
	if err != nil {
		return nil, err
	}

	// What applies (CMP-12). A tag on another spec's option must name something real (FMT-16).
	for _, n := range sel.Order {
		l := specs[n.Name]
		c := chosen.choicesFor(n.Name)
		mark := func(id string, tags []spec.Tag) error {
			for _, t := range tags {
				if t.Spec == "" {
					continue
				}
				if !reach[n.Name][t.Spec] {
					return fmt.Errorf("%s:%s is tagged with %s, which is not in its requires", n.Name, id, t.Spec)
				}
				if _, ok := chosen[t.Spec][t.Option]; !ok {
					return fmt.Errorf("%s:%s is tagged with %s:%s, but %s@%s has no such option", n.Name, id, t.Spec, t.Option, t.Spec, specs[t.Spec].node.Version)
				}
			}
			if !spec.Applies(tags, c) {
				l.left[id] = true
			}
			return nil
		}
		for _, a := range l.areas {
			for _, row := range a.Rows {
				if err := mark(row.ID, row.Tags); err != nil {
					return nil, err
				}
			}
			for _, inv := range a.Invariants {
				if err := mark(inv.ID, inv.Tags); err != nil {
					return nil, err
				}
			}
		}
	}

	b := &Bundle{Files: map[string][]byte{}, Options: chosen}
	checks := map[string][]string{}
	for _, n := range sel.Order {
		l := specs[n.Name]
		for _, p := range n.Snapshot.Checks {
			out, kept, err := filterChecks(n, p, l, specs, reach, chosen.choicesFor(n.Name))
			if err != nil {
				return nil, err
			}
			if kept > 0 {
				l.files[p] = out
				checks[n.Name] = append(checks[n.Name], p)
			}
		}
	}
	b.add("BUNDLE.md", bundleMD(sel, effective, specs, chosen, checks))
	man := Manifest{Root: sel.Root}
	for _, n := range sel.Order {
		l := specs[n.Name]
		for _, p := range append([]string{"README.md"}, n.Snapshot.Files...) {
			out := rewrite(string(l.files[p]), n.Name, p, specs, effective)
			b.add(path.Join(Dir(n.Name), p), []byte(out))
		}
		for _, p := range checks[n.Name] {
			b.add(path.Join(Dir(n.Name), p), l.files[p])
		}
		man.Specs = append(man.Specs, ManifestSpec{Name: n.Name, Version: n.Version.String(), SHA: n.SHA, Dir: Dir(n.Name), Options: chosen[n.Name], Left: sortedIDs(l.left)})
	}
	mj, _ := json.MarshalIndent(man, "", "  ")
	b.add(ManifestFile, append(mj, '\n'))
	return b, nil
}

func (n *Node) paths() []string {
	return append(append([]string{"README.md"}, n.Snapshot.Files...), n.Snapshot.Checks...)
}

// sortedIDs orders IDs by prefix, requirements before invariants, then number.
func sortedIDs(set map[string]bool) []string {
	out := sortedNames(set)
	key := func(id string) (string, bool, int) {
		i := strings.LastIndex(id, "-")
		num := id[i+1:]
		inv := strings.HasPrefix(num, "I")
		n := 0
		fmt.Sscanf(strings.TrimPrefix(num, "I"), "%d", &n)
		return id[:i], inv, n
	}
	sort.SliceStable(out, func(i, j int) bool {
		pi, ii, ni := key(out[i])
		pj, ij, nj := key(out[j])
		if pi != pj {
			return pi < pj
		}
		if ii != ij {
			return !ii
		}
		return ni < nj
	})
	return out
}

// filterChecks keeps the scenarios of one checks file that apply to the chosen
// options (CMP-12) and checks every operation they use exists (FMT-19).
func filterChecks(n *Node, p string, l *loaded, specs map[string]*loaded, reach map[string]map[string]bool, c spec.Choices) ([]byte, int, error) {
	scenarios, issues := spec.ParseScenarios(p, l.files[p])
	if len(issues) > 0 {
		return nil, 0, fmt.Errorf("%s@%s %s", n.Name, n.Version, issues[0])
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(l.files[p], &doc); err != nil || len(doc.Content) == 0 || doc.Content[0].Kind != yaml.SequenceNode {
		return nil, 0, fmt.Errorf("%s@%s %s: not a list of scenarios", n.Name, n.Version, p)
	}
	seq := doc.Content[0]
	var keep []*yaml.Node
	for i, s := range scenarios {
		for j, st := range s.Steps {
			known := l.ops[st.Do] || spec.ReservedOps[st.Do]
			for dep := range reach[n.Name] {
				known = known || specs[dep].ops[st.Do]
			}
			if !known {
				return nil, 0, fmt.Errorf("%s@%s %s: scenario %s step %d uses operation %q, which neither this spec nor a spec it requires declares", n.Name, n.Version, p, s.ID, j+1, st.Do)
			}
		}
		var covers []string
		for _, id := range s.Covers {
			if !l.left[id] {
				covers = append(covers, id)
			}
		}
		if !spec.Applies(s.When, c) || len(covers) == 0 {
			continue
		}
		item := seq.Content[i]
		for k := 0; k+1 < len(item.Content); k += 2 {
			if item.Content[k].Value == "covers" && len(covers) != len(s.Covers) {
				var nodes []*yaml.Node
				for _, cn := range item.Content[k+1].Content {
					if !l.left[cn.Value] {
						nodes = append(nodes, cn)
					}
				}
				item.Content[k+1].Content = nodes
			}
		}
		keep = append(keep, item)
	}
	seq.Content = keep
	out, err := yaml.Marshal(&doc)
	return out, len(keep), err
}

// reachable maps each spec to everything it requires, directly or not.
func reachable(sel *Selection, specs map[string]*loaded) map[string]map[string]bool {
	reach := map[string]map[string]bool{}
	var walk func(name string, into map[string]bool)
	walk = func(name string, into map[string]bool) {
		for dep := range specs[name].node.Snapshot.Requires {
			if !into[dep] {
				into[dep] = true
				walk(dep, into)
			}
		}
	}
	for _, n := range sel.Order {
		reach[n.Name] = map[string]bool{}
		walk(n.Name, reach[n.Name])
	}
	return reach
}

func (b *Bundle) add(p string, content []byte) {
	b.Paths = append(b.Paths, p)
	b.Files[p] = content
}

// overrides validates CMP-4 and CMP-5 and returns global ID → effective override.
func overrides(sel *Selection, specs map[string]*loaded, reach map[string]map[string]bool) (map[string]override, error) {
	byTarget := map[string][]override{}
	for _, n := range sel.Order {
		for _, gid := range sortedKeys(n.Snapshot.Overrides) {
			m := spec.GlobalIDRe.FindStringSubmatch(gid)
			if m == nil {
				return nil, fmt.Errorf("%s overrides %q: not a global ID", n.Name, gid)
			}
			target, id := m[1], m[2]
			if !reach[n.Name][target] {
				return nil, fmt.Errorf("%s overrides %s, but %s is not in its requires", n.Name, gid, target)
			}
			if _, ok := specs[target].ids[id]; !ok {
				return nil, fmt.Errorf("%s overrides %s, which %s@%s doesn't define", n.Name, gid, target, specs[target].node.Version)
			}
			byTarget[gid] = append(byTarget[gid], override{value: n.Snapshot.Overrides[gid], by: n.Name})
		}
	}
	out := map[string]override{}
	for gid, list := range byTarget {
		var rootO *override
		for i := range list {
			if list[i].by == sel.Root {
				rootO = &list[i]
			}
		}
		if rootO != nil {
			out[gid] = *rootO
			continue
		}
		for _, o := range list[1:] {
			if o.value != list[0].value {
				return nil, fmt.Errorf("conflicting overrides of %s by %s and %s; the root spec must override it", gid, list[0].by, o.by)
			}
		}
		out[gid] = list[0]
	}
	return out, nil
}

// rewrite applies CMP-8, CMP-9 and CMP-12 to one file of spec name at repo path p.
func rewrite(content, name, p string, specs map[string]*loaded, eff map[string]override) string {
	here := path.Join(Dir(name), p)
	rel := func(target string) string {
		r, err := filepath.Rel(path.Dir(here), target)
		if err != nil {
			return target
		}
		return filepath.ToSlash(r)
	}
	me := specs[name]
	ids := me.ids
	var bareLeft *regexp.Regexp
	if len(me.left) > 0 {
		var alts []string
		for id := range me.left {
			alts = append(alts, regexp.QuoteMeta(id))
		}
		sort.Strings(alts)
		bareLeft = regexp.MustCompile(`\b(` + strings.Join(alts, "|") + `)\b`)
	}
	var out []string
	for _, line := range strings.Split(content, "\n") {
		cells := spec.SplitRow(line)
		if len(cells) >= 3 && spec.AnyIDRe.MatchString(cells[0]) {
			if _, own := ids[cells[0]]; own {
				if me.left[cells[0]] {
					continue
				}
				_, cells[1] = spec.ParseTags(cells[1])
				gid := name + ":" + cells[0]
				cells[0] = gid
				if o, ok := eff[gid]; ok {
					if strings.EqualFold(strings.TrimSpace(o.value), "removed") {
						cells[1] = fmt.Sprintf("Removed (by %s)", o.by)
					} else {
						cells[1] = fmt.Sprintf("%s (override by %s)", o.value, o.by)
					}
				}
				line = "| " + strings.Join(cells, " | ") + " |"
			}
		}
		// Text already settled is parked so a later pass can't touch it again.
		var parked []string
		park := func(s string) string {
			parked = append(parked, s)
			return fmt.Sprintf("\x00%d\x00", len(parked)-1)
		}
		line = idLinkRe.ReplaceAllStringFunc(line, func(m string) string {
			sm := idLinkRe.FindStringSubmatch(m)
			if _, own := ids[sm[1]]; !own {
				return m
			}
			if me.left[sm[1]] {
				return park(name + ":" + sm[1] + notInBuild)
			}
			return park(fmt.Sprintf("[%s:%s](%s)", name, sm[1], sm[2]))
		})
		line = globalRefRe.ReplaceAllStringFunc(line, func(m string) string {
			sm := globalRefRe.FindStringSubmatch(m)
			target, id := sm[1], sm[2]
			t, ok := specs[target]
			if !ok {
				return m
			}
			if id == "" {
				return park(fmt.Sprintf("[%s](%s)", m, rel(path.Join(Dir(target), "README.md"))))
			}
			if t.left[id] {
				return park(m + notInBuild)
			}
			f, ok := t.ids[id]
			if !ok {
				return m
			}
			return park(fmt.Sprintf("[%s](%s)", m, rel(path.Join(Dir(target), f))))
		})
		if bareLeft != nil {
			line = bareLeft.ReplaceAllStringFunc(line, func(m string) string { return park(m + notInBuild) })
		}
		for i := len(parked) - 1; i >= 0; i-- {
			line = strings.Replace(line, fmt.Sprintf("\x00%d\x00", i), parked[i], 1)
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func bundleMD(sel *Selection, eff map[string]override, specs map[string]*loaded, chosen Options, checks map[string][]string) []byte {
	var b strings.Builder
	root := sel.Order[len(sel.Order)-1]
	fmt.Fprintf(&b, "# Bundle: %s@%s\n\n", root.Name, root.Version)
	b.WriteString("Build **" + root.Name + "**. Every spec below is part of it: dependencies come first and the root last. ")
	b.WriteString("Requirement IDs are global (`@scope/name:ID`); each `Verified by` cell is an acceptance check to automate. ")
	b.WriteString("Rows marked `override by` or `Removed (by …)` were changed by a spec that requires them; follow the changed text.\n\n")
	b.WriteString("| # | Spec | Version | Commit | Repo | Licence | Derived from |\n|---|---|---|---|---|---|---|\n")
	for i, n := range sel.Order {
		derived := "–"
		if d := n.Spec.DerivedFrom; d != nil {
			derived = d.Repo
			if d.License != "" {
				derived += " (" + d.License + ")"
			}
		}
		sha := n.SHA
		if len(sha) > 12 {
			sha = sha[:12]
		}
		fmt.Fprintf(&b, "| %d | [%s](%s/README.md) | %s | `%s` | https://github.com/%s | %s | %s |\n",
			i+1, n.Name, Dir(n.Name), n.Version, sha, n.Repo, n.Spec.License, derived)
	}
	if len(eff) > 0 {
		b.WriteString("\n## Overrides applied\n\n")
		var keys []string
		for k := range eff {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "- `%s` by %s: %s\n", k, eff[k].by, eff[k].value)
		}
	}
	hasOptions, hasLeft, hasChecks := false, false, len(checks) > 0
	for _, n := range sel.Order {
		hasOptions = hasOptions || len(specs[n.Name].options) > 0
		hasLeft = hasLeft || len(specs[n.Name].left) > 0
	}
	if hasOptions {
		b.WriteString("\n## Options\n\nThis bundle was made for these answers. It holds only the requirements that apply to them.\n\n")
		b.WriteString("| Spec | Option | Question | Chosen |\n|---|---|---|---|\n")
		for _, n := range sel.Order {
			for _, o := range specs[n.Name].options {
				fmt.Fprintf(&b, "| %s | %s | %s | %s |\n", n.Name, o.Name, o.Question, strings.Join(chosen[n.Name][o.Name].Values, ", "))
			}
		}
	}
	if hasLeft {
		b.WriteString("\n## Not in this build\n\nThese requirements belong to other answers and are left out. Do not build them.\n\n")
		for _, n := range sel.Order {
			if left := sortedIDs(specs[n.Name].left); len(left) > 0 {
				fmt.Fprintf(&b, "- %s: %s\n", n.Name, strings.Join(left, ", "))
			}
		}
	}
	if hasChecks {
		b.WriteString("\n## Checks\n\nThe `checks/*.yaml` files are scenarios a program plays against the finished build: ")
		b.WriteString("`specfork check " + "--driver \"<command>\"`. The driver is a small program you write: it reads one JSON line per step ")
		b.WriteString("`{\"op\", \"as\", \"with\"}` on stdin, performs the operation on the build, and answers with one JSON line, ")
		b.WriteString("`{\"ok\": true, \"result\": {…}}` or `{\"ok\": false, \"error\": \"<code>\"}`. ")
		b.WriteString("Operations are listed under `## Operations` in each area; `reset` empties the build's data and `advance_time` moves its clock by `seconds`.\n")
	}
	b.WriteString("\n## Files\n\n")
	for _, n := range sel.Order {
		fmt.Fprintf(&b, "- %s: `%s/README.md`", n.Name, Dir(n.Name))
		for _, f := range append(append([]string{}, n.Snapshot.Files...), checks[n.Name]...) {
			fmt.Fprintf(&b, ", `%s/%s`", Dir(n.Name), f)
		}
		b.WriteString("\n")
	}
	return []byte(b.String())
}

// Write writes the bundle to dir, replacing an earlier bundle there.
func (b *Bundle) Write(dir string) error {
	if st, err := os.Stat(dir); err == nil && st.IsDir() {
		entries, _ := os.ReadDir(dir)
		if len(entries) > 0 {
			if _, err := os.Stat(filepath.Join(dir, "BUNDLE.md")); err != nil {
				return fmt.Errorf("%s exists and is not a bundle; choose another --out", dir)
			}
			if err := os.RemoveAll(dir); err != nil {
				return err
			}
		}
	}
	for _, p := range b.Paths {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(full, b.Files[p], 0o644); err != nil {
			return err
		}
	}
	return nil
}

// Markdown concatenates the bundle into one document, BUNDLE.md first (MCP-2).
func (b *Bundle) Markdown() string {
	var s strings.Builder
	for i, p := range b.Paths {
		if p == ManifestFile {
			continue
		}
		if i > 0 {
			fmt.Fprintf(&s, "\n\n---\n\n<!-- file: %s -->\n\n", p)
		}
		s.Write(b.Files[p])
	}
	return s.String()
}
