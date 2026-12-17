// Package catalog checks the planned list of commercial-app specs and their
// batch drafts (CAT).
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

// Size is the number of ranked entries the list must have (CAT-1).
const Size = 100

// Entry is one row of catalog/list.md.
type Entry struct {
	Rank         int
	Name         string
	Published    bool // the Name cell links to the published spec (CAT-10)
	Category     string
	Brands       []string
	Does         string
	Alternatives string
	Reserve      bool
	Line         int
}

// Batch is one line of the list's Batches section.
type Batch struct {
	N, From, To int
	Names       []string
	Line        int
}

// List is catalog/list.md parsed.
type List struct {
	Entries []Entry
	Batches []Batch
}

var (
	nameRe    = regexp.MustCompile(`^[a-z0-9-]{1,64}$`)
	linkRe    = regexp.MustCompile(`^\[([^\]]+)\]\([^)]+\)$`)
	batchRe   = regexp.MustCompile(`^(\d+)\. Ranks (\d+)–(\d+): (.+)$`)
	inspireRe = regexp.MustCompile(`^Inspired by apps like (.+)\.$`)
)

// ParseList reads the list (CAT-1). Rows sit in tables under "## <category>";
// "## Reserve" holds spares.
func ParseList(b []byte) (List, error) {
	var l List
	section := ""
	sc := bufio.NewScanner(bytes.NewReader(b))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "## ") {
			section = strings.TrimPrefix(line, "## ")
			continue
		}
		if section == "Batches" {
			if m := batchRe.FindStringSubmatch(line); m != nil {
				bn, _ := strconv.Atoi(m[1])
				from, _ := strconv.Atoi(m[2])
				to, _ := strconv.Atoi(m[3])
				l.Batches = append(l.Batches, Batch{N: bn, From: from, To: to, Names: strings.Split(m[4], ", "), Line: n})
			}
			continue
		}
		cells := spec.SplitRow(line)
		if len(cells) != 5 || cells[0] == "Rank" || strings.HasPrefix(cells[0], "-") {
			continue
		}
		rank, err := strconv.Atoi(cells[0])
		if err != nil {
			return l, fmt.Errorf("line %d: rank %q is not a number", n, cells[0])
		}
		e := Entry{Rank: rank, Name: cells[1], Category: section, Does: cells[3], Alternatives: cells[4], Reserve: section == "Reserve", Line: n}
		if m := linkRe.FindStringSubmatch(e.Name); m != nil {
			e.Name, e.Published = m[1], true
		}
		for _, br := range strings.Split(cells[2], ",") {
			if br = strings.TrimSpace(br); br != "" {
				e.Brands = append(e.Brands, br)
			}
		}
		l.Entries = append(l.Entries, e)
	}
	return l, sc.Err()
}

// Ranked returns the entries that count toward the 100, by rank.
func (l List) Ranked() []Entry {
	var out []Entry
	for _, e := range l.Entries {
		if !e.Reserve {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Rank < out[j].Rank })
	return out
}

// Brands returns every product named in the list, reserve included (CAT-7).
func (l List) Brands() []string {
	seen := map[string]bool{}
	var out []string
	for _, e := range l.Entries {
		for _, b := range e.Brands {
			if !seen[b] {
				seen[b] = true
				out = append(out, b)
			}
		}
	}
	return out
}

// CheckList returns problems with the list against CAT-1 and CAT-7; registered
// holds the names in registry/names.json.
func CheckList(l List, registered map[string]bool) []string {
	var out []string
	bad := func(e Entry, f string, a ...any) {
		out = append(out, fmt.Sprintf("line %d (%s): %s", e.Line, e.Name, fmt.Sprintf(f, a...)))
	}
	ranked := l.Ranked()
	if len(ranked) != Size {
		out = append(out, fmt.Sprintf("%d ranked entries, want %d", len(ranked), Size))
	}
	ranks := map[int]bool{}
	names := map[string]bool{}
	brands := l.Brands()
	for _, e := range l.Entries {
		if !e.Reserve {
			if e.Rank < 1 || e.Rank > Size || ranks[e.Rank] {
				bad(e, "rank %d is outside 1..%d or used twice", e.Rank, Size)
			}
			ranks[e.Rank] = true
		}
		if !nameRe.MatchString(e.Name) || names[e.Name] {
			bad(e, "name is not [a-z0-9-] or is used twice")
		}
		names[e.Name] = true
		if len(e.Brands) == 0 || e.Does == "" || e.Alternatives == "" || e.Category == "" {
			bad(e, "a field is empty")
		}
		if reg := registered["@specfork/"+e.Name]; reg != e.Published {
			bad(e, "registered=%v but published=%v", reg, e.Published)
		}
		for _, b := range brands {
			if containsBrand(e.Name, b) {
				bad(e, "name contains product %q", b)
			}
		}
	}
	byName := map[string]Entry{}
	for _, e := range ranked {
		byName[e.Name] = e
	}
	for _, b := range l.Batches {
		if b.From != 10*b.N-9 || b.To != 10*b.N {
			out = append(out, fmt.Sprintf("line %d: batch %d must hold ranks %d–%d", b.Line, b.N, 10*b.N-9, 10*b.N))
		}
		for _, n := range b.Names {
			if e, ok := byName[n]; !ok || e.Rank < b.From || e.Rank > b.To {
				out = append(out, fmt.Sprintf("line %d: %s is not ranked %d–%d", b.Line, n, b.From, b.To))
			}
		}
	}
	if len(ranked) == Size && len(l.Batches) != Size/10 {
		out = append(out, fmt.Sprintf("%d batches listed, want %d", len(l.Batches), Size/10))
	}
	return out
}

// ordinaryWords are product names that are also everyday words: they count only
// when capitalised, and in a spec's body they are left to review (CAT-7).
var ordinaryWords = map[string]bool{
	"Amplitude": true, "Beamer": true, "Buffer": true, "Canny": true, "Circle": true, "Clue": true,
	"Coda": true, "Confluence": true, "Day One": true, "Deputy": true, "Discord": true, "Doodle": true,
	"Doppler": true, "Empower": true, "Flo": true, "Gemini": true, "Greenhouse": true, "Harvest": true,
	"Headway": true, "Homebase": true, "Lever": true, "Lightspeed": true, "Loom": true, "Looker": true,
	"Make": true, "Notion": true, "Obsidian": true, "Outlook": true, "Paprika": true, "Perplexity": true,
	"Pinboard": true, "Pitch": true, "Pocket": true, "Postman": true, "Retool": true, "Robin": true,
	"Slab": true, "Slack": true, "Superhuman": true, "Tableau": true, "Teachable": true,
	"Transistor": true, "When I Work": true, "Whisk": true, "Workable": true, "Zoom": true, "inFlow": true,
}

// stackWords name languages, frameworks, databases and vendors (CAT-9).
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

// CheckDraft returns problems with one draft in catalog/drafts/<name>
// (CAT-4..9). known holds names a draft may require: registered ones and the
// other drafts.
func CheckDraft(dir string, l List, known map[string]bool) []string {
	name := filepath.Base(dir)
	for i, e := range l.Entries {
		if e.Name == name && !e.Reserve {
			return check(dir, l, known, &l.Entries[i])
		}
	}
	return []string{name + ": not a ranked entry in the list (CAT-4)"}
}

// CheckBase returns problems with one base spec in catalog/bases/<name>, which a
// batch adds when its drafts need a generic part (CAT-9): the draft checks, but
// with no inspired-by line and no product named anywhere.
func CheckBase(dir string, l List, known map[string]bool) []string {
	name := filepath.Base(dir)
	for _, e := range l.Entries {
		if e.Name == name {
			return []string{name + ": a base can't share a name with a list entry (CAT-9)"}
		}
	}
	return check(dir, l, known, nil)
}

// check runs the draft checks; entry is nil for a base.
func check(dir string, l List, known map[string]bool, entry *Entry) []string {
	name := filepath.Base(dir)
	var out []string
	bad := func(f string, a ...any) { out = append(out, name+": "+fmt.Sprintf(f, a...)) }
	brands := l.Brands()

	// CAT-8: Markdown only; CAT-7: no product in file names.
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
				bad("file name %s names %q (CAT-7)", rel, b)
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
			bad("lint: %s (CAT-5)", i)
		}
	}
	fm, err := spec.ParseFrontMatter(r.Readme)
	if err != nil {
		return out // reported by lint
	}
	if fm.Name != "@specfork/"+name {
		bad("front matter name %q, want @specfork/%s (CAT-5)", fm.Name, name)
	}
	if fm.License != "CC-BY-4.0" {
		bad("license %q, want CC-BY-4.0 (CAT-5)", fm.License)
	}
	if fm.DerivedFrom != nil {
		bad("has derived_from (CAT-5)")
	}
	for req := range fm.Requires {
		if !known[req] {
			bad("requires %s, which is neither published nor drafted (CAT-5)", req)
		}
	}
	for _, b := range brands {
		for _, f := range append([]string{fm.Summary}, fm.Tags...) {
			if containsBrand(f, b) {
				bad("summary or tag %q names %q (CAT-7)", f, b)
			}
		}
	}

	// CAT-6: one inspired-by line naming this entry's products, then the note.
	_, body, _ := spec.SplitFrontMatter(r.Readme)
	lines := strings.Split(string(body), "\n")
	var rest []string
	inspired := 0
	for i, line := range lines {
		m := inspireRe.FindStringSubmatch(strings.TrimSpace(line))
		if m == nil {
			rest = append(rest, line)
			continue
		}
		inspired++
		if entry == nil {
			continue
		}
		for _, p := range strings.Split(strings.ReplaceAll(m[1], " and ", ", "), ", ") {
			if !contains(entry.Brands, strings.TrimSpace(p)) {
				bad("inspired-by names %q, not in its list entry (CAT-6)", p)
			}
		}
		next := ""
		for _, n := range lines[i+1:] {
			if next = strings.TrimSpace(n); next != "" {
				break
			}
		}
		if !strings.Contains(next, "not affiliated") || !strings.Contains(next, "endorsed") {
			bad("no not-affiliated note after the inspired-by line (CAT-6)")
		}
	}
	switch {
	case entry == nil && inspired != 0:
		bad("%d inspired-by lines, want 0 in a base (CAT-9)", inspired)
	case entry != nil && inspired != 1:
		bad("%d inspired-by lines, want 1 (CAT-6)", inspired)
	}

	// CAT-7 and CAT-9 over the README body and every area.
	texts := map[string]string{"README.md": strings.Join(rest, "\n")}
	for _, a := range r.Areas {
		texts[a.File] = a.Raw
	}
	for file, t := range texts {
		for _, b := range brands {
			if !ordinaryWords[b] && containsBrand(t, b) {
				bad("%s names %q (CAT-7)", file, b)
			}
		}
		for _, w := range stackWords {
			if wordIn(t, w) {
				bad("%s names %q (CAT-9)", file, w)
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
