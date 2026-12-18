package catalog

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/specfork/specfork/internal/registry"
)

const root = "../.."

func load(t *testing.T) (List, map[string]bool) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, "catalog", "list.md"))
	if err != nil {
		t.Fatal(err)
	}
	l, err := ParseList(b)
	if err != nil {
		t.Fatal(err)
	}
	names, err := registry.Load(filepath.Join(root, "registry", "names.json"))
	if err != nil {
		t.Fatal(err)
	}
	reg := map[string]bool{}
	for n := range names.Names {
		reg[n] = true
	}
	return l, reg
}

// CAT-1, CAT-7: the real list.
func TestCatalogList(t *testing.T) {
	l, reg := load(t)
	for _, p := range CheckList(l, reg) {
		t.Error(p)
	}
	cats := map[string]bool{}
	for _, e := range l.Ranked() {
		cats[e.Category] = true
	}
	if len(cats) < 10 {
		t.Errorf("%d categories, want at least 10", len(cats))
	}
}

const smallList = `## Batches

1. Ranks 1–10: kanban-board

## Boards

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 1 | kanban-board | Trello, Microsoft Teams | Boards. | Wekan |
| 2 | slack-board | Slack | Boards. | Wekan |
| 2 | trello-clone | Trello | Boards. | Wekan |
| 3 | [crm](https://specfork.dev/@specfork/crm) | Pipedrive | Deals. | Twenty |
| 4 | todo | Todoist | Tasks. |  |

## Reserve

| Rank | Name | Inspired by apps like | What it does | Open alternatives |
|---|---|---|---|---|
| 101 | spare | Spare App | Spares. | few |
`

func TestCatalogListChecks(t *testing.T) {
	l, err := ParseList([]byte(smallList))
	if err != nil {
		t.Fatal(err)
	}
	if len(l.Ranked()) != 5 || len(l.Brands()) != 6 {
		t.Fatalf("ranked %d, brands %v", len(l.Ranked()), l.Brands())
	}
	if !l.Entries[3].Published || l.Entries[3].Name != "crm" {
		t.Errorf("linked name not read as published: %+v", l.Entries[3])
	}
	got := strings.Join(CheckList(l, map[string]bool{"@specfork/crm": true, "@specfork/todo": true}), "\n")
	for _, want := range []string{
		"5 ranked entries, want 100",
		"(trello-clone): rank 2 is outside",
		`(trello-clone): name contains product "Trello"`,
		"(todo): a field is empty",
		"(todo): registered=true but published=false",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	// "Slack" is an everyday word: only the capitalised form counts.
	if strings.Contains(got, `(slack-board): name contains`) {
		t.Errorf("lower-case ordinary word flagged:\n%s", got)
	}
	if strings.Contains(got, "(crm): registered") {
		t.Errorf("published entry flagged:\n%s", got)
	}
}

// CAT-4..9: every committed draft and base.
func TestCatalogDrafts(t *testing.T) {
	l, reg := load(t)
	dirs, _ := filepath.Glob(filepath.Join(root, "catalog", "drafts", "*"))
	bases, _ := filepath.Glob(filepath.Join(root, "catalog", "bases", "*"))
	known := map[string]bool{}
	for n := range reg {
		known[n] = true
	}
	for _, d := range append(dirs, bases...) {
		known["@specfork/"+filepath.Base(d)] = true
	}
	for _, d := range dirs {
		for _, p := range CheckDraft(d, l, known) {
			t.Error(p)
		}
	}
	for _, d := range bases {
		for _, p := range CheckBase(d, l, known) {
			t.Error(p)
		}
	}
}

const draftReadme = `---
specfork: 1
name: "@specfork/kanban-board"
summary: Shared boards of lists and cards.
license: CC-BY-4.0
requires:
  "@specfork/auth": "^0.1"
---

# Kanban board

Inspired by apps like Trello.
Written from what these products publicly do; not affiliated with or endorsed by their owners.
`

const draftArea = `# Boards

**Status:** Draft · **Prefix:** BRD

## Purpose

Boards of lists.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Board | name | text | yes | 1-80 chars |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| BRD-1 | Creating a board stores it; a name over 80 chars is rejected with ` + "`name_too_long`" + `. | given no boards, when I create "Plan", then the list is ["Plan"] |

## Examples

- create "Plan" → boards ["Plan"]
`

func writeDraft(t *testing.T, readme, area string, extra map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "kanban-board")
	files := map[string]string{"README.md": readme, "specs/boards.md": area}
	for k, v := range extra {
		files[k] = v
	}
	for name, body := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCatalogDraftChecks(t *testing.T) {
	l, err := ParseList([]byte(smallList))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{"@specfork/auth": true}
	if p := CheckDraft(writeDraft(t, draftReadme, draftArea, nil), l, known); len(p) > 0 {
		t.Fatalf("good draft: %v", p)
	}
	cases := []struct {
		name, readme, area string
		extra              map[string]string
		want               string
	}{
		{"brand in summary", strings.Replace(draftReadme, "Shared boards", "Trello-style boards", 1), draftArea, nil, `names "Trello" (CAT-7)`},
		{"brand in requirement", draftReadme, strings.Replace(draftArea, "Boards of lists.", "Boards like in Microsoft Teams.", 1), nil, `specs/boards.md names "Microsoft Teams"`},
		{"stack word", draftReadme, strings.Replace(draftArea, "stores it", "stores it in PostgreSQL", 1), nil, `names "PostgreSQL" (CAT-9)`},
		{"image", draftReadme, draftArea, map[string]string{"logo.png": "x"}, "logo.png is not Markdown"},
		{"brand file name", draftReadme, draftArea, map[string]string{"specs/trello-import.md": draftArea}, `file name specs/trello-import.md names "Trello"`},
		{"no inspired line", strings.Replace(draftReadme, "Inspired by apps like Trello.\n", "", 1), draftArea, nil, "0 inspired-by lines"},
		{"foreign product", strings.Replace(draftReadme, "like Trello.", "like Trello, Asana.", 1), draftArea, nil, `inspired-by names "Asana"`},
		{"no note", strings.Replace(draftReadme, "not affiliated with or endorsed by their owners", "fan-made", 1), draftArea, nil, "no not-affiliated note"},
		{"derived_from", strings.Replace(draftReadme, "license:", "derived_from:\n  repo: https://example.com\nlicense:", 1), draftArea, nil, "has derived_from"},
		{"unknown requires", strings.Replace(draftReadme, "@specfork/auth", "@specfork/payments", 1), draftArea, nil, "requires @specfork/payments"},
		{"not cheap", draftReadme, strings.Replace(draftArea, "## Examples", "## Notes", 1), nil, "FMT-11"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := strings.Join(CheckDraft(writeDraft(t, c.readme, c.area, c.extra), l, known), "\n")
			if !strings.Contains(got, c.want) {
				t.Errorf("want %q in:\n%s", c.want, got)
			}
		})
	}
	base := strings.Replace(draftReadme, "Inspired by apps like Trello.\n", "", 1)
	if p := CheckBase(writeDraft(t, base, draftArea, nil), l, known); !strings.Contains(strings.Join(p, "\n"), "share a name") {
		t.Errorf("base named like an entry accepted: %v", p)
	}
	payments := filepath.Join(t.TempDir(), "payments")
	if err := os.Rename(writeDraft(t, strings.Replace(base, "kanban-board", "payments", 1), draftArea, nil), payments); err != nil {
		t.Fatal(err)
	}
	if p := CheckBase(payments, l, known); len(p) > 0 {
		t.Errorf("good base: %v", p)
	}
	if p := CheckBase(payments, l, map[string]bool{}); !strings.Contains(strings.Join(p, "\n"), "requires @specfork/auth") {
		t.Errorf("unknown requires in a base accepted: %v", p)
	}
	other := filepath.Join(t.TempDir(), "spare")
	os.MkdirAll(other, 0o755)
	if got := strings.Join(CheckDraft(other, l, known), "\n"); !strings.Contains(got, "not a ranked entry") {
		t.Errorf("reserve draft accepted: %s", got)
	}
}
