package spec

import (
	"fmt"
	"sort"
	"strings"
	"testing"
)

func area(file, prefix, header, body string) Area {
	return ParseArea(file, []byte(fmt.Sprintf(`# %s

**Status:** Draft · **Prefix:** %s%s

| ID | Requirement | Verified by |
|---|---|---|
| %s-1 | %s | manual |
`, prefix, prefix, header, prefix, body)))
}

// Channels and messages are core; threads need messages; search stands alone.
func chatAreas() []Area {
	return []Area{
		area("specs/channels.md", "CHN", "", "Channels exist."),
		area("specs/messages.md", "MSG", " · **Kind:** core · **Needs:** CHN", "Messages go in [CHN-1](channels.md)."),
		area("specs/threads.md", "THR", " · **Kind:** module · **Needs:** MSG", "Replies to [MSG-1](messages.md)."),
		area("specs/search.md", "SRC", " · **Kind:** module", "Finds messages."),
	}
}

func TestParseAreaKind(t *testing.T) {
	a := chatAreas()[2]
	if a.Kind != KindModule || strings.Join(a.Needs, ",") != "MSG" || a.Status != "Draft" || a.Prefix != "THR" {
		t.Fatalf("got %+v", a)
	}
	if !chatAreas()[0].IsCore() || chatAreas()[3].IsCore() {
		t.Fatal("IsCore wrong")
	}
}

func TestSelectAreas(t *testing.T) {
	for _, c := range []struct{ want, got string }{
		{"THR", "specs/channels.md specs/messages.md specs/threads.md"},
		{"core", "specs/channels.md specs/messages.md"},
		{"core,SRC", "specs/channels.md specs/messages.md specs/search.md"},
		{"SRC", "specs/search.md"},
	} {
		keep, err := SelectAreas(chatAreas(), strings.Split(c.want, ","))
		if err != nil {
			t.Fatal(err)
		}
		var files []string
		for f := range keep {
			files = append(files, f)
		}
		sort.Strings(files)
		if got := strings.Join(files, " "); got != c.got {
			t.Errorf("%s: got %s, want %s", c.want, got, c.got)
		}
	}
	_, err := SelectAreas(chatAreas(), []string{"THR", "XYZ", "ABC"})
	if err == nil || err.Error() != "unknown area(s): ABC, XYZ (use an area prefix or core)" {
		t.Fatalf("err = %v", err)
	}
}

func TestLintAreaKinds(t *testing.T) {
	areas := chatAreas()
	if got := lintAreaKinds(areas); len(got) != 0 {
		t.Fatalf("clean areas: %v", got)
	}
	areas[3] = area("specs/search.md", "SRC", " · **Kind:** extra · **Needs:** XYZ", "Finds [THR-1](threads.md).")
	var got []string
	for _, i := range lintAreaKinds(areas) {
		got = append(got, i.String())
	}
	want := []string{
		`specs/search.md: error CAT-5: kind "extra", want core or module`,
		"specs/search.md: error CAT-5: needs XYZ, which is not another area here",
		"specs/search.md:7: warning CAT-5: links to THR-1 in THR, which it doesn't need",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	// Specs that never declare kinds or needs get no link warnings.
	plain := []Area{area("specs/a.md", "AAA", "", "See [BBB-1](b.md)."), area("specs/b.md", "BBB", "", "B.")}
	if got := lintAreaKinds(plain); len(got) != 0 {
		t.Fatalf("plain areas: %v", got)
	}
}
