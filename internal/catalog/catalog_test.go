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

// CAT-1: the real list.
func TestCatalogList(t *testing.T) {
	l, reg := load(t)
	for _, p := range CheckList(l, reg) {
		t.Error(p)
	}
}

const smallList = `## Chat

| Order | Name | Inspired by apps like | Built from | Generalizes |
|---|---|---|---|---|
| 1 | team-chat | Slack, Microsoft Teams | Mattermost (AGPL-3.0, without enterprise code), Zulip (Apache-2.0) | — |
| 2 | slack-chat | Slack | Mattermost (AGPL-3.0), Zulip (Apache-2.0) | — |
| 2 | zulip-clone | Discord | Zulip (Apache-2.0) | — |
| 3 | crm | Salesforce | Twenty (AGPL-3.0), EspoCRM (AGPL-3.0) | ` + "`@specfork/crm`" + ` (from Twenty) |
| 4 | todo | Todoist | Vikunja (AGPL-3.0), Tasks.org (GPL-3.0) | — |
| 5 | [inbox](https://specfork.dev/@specfork/inbox) |  | Chatwoot (MIT), Zammad (AGPL-3.0) | — |

## Reserve

| Order | Name | Inspired by apps like | Built from | Generalizes |
|---|---|---|---|---|
| 16 | spare | Spare App | One (MIT), Two (MIT) | — |
`

func TestCatalogListChecks(t *testing.T) {
	l, err := ParseList([]byte(smallList))
	if err != nil {
		t.Fatal(err)
	}
	e := l.Entries[0]
	if len(e.Apps) != 2 || e.Apps[0].Name != "Mattermost" || e.Apps[0].License != "AGPL-3.0, without enterprise code" {
		t.Fatalf("apps %+v", e.Apps)
	}
	if l.Entries[3].Generalizes != "@specfork/crm" || !l.Entries[5].Published || l.Entries[5].Name != "inbox" {
		t.Fatalf("entries %+v", l.Entries)
	}
	got := strings.Join(CheckList(l, map[string]bool{"@specfork/crm": true, "@specfork/todo": true, "@specfork/inbox": true}), "\n")
	for _, want := range []string{
		"6 planned entries, want 12–18",
		"(zulip-clone): order 2 is not positive or is used twice",
		"(zulip-clone): 1 apps, want 2–4",
		`(zulip-clone): name contains product "Zulip"`,
		"(todo): registered=true but neither generalized nor linked",
		"(inbox): a field is empty",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in:\n%s", want, got)
		}
	}
	// "Slack" is an everyday word: only the capitalised form counts.
	for _, not := range []string{"(slack-chat): name contains", "(crm): registered", "(inbox): registered"} {
		if strings.Contains(got, not) {
			t.Errorf("unexpected %q in:\n%s", not, got)
		}
	}
}

// CAT-4, CAT-8: every committed draft.
func TestCatalogDrafts(t *testing.T) {
	l, reg := load(t)
	dirs, _ := filepath.Glob(filepath.Join(root, "catalog", "drafts", "*"))
	known := map[string]bool{}
	for n := range reg {
		known[n] = true
	}
	for _, d := range dirs {
		known["@specfork/"+filepath.Base(d)] = true
	}
	for _, d := range dirs {
		for _, p := range CheckDraft(d, l, known) {
			t.Error(p)
		}
	}
}

const draftReadme = `---
specfork: 1
name: "@specfork/team-chat"
summary: Workspaces with channels and messages.
license: CC-BY-4.0
requires:
  "@specfork/auth": "^0.1"
derived_from:
  repo: https://github.com/zulip/zulip
  license: Apache-2.0
---

# Team chat

Inspired by apps like Slack, Microsoft Teams.

Built from what the open-source apps below do; not affiliated with or endorsed by any of their owners.

## Features

| Feature | Area | Mattermost | Zulip |
|---|---|---|---|
| Channels | CHN | ✓ | ✓ |
| Video calls | out | ✓ |  |

## Sources

| App | Repo | Commit | Licence |
|---|---|---|---|
| Mattermost | https://github.com/mattermost/mattermost | abc | AGPL-3.0 |
| Zulip | https://github.com/zulip/zulip | def | Apache-2.0 |
`

const draftArea = `# Channels

**Status:** Draft · **Prefix:** CHN

## Purpose

Channels.

## Data model

| Entity | Field | Type | Required | Limits |
|---|---|---|---|---|
| Channel | name | text | yes | 1-80 chars |

## Requirements

| ID | Requirement | Verified by |
|---|---|---|
| CHN-1 | Creating a channel stores it; a name over 80 chars is rejected with ` + "`name_too_long`" + `. | given no channels, when I create "general", then the list is ["general"] |

## Examples

- create "general" → channels ["general"]
`

func writeDraft(t *testing.T, readme, area string, extra map[string]string) string {
	t.Helper()
	dir := filepath.Join(t.TempDir(), "team-chat")
	files := map[string]string{"README.md": readme, "specs/channels.md": area}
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
	edit := func(s, old, new string) string {
		if !strings.Contains(s, old) {
			t.Fatalf("fixture has no %q", old)
		}
		return strings.Replace(s, old, new, 1)
	}
	cases := []struct {
		name, readme, area string
		extra              map[string]string
		want               string
	}{
		{"brand in summary", edit(draftReadme, "Workspaces with", "Zulip-like workspaces with"), draftArea, nil, `names "Zulip" (CAT-8)`},
		{"brand in requirement", draftReadme, edit(draftArea, "Channels.\n", "Channels like in Mattermost.\n"), nil, `specs/channels.md names "Mattermost"`},
		{"stack word", draftReadme, edit(draftArea, "stores it", "stores it in PostgreSQL"), nil, `names "PostgreSQL" (CAT-8)`},
		{"image", draftReadme, draftArea, map[string]string{"logo.png": "x"}, "logo.png is not Markdown"},
		{"brand file name", draftReadme, draftArea, map[string]string{"specs/zulip-import.md": draftArea}, `file name specs/zulip-import.md names "Zulip"`},
		{"no inspired line", edit(draftReadme, "Inspired by apps like Slack, Microsoft Teams.\n", ""), draftArea, nil, "0 inspired-by lines"},
		{"foreign product", edit(draftReadme, "Slack, Microsoft Teams.", "Slack, Discord."), draftArea, nil, `inspired-by names "Discord"`},
		{"no note", edit(draftReadme, "not affiliated with or endorsed by", "fans of"), draftArea, nil, "not affiliated"},
		{"no derived_from", edit(draftReadme, "derived_from:\n  repo: https://github.com/zulip/zulip\n  license: Apache-2.0\n", ""), draftArea, nil, "no derived_from"},
		{"unknown requires", edit(draftReadme, "@specfork/auth", "@specfork/payments"), draftArea, nil, "requires @specfork/payments"},
		{"source missing", edit(draftReadme, "| Zulip | https://github.com/zulip/zulip | def | Apache-2.0 |\n", ""), draftArea, nil, `Sources is missing "Zulip"`},
		{"no features", edit(draftReadme, "## Features", "## Notes"), draftArea, nil, "no `## Features` table"},
		{"feature area", edit(draftReadme, "| Channels | CHN |", "| Channels | XYZ |"), draftArea, nil, `feature "Channels" is in area "XYZ"`},
		{"not cheap", draftReadme, edit(draftArea, "## Examples", "## Notes"), nil, "FMT-11"},
		{"bad kind", draftReadme, edit(draftArea, "**Prefix:** CHN", "**Prefix:** CHN · **Kind:** extra"), nil, "CAT-5"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := strings.Join(CheckDraft(writeDraft(t, c.readme, c.area, c.extra), l, known), "\n")
			if !strings.Contains(got, c.want) {
				t.Errorf("want %q in:\n%s", c.want, got)
			}
		})
	}
	other := filepath.Join(t.TempDir(), "spare")
	os.MkdirAll(other, 0o755)
	if got := strings.Join(CheckDraft(other, l, known), "\n"); !strings.Contains(got, "not a planned entry") {
		t.Errorf("reserve draft accepted: %s", got)
	}
}
