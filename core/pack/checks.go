// Package pack checks the parts of a pack that say what to check: edge classes, group kinds and
// asserts (agni 2491). docsite/content/architecture/paths-and-profiles.md designs them. They load and
// are checked here, so a pack that names a kind it never declares fails where it is written, and a
// reader lists them. Nothing evaluates them yet.
package pack

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/panyam/agni/core/model"
	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
)

// Templates are the shipped templates an assert may name, each with the parameters it reads beyond
// kind, which every template needs.
var Templates = map[string][]string{
	"roles-present": {"roles"},
	"host-present":  {"host"},
	"pulled-up":     {"roles"},
	"not-dangling":  {},
	"terminated":    {"high", "low"},
	"esd-protected": {"clamp"},
	"attached":      {"to", "count"},
}

// Checks is one pack's edge classes, group kinds and asserts.
type Checks struct {
	EdgeClasses map[string]*configpb.EdgeClass
	GroupKinds  map[string]*configpb.GroupKind
	Asserts     []*configpb.Assert
}

// Validate reports the first part that does not hold, by name. Every reference resolves within the
// pack: a link names a kind it declares, an assert names a kind and an edge class it declares, and a
// role named in a link or a parameter is one of its kind's roles.
func (c Checks) Validate() error {
	classes := map[string]bool{}
	for _, cl := range model.ComponentClasses() {
		classes[string(cl)] = true
	}
	for _, name := range sortedKeys(c.EdgeClasses) {
		if err := checkEdgeClass(name, c.EdgeClasses[name], classes); err != nil {
			return err
		}
	}
	for _, name := range sortedKeys(c.GroupKinds) {
		if err := checkGroupKind(name, c.GroupKinds[name], c.GroupKinds); err != nil {
			return err
		}
	}
	seen := map[string]bool{}
	for i, a := range c.Asserts {
		if a.GetName() == "" {
			return fmt.Errorf("assert %d needs a name", i+1)
		}
		if seen[a.GetName()] {
			return fmt.Errorf("assert %s is named twice", a.GetName())
		}
		seen[a.GetName()] = true
		if err := c.checkAssert(a); err != nil {
			return err
		}
	}
	return nil
}

func checkEdgeClass(name string, e *configpb.EdgeClass, classes map[string]bool) error {
	if name == "" {
		return fmt.Errorf("an edge class needs a name")
	}
	f := e.GetPart()
	for _, list := range [][]string{f.GetClass(), f.GetNotClass()} {
		for _, cl := range list {
			if !classes[cl] {
				return fmt.Errorf("edge class %s: part class %q is not a component class", name, cl)
			}
		}
	}
	for _, cl := range f.GetClass() {
		if slices.Contains(f.GetNotClass(), cl) {
			return fmt.Errorf("edge class %s: class %s is both taken and refused", name, cl)
		}
	}
	if f.GetMaxConnectedPins() < 0 {
		return fmt.Errorf("edge class %s: max_connected_pins %d is negative", name, f.GetMaxConnectedPins())
	}
	return nil
}

func checkGroupKind(name string, g *configpb.GroupKind, kinds map[string]*configpb.GroupKind) error {
	switch {
	case name == "":
		return fmt.Errorf("a group kind needs a name")
	case g.GetKey() == "":
		return fmt.Errorf("group kind %s needs a key, the property that tells one group from another", name)
	case g.GetRole() == "":
		return fmt.Errorf("group kind %s needs a role, the property that gives each member its role", name)
	case len(g.GetRoles()) == 0:
		return fmt.Errorf("group kind %s needs roles, the roles a complete group has", name)
	}
	if l := g.GetLinks(); l != nil {
		if _, ok := kinds[l.GetAttaches()]; !ok {
			return fmt.Errorf("group kind %s attaches to %q, which this pack does not declare", name, l.GetAttaches())
		}
		if !slices.Contains(g.GetRoles(), l.GetThrough()) {
			return fmt.Errorf("group kind %s links through %q, which is not one of its roles (%s)", name, l.GetThrough(), strings.Join(g.GetRoles(), ", "))
		}
	}
	return nil
}

func (c Checks) checkAssert(a *configpb.Assert) error {
	reads, ok := Templates[a.GetTemplate()]
	if !ok {
		return fmt.Errorf("assert %s: template %q is not a shipped template (%s)", a.GetName(), a.GetTemplate(), strings.Join(sortedKeys(Templates), ", "))
	}
	p := a.GetParams()
	kind, ok := c.GroupKinds[p.GetKind()]
	if !ok {
		return fmt.Errorf("assert %s: kind %q is not a group kind this pack declares", a.GetName(), p.GetKind())
	}
	set := map[string]bool{
		"roles": len(p.GetRoles()) > 0, "host": p.GetHost() != "", "high": p.GetHigh() != "", "low": p.GetLow() != "",
		"clamp": p.GetClamp() != "", "to": p.GetTo() != "", "count": p.GetCount() != 0,
	}
	for _, field := range sortedKeys(set) {
		if set[field] && !slices.Contains(reads, field) {
			return fmt.Errorf("assert %s: %s takes no %s", a.GetName(), a.GetTemplate(), field)
		}
		if !set[field] && slices.Contains(reads, field) {
			return fmt.Errorf("assert %s: %s needs %s", a.GetName(), a.GetTemplate(), field)
		}
	}
	roles := append(append([]string{}, p.GetRoles()...), p.GetHost(), p.GetHigh(), p.GetLow())
	for _, r := range roles {
		if r != "" && !slices.Contains(kind.GetRoles(), r) {
			return fmt.Errorf("assert %s: role %q is not one of %s's roles (%s)", a.GetName(), r, p.GetKind(), strings.Join(kind.GetRoles(), ", "))
		}
	}
	if cl := p.GetClamp(); cl != "" {
		if _, ok := c.EdgeClasses[cl]; !ok {
			return fmt.Errorf("assert %s: clamp %q is not an edge class this pack declares", a.GetName(), cl)
		}
	}
	if to := p.GetTo(); to != "" {
		if _, ok := c.GroupKinds[to]; !ok {
			return fmt.Errorf("assert %s: to %q is not a group kind this pack declares", a.GetName(), to)
		}
		if p.GetCount() < 0 {
			return fmt.Errorf("assert %s: count %d is negative", a.GetName(), p.GetCount())
		}
	}
	return nil
}

func sortedKeys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}
