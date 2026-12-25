package resolve

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/specfork/specfork/internal/spec"
)

// OptValue is the chosen value of one option: one value, or a list for an `any of` option.
type OptValue struct {
	Values []string
	Many   bool
}

func (v OptValue) MarshalJSON() ([]byte, error) {
	if v.Many || len(v.Values) != 1 {
		if v.Values == nil {
			return []byte("[]"), nil
		}
		return json.Marshal(v.Values)
	}
	return json.Marshal(v.Values[0])
}

func (v *OptValue) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		*v = OptValue{Values: []string{one}}
		return nil
	}
	v.Many = true
	return json.Unmarshal(b, &v.Values)
}

// Options maps spec name → option → chosen value.
type Options map[string]map[string]OptValue

// OptionError is a wrong `--set` (CMP-10): a usage error.
type OptionError struct{ msg string }

func (e *OptionError) Error() string { return e.msg }

func optErr(format string, args ...any) error {
	return &OptionError{fmt.Sprintf(format, args...)}
}

// BuildOptions are the builder's choices.
type BuildOptions struct {
	// Set holds `--set` values: "<spec>:<option>=<value>[,<value>]" (CMP-10).
	Set []string
	// Locked holds the options of specfork.lock (CMP-13).
	Locked Options
}

type fixedBy struct {
	by     string
	values []string
}

// validate checks values against an option and returns them in the option's order.
func validate(o spec.Option, values []string) ([]string, string) {
	for _, v := range values {
		found := false
		for _, have := range o.Values {
			found = found || have == v
		}
		if !found {
			return nil, fmt.Sprintf("has no value %q (values: %s)", v, strings.Join(o.Values, ", "))
		}
	}
	switch {
	case !o.Many && len(values) != 1:
		return nil, fmt.Sprintf("takes exactly one value, got %d", len(values))
	case len(values) == 0:
		return nil, "needs at least one value"
	}
	var out []string
	for _, have := range o.Values {
		for _, v := range values {
			if v == have && (len(out) == 0 || out[len(out)-1] != v) {
				out = append(out, v)
			}
		}
	}
	return out, ""
}

func anyList(v any) []string {
	switch x := v.(type) {
	case []any:
		out := make([]string, 0, len(x))
		for _, e := range x {
			out = append(out, fmt.Sprint(e))
		}
		return out
	case nil:
		return nil
	default:
		return []string{fmt.Sprint(x)}
	}
}

// choose settles every option of every selected spec (CMP-10, CMP-11, CMP-13):
// defaults, then the lock, then options fixed by specs, then --set.
func choose(sel *Selection, specs map[string]*loaded, reach map[string]map[string]bool, bo BuildOptions) (Options, error) {
	out := Options{}
	for _, n := range sel.Order {
		for _, o := range specs[n.Name].options {
			if out[n.Name] == nil {
				out[n.Name] = map[string]OptValue{}
			}
			out[n.Name][o.Name] = OptValue{Values: o.Default, Many: o.Many}
		}
	}
	find := func(name, option string) (spec.Option, bool) {
		l, ok := specs[name]
		if !ok {
			return spec.Option{}, false
		}
		for _, o := range l.options {
			if o.Name == option {
				return o, true
			}
		}
		return spec.Option{}, false
	}

	// CMP-13
	for _, name := range sortedNames(bo.Locked) {
		for _, option := range sortedNames(bo.Locked[name]) {
			o, ok := find(name, option)
			if !ok {
				if _, selected := specs[name]; !selected {
					continue // the spec left the selection; nothing to keep
				}
				return nil, fmt.Errorf("specfork.lock sets %s:%s, but %s@%s has no such option; choose again with --set", name, option, name, specs[name].node.Version)
			}
			vals, bad := validate(o, bo.Locked[name][option].Values)
			if bad != "" {
				return nil, fmt.Errorf("specfork.lock sets %s:%s, which %s; choose again with --set", name, option, bad)
			}
			out[name][option] = OptValue{Values: vals, Many: o.Many}
		}
	}

	// CMP-11
	fixed := map[string][]fixedBy{}
	for _, n := range sel.Order {
		fm := specs[n.Name].fm
		for _, target := range sortedNames(fm.Options) {
			if !reach[n.Name][target] {
				return nil, fmt.Errorf("%s fixes options of %s, which is not in its requires", n.Name, target)
			}
			for _, option := range sortedNames(fm.Options[target]) {
				o, ok := find(target, option)
				if !ok {
					return nil, fmt.Errorf("%s fixes %s:%s, but %s@%s has no such option", n.Name, target, option, target, specs[target].node.Version)
				}
				vals, bad := validate(o, anyList(fm.Options[target][option]))
				if bad != "" {
					return nil, fmt.Errorf("%s fixes %s:%s, which %s", n.Name, target, option, bad)
				}
				k := target + ":" + option
				fixed[k] = append(fixed[k], fixedBy{by: n.Name, values: vals})
			}
		}
	}
	fixer := map[string]string{}
	for _, k := range sortedNames(fixed) {
		list := fixed[k]
		win := list[0]
		rootFixes := false
		for _, f := range list {
			if f.by == sel.Root {
				win, rootFixes = f, true
			}
		}
		if !rootFixes {
			for _, f := range list[1:] {
				if strings.Join(f.values, ",") != strings.Join(win.values, ",") {
					return nil, fmt.Errorf("%s and %s fix %s to different values (%s, %s); the root spec must fix it", win.by, f.by, k, strings.Join(win.values, ","), strings.Join(f.values, ","))
				}
			}
		}
		i := strings.LastIndex(k, ":")
		name, option := k[:i], k[i+1:]
		out[name][option] = OptValue{Values: win.values, Many: out[name][option].Many}
		fixer[k] = win.by
	}

	// CMP-10
	for _, s := range bo.Set {
		eq := strings.Index(s, "=")
		colon := -1
		if eq > 0 {
			colon = strings.LastIndex(s[:eq], ":")
		}
		if eq < 0 || colon <= 0 {
			return nil, optErr("--set %q: want <spec>:<option>=<value>, like @specfork/auth:2fa=off", s)
		}
		name, option, value := s[:colon], s[colon+1:eq], s[eq+1:]
		if _, ok := specs[name]; !ok {
			return nil, optErr("--set %s: %s is not part of this bundle (specs: %s)", s, name, strings.Join(sel.names(), ", "))
		}
		o, ok := find(name, option)
		if !ok {
			var have []string
			for _, x := range specs[name].options {
				have = append(have, x.Name)
			}
			return nil, optErr("--set %s: %s has no option %q (options: %s)", s, name, option, orNone(have))
		}
		var values []string
		for _, v := range strings.Split(value, ",") {
			if v = strings.TrimSpace(v); v != "" {
				values = append(values, v)
			}
		}
		vals, bad := validate(o, values)
		if bad != "" {
			return nil, optErr("--set %s: %s:%s %s", s, name, option, bad)
		}
		if by, ok := fixer[name+":"+option]; ok {
			return nil, optErr("--set %s: %s fixes %s:%s to %s", s, by, name, option, strings.Join(out[name][option].Values, ","))
		}
		out[name][option] = OptValue{Values: vals, Many: o.Many}
	}
	return out, nil
}

// choicesFor gives the choices one spec's tags are read against: its own options
// by name, every other spec's as "@scope/name:option".
func (o Options) choicesFor(name string) spec.Choices {
	c := spec.Choices{}
	for s, opts := range o {
		for option, v := range opts {
			if s == name {
				c[option] = v.Values
			}
			c[s+":"+option] = v.Values
		}
	}
	return c
}

func (s *Selection) names() []string {
	var out []string
	for _, n := range s.Order {
		out = append(out, n.Name)
	}
	return out
}

func orNone(s []string) string {
	if len(s) == 0 {
		return "none"
	}
	return strings.Join(s, ", ")
}

func sortedNames[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
