package spec

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// Area kinds (CAT-5). An area without **Kind:** is core.
const (
	KindCore   = "core"
	KindModule = "module"
)

// IsCore reports whether the area is core.
func (a Area) IsCore() bool { return a.Kind == "" || a.Kind == KindCore }

// UnknownAreasError lists --areas entries that name no area (CAT-6).
type UnknownAreasError struct{ Names []string }

func (e *UnknownAreasError) Error() string {
	return "unknown area(s): " + strings.Join(e.Names, ", ") + " (use an area prefix or core)"
}

// SelectAreas returns the files of the areas in want plus every area they need,
// transitively. "core" stands for all core areas (CAT-6).
func SelectAreas(areas []Area, want []string) (map[string]bool, error) {
	byPrefix := map[string]Area{}
	for _, a := range areas {
		byPrefix[a.Prefix] = a
	}
	keep := map[string]bool{}
	var visit func(a Area)
	visit = func(a Area) {
		if keep[a.File] {
			return
		}
		keep[a.File] = true
		for _, n := range a.Needs {
			if d, ok := byPrefix[n]; ok {
				visit(d)
			}
		}
	}
	var unknown []string
	for _, w := range want {
		w = strings.TrimSpace(w)
		switch {
		case w == "":
		case w == KindCore:
			for _, a := range areas {
				if a.IsCore() {
					visit(a)
				}
			}
		case byPrefix[w].File != "":
			visit(byPrefix[w])
		default:
			unknown = append(unknown, w)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return nil, &UnknownAreasError{unknown}
	}
	return keep, nil
}

// lintAreaKinds checks **Kind:** and **Needs:** (CAT-5). Link warnings apply only
// to repos that declare kinds or needs, so older specs stay quiet.
func lintAreaKinds(areas []Area) []Issue {
	var out []Issue
	byPrefix := map[string]Area{}
	byFile := map[string]Area{}
	declared := false
	for _, a := range areas {
		byPrefix[a.Prefix] = a
		byFile[a.File] = a
		if a.Kind != "" || a.Needs != nil {
			declared = true
		}
	}
	for _, a := range areas {
		if a.Kind != "" && a.Kind != KindCore && a.Kind != KindModule {
			out = append(out, Issue{File: a.File, Rule: "CAT-5", Message: fmt.Sprintf("kind %q, want core or module", a.Kind)})
		}
		for _, n := range a.Needs {
			if _, ok := byPrefix[n]; !ok || n == a.Prefix {
				out = append(out, Issue{File: a.File, Rule: "CAT-5", Message: fmt.Sprintf("needs %s, which is not another area here", n)})
			}
		}
	}
	if !declared {
		return out
	}
	for _, a := range areas {
		keep, _ := SelectAreas(areas, []string{a.Prefix})
		for i, line := range strings.Split(a.Raw, "\n") {
			for _, m := range idLinkRe.FindAllStringSubmatch(line, -1) {
				file := filepath.ToSlash(filepath.Clean(filepath.Join(filepath.Dir(a.File), m[2])))
				if t, ok := byFile[file]; ok && !keep[file] {
					out = append(out, Issue{File: a.File, Line: i + 1, Rule: "CAT-5", Warning: true,
						Message: fmt.Sprintf("links to %s in %s, which it doesn't need", m[1], t.Prefix)})
				}
			}
		}
	}
	return out
}
