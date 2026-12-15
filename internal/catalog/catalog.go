// Package catalog checks the planned list of category specs and their drafts
// (CAT).
package catalog

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/specfork/specfork/internal/spec"
)

// Planned size of the list, reserve excluded (CAT-1).
const (
	MinEntries = 12
	MaxEntries = 18
)

// App is one open-source app a category spec is built from.
type App struct {
	Name    string
	License string // as written in the list, e.g. "AGPL-3.0, without `ee/`"
}

// Entry is one row of catalog/list.md.
type Entry struct {
	Order       int
	Name        string
	Published   bool // the Name cell links to the published spec (CAT-10)
	Group       string
	Inspired    []string
	Apps        []App
	Generalizes string // existing spec name, or ""
	Reserve     bool
	Line        int
}

// List is catalog/list.md parsed.
type List struct {
	Entries []Entry
}

var (
	nameRe    = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
	linkRe    = regexp.MustCompile(`^\[([^\]]+)\]\([^)]+\)$`)
	generalRe = regexp.MustCompile("^`(@specfork/[a-z0-9-]+)`")
	inspireRe = regexp.MustCompile(`^Inspired by apps like (.+)\.$`)
)

// ParseList reads the list (CAT-1). Rows sit in tables under "## <group>";
// "## Reserve" holds spares.
func ParseList(b []byte) (List, error) {
	var l List
	group := ""
	sc := bufio.NewScanner(bytes.NewReader(b))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "## ") {
			group = strings.TrimPrefix(line, "## ")
			continue
		}
		cells := spec.SplitRow(line)
		if len(cells) != 5 || cells[0] == "Order" || strings.HasPrefix(cells[0], "-") {
			continue
		}
		order, err := strconv.Atoi(cells[0])
		if err != nil {
			return l, fmt.Errorf("line %d: order %q is not a number", n, cells[0])
		}
		e := Entry{Order: order, Name: cells[1], Group: group, Reserve: group == "Reserve", Line: n}
		if m := linkRe.FindStringSubmatch(e.Name); m != nil {
			e.Name, e.Published = m[1], true
		}
		for _, p := range splitTop(cells[2]) {
			e.Inspired = append(e.Inspired, p)
		}
		for _, a := range splitTop(cells[3]) {
			app := App{Name: a}
			if i := strings.Index(a, " ("); i > 0 && strings.HasSuffix(a, ")") {
				app = App{Name: a[:i], License: a[i+2 : len(a)-1]}
			}
			e.Apps = append(e.Apps, app)
		}
		if m := generalRe.FindStringSubmatch(cells[4]); m != nil {
			e.Generalizes = m[1]
		}
		l.Entries = append(l.Entries, e)
	}
	return l, sc.Err()
}

// splitTop splits on commas outside parentheses.
func splitTop(s string) []string {
	var out []string
	depth, start := 0, 0
	for i, c := range s {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, strings.TrimSpace(s[start:i]))
				start = i + 1
			}
		}
	}
	if last := strings.TrimSpace(s[start:]); last != "" {
		out = append(out, last)
	}
	return out
}

// Planned returns the entries that are not spares, in order of work.
func (l List) Planned() []Entry {
	var out []Entry
	for _, e := range l.Entries {
		if !e.Reserve {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Order < out[j].Order })
	return out
}

// Brands returns every product and app named in the list, reserve included (CAT-8).
func (l List) Brands() []string {
	seen := map[string]bool{}
	var out []string
	for _, e := range l.Entries {
		names := append([]string{}, e.Inspired...)
		for _, a := range e.Apps {
			names = append(names, a.Name)
		}
		for _, b := range names {
			if !seen[b] {
				seen[b] = true
				out = append(out, b)
			}
		}
	}
	return out
}

// CheckList returns problems with the list against CAT-1; registered holds the
// names in registry/names.json.
func CheckList(l List, registered map[string]bool) []string {
	var out []string
	bad := func(e Entry, f string, a ...any) {
		out = append(out, fmt.Sprintf("line %d (%s): %s", e.Line, e.Name, fmt.Sprintf(f, a...)))
	}
	if n := len(l.Planned()); n < MinEntries || n > MaxEntries {
		out = append(out, fmt.Sprintf("%d planned entries, want %d–%d", n, MinEntries, MaxEntries))
	}
	orders := map[int]bool{}
	names := map[string]bool{}
	brands := l.Brands()
	for _, e := range l.Entries {
		if e.Order < 1 || orders[e.Order] {
			bad(e, "order %d is not positive or is used twice", e.Order)
		}
		orders[e.Order] = true
		if !nameRe.MatchString(e.Name) || names[e.Name] {
			bad(e, "name is not [a-z0-9-] or is used twice")
		}
		names[e.Name] = true
		if len(e.Inspired) == 0 || e.Group == "" {
			bad(e, "a field is empty")
		}
		if len(e.Apps) < 2 || len(e.Apps) > 4 {
			bad(e, "%d apps, want 2–4", len(e.Apps))
		}
		full := "@specfork/" + e.Name
		if e.Generalizes != "" && e.Generalizes != full {
			bad(e, "generalizes %s, which is not the same name", e.Generalizes)
		}
		if reg := registered[full]; reg != (e.Published || e.Generalizes != "") {
			bad(e, "registered=%v but neither generalized nor linked as published", reg)
		}
		for _, b := range brands {
			if containsBrand(e.Name, b) {
				bad(e, "name contains product %q", b)
			}
		}
	}
	return out
}

// ordinaryWords are product names that are also everyday words: they count only
// when capitalised, and in a spec's body they are left to review (CAT-8).
var ordinaryWords = map[string]bool{
	"AFFiNE": true, "Asana": true, "Bruno": true, "Confluence": true, "Discord": true, "Doodle": true,
	"Gemini": true, "Ghost": true, "Insomnia": true, "Intercom": true, "Linear": true, "Looker": true,
	"Make": true, "Memos": true, "Notion": true, "Obsidian": true, "Plane": true, "Plausible": true,
	"Postman": true, "Slack": true, "Tableau": true, "Taiga": true, "Twenty": true, "Umami": true,
}

// stackWords name languages, frameworks, databases and vendors (CAT-8).
var stackWords = []string{
	"React", "Vue", "Angular", "Svelte", "Next.js", "Nuxt", "Django", "Laravel", "Rails",
	"Spring Boot", "Node.js", "Deno", "PostgreSQL", "Postgres", "MySQL", "SQLite", "MongoDB",
	"Redis", "Elasticsearch", "Kafka", "RabbitMQ", "Docker", "Kubernetes", "AWS", "Azure", "GCP",
	"Python", "Java", "JavaScript", "TypeScript", "PHP", "Golang", "Kotlin", "Tailwind",
	"Stripe", "Twilio", "SendGrid",
}

// containsBrand reports whether s names product b as a whole word: ignoring case
// unless b is an ordinary word, and also in hyphenated form ("google-docs").
func containsBrand(s, b string) bool {
	if ordinaryWords[b] {
		return wordIn(s, b)
	}
	s, b = strings.ToLower(s), strings.ToLower(b)
	return wordIn(s, b) || wordIn(s, strings.ReplaceAll(b, " ", "-"))
}

func wordIn(s, w string) bool {
	for i := 0; ; {
		j := strings.Index(s[i:], w)
		if j < 0 {
			return false
		}
		j += i
		end := j + len(w)
		if (j == 0 || !isWordByte(s[j-1])) && (end == len(s) || !isWordByte(s[end])) {
			return true
		}
		i = j + 1
	}
}

func isWordByte(c byte) bool {
	return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
}

// section returns the lines under "## title" up to the next "## " heading, and
// the body without them.
func section(lines []string, title string) (in, rest []string) {
	inside := false
	for _, l := range lines {
		if strings.HasPrefix(l, "## ") {
			inside = strings.TrimSpace(l[3:]) == title
		}
		if inside {
			in = append(in, l)
		} else {
			rest = append(rest, l)
		}
	}
	return in, rest
}

// tableRows returns the cells of each table row in lines, header first.
func tableRows(lines []string) [][]string {
	var out [][]string
	for _, l := range lines {
		cells := spec.SplitRow(l)
		if len(cells) < 2 || strings.HasPrefix(cells[0], "-") {
			continue
		}
		out = append(out, cells)
	}
	return out
}

// CheckDraft returns problems with one draft in catalog/drafts/<name>
// (CAT-4, CAT-8). known holds names a draft may require: registered ones and
// the other drafts.
func CheckDraft(dir string, l List, known map[string]bool) []string {
	name := filepath.Base(dir)
	var out []string
	bad := func(f string, a ...any) { out = append(out, name+": "+fmt.Sprintf(f, a...)) }

	var entry *Entry
	for i, e := range l.Entries {
		if e.Name == name && !e.Reserve {
			entry = &l.Entries[i]
		}
	}
	if entry == nil {
		bad("not a planned entry in the list (CAT-10)")
		return out
	}
	brands := l.Brands()

	filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		if filepath.Ext(p) != ".md" {
			bad("%s is not Markdown (CAT-8)", rel)
		}
		for _, b := range brands {
			if containsBrand(rel, b) {
				bad("file name %s names %q (CAT-8)", rel, b)
			}
		}
		return nil
	})

	r, err := spec.LoadDir(dir)
	if err != nil {
		bad("%v", err)
		return out
	}
	for _, i := range append(spec.Lint(r), spec.LintCheap(r)...) {
		if !i.Warning {
			bad("lint: %s (CAT-8)", i)
		}
	}
	fm, err := spec.ParseFrontMatter(r.Readme)
	if err != nil {
		return out // reported by lint
	}
	if fm.Name != "@specfork/"+name {
		bad("front matter name %q, want @specfork/%s (CAT-8)", fm.Name, name)
	}
	if fm.License != "CC-BY-4.0" {
		bad("license %q, want CC-BY-4.0 (CAT-8)", fm.License)
	}
	if fm.DerivedFrom == nil || fm.DerivedFrom.Repo == "" {
		bad("no derived_from naming the main source (CAT-8)")
	}
	for req := range fm.Requires {
		if !known[req] {
			bad("requires %s, which is neither published nor drafted (CAT-8)", req)
		}
	}
	for _, b := range brands {
		for _, f := range append([]string{fm.Summary}, fm.Tags...) {
			if containsBrand(f, b) {
				bad("summary or tag %q names %q (CAT-8)", f, b)
			}
		}
	}

	_, body, _ := spec.SplitFrontMatter(r.Readme)
	lines := strings.Split(string(body), "\n")
	if !strings.Contains(string(body), "not affiliated") || !strings.Contains(string(body), "endorsed") {
		bad("README doesn't say it is not affiliated with or endorsed by the apps' owners (CAT-8)")
	}

	apps := map[string]bool{}
	for _, a := range entry.Apps {
		apps[a.Name] = true
	}
	sources, lines := section(lines, "Sources")
	rows := tableRows(sources)
	if len(rows) == 0 || strings.Join(rows[0], "|") != "App|Repo|Commit|Licence" {
		bad("no `## Sources` table `App | Repo | Commit | Licence` (CAT-8)")
	} else {
		seen := map[string]bool{}
		for _, row := range rows[1:] {
			seen[row[0]] = true
			if !apps[row[0]] {
				bad("Sources lists %q, not in its list entry (CAT-8)", row[0])
			}
		}
		for a := range apps {
			if !seen[a] {
				bad("Sources is missing %q (CAT-8)", a)
			}
		}
	}

	prefixes := map[string]bool{"out": true}
	for _, a := range r.Areas {
		prefixes[a.Prefix] = true
	}
	features, lines := section(lines, "Features")
	rows = tableRows(features)
	if len(rows) < 2 || len(rows[0]) < 3 || rows[0][0] != "Feature" || rows[0][1] != "Area" {
		bad("no `## Features` table `Feature | Area | <apps>` (CAT-4)")
	} else {
		for _, a := range rows[0][2:] {
			if !apps[a] {
				bad("Features column %q is not an app of its list entry (CAT-4)", a)
			}
		}
		for _, row := range rows[1:] {
			if !prefixes[row[1]] {
				bad("feature %q is in area %q, which doesn't exist (use a prefix or out) (CAT-4)", row[0], row[1])
			}
		}
	}

	var rest []string
	inspired := 0
	for _, line := range lines {
		m := inspireRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			rest = append(rest, line)
			continue
		}
		inspired++
		for _, p := range strings.Split(strings.ReplaceAll(m[1], " and ", ", "), ", ") {
			if !contains(entry.Inspired, strings.TrimSpace(p)) {
				bad("inspired-by names %q, not in its list entry (CAT-8)", p)
			}
		}
	}
	if inspired != 1 {
		bad("%d inspired-by lines, want 1 (CAT-8)", inspired)
	}

	texts := map[string]string{"README.md": strings.Join(rest, "\n")}
	for _, a := range r.Areas {
		texts[a.File] = a.Raw
	}
	for file, t := range texts {
		for _, b := range brands {
			if !ordinaryWords[b] && containsBrand(t, b) {
				bad("%s names %q (CAT-8)", file, b)
			}
		}
		for _, w := range stackWords {
			if wordIn(t, w) {
				bad("%s names %q (CAT-8)", file, w)
			}
		}
	}
	sort.Strings(out)
	return out
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
