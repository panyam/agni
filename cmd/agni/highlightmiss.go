package main

import (
	"fmt"
	"io"
	"slices"
	"sort"
	"strings"

	"github.com/panyam/agni/core/render"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// checkHighlights decides what to do with each --highlight that draws nothing on the sheet being
// rendered (agni issue 1225). KiCad names a local label by its sheet path, so `net=SCL` matches
// nothing where the net is `/SCL`, and before this check the render still reported a highlight.
//
// A spec that another sheet draws gets a warning on w naming that sheet, and the render goes on,
// since a net drawn on several sheets is a fair miss on this one. A spec that no sheet draws is
// refused with the nearest names the design draws, as `agni trace` refuses an endpoint that names
// nothing. raw holds each spec's flag text, in the same order, for the messages.
func checkHighlights(w io.Writer, g *geom.SchematicGeometry, sheet *geom.SheetGeometry, specs []*geom.HighlightSpec, raw []string) error {
	here := render.MatchedSpecs(g, sheet, specs)
	var refused []string
	for i, spec := range specs {
		if here[i] {
			continue
		}
		label := "--highlight " + raw[i]
		var elsewhere []string
		for _, other := range g.GetSheets() {
			if other != sheet && render.MatchedSpecs(g, other, []*geom.HighlightSpec{spec})[0] {
				elsewhere = append(elsewhere, fmt.Sprintf("%q", other.GetName()))
			}
		}
		if len(elsewhere) > 0 {
			fmt.Fprintf(w, "%s draws nothing on sheet %q; it is drawn on sheet %s (pass --sheet to render one)\n",
				label, sheet.GetName(), strings.Join(elsewhere, ", "))
			continue
		}
		msg := label + " matches nothing the design draws"
		if near := nearestSubjects(g, spec, 3); len(near) > 0 {
			msg += "; did you mean " + strings.Join(near, ", ") + "?"
		}
		refused = append(refused, msg)
	}
	if len(refused) > 0 {
		return fmt.Errorf("%s", strings.Join(refused, "; "))
	}
	return nil
}

// nearestSubjects returns up to n of the names the design draws that are closest to the spec's
// subjects: net names for a net, designators for a part or a pin's part. A name whose last `/`
// segment equals the query, ignoring case, comes first, so SCL finds /SCL and /Power/SCL. A name
// holding the query comes next, then one within a third of the query's length by edit distance.
func nearestSubjects(g *geom.SchematicGeometry, spec *geom.HighlightSpec, n int) []string {
	nets, refs := map[string]bool{}, map[string]bool{}
	for _, s := range g.GetSheets() {
		for _, wire := range s.GetWires() {
			if wire.GetNet() != "" {
				nets[wire.GetNet()] = true
			}
		}
		for _, p := range s.GetPlacements() {
			if p.GetRefDes() != "" {
				refs[p.GetRefDes()] = true
			}
		}
	}
	var out []string
	add := func(query string, names map[string]bool) {
		for _, name := range rankNames(query, names) {
			if !slices.Contains(out, name) {
				out = append(out, name)
			}
		}
	}
	for _, net := range spec.GetNets() {
		add(net, nets)
	}
	for _, ref := range spec.GetComponents() {
		add(ref, refs)
	}
	for _, p := range spec.GetPins() {
		add(p.GetRefDes(), refs)
	}
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// rankNames orders the names near query by the three tiers nearestSubjects describes, and by name
// within a tier. A name in no tier is left out.
func rankNames(query string, names map[string]bool) []string {
	q := strings.ToLower(query)
	type near struct {
		name string
		tier int
		d    int
	}
	var found []near
	for name := range names {
		l := strings.ToLower(name)
		switch d := editDistance(q, l); {
		case l == q:
			continue // an exact name would have matched
		case l[strings.LastIndex(l, "/")+1:] == q:
			found = append(found, near{name, 0, 0})
		case strings.Contains(l, q):
			found = append(found, near{name, 1, len(l) - len(q)})
		case d <= len(q)/3:
			found = append(found, near{name, 2, d})
		}
	}
	sort.Slice(found, func(i, j int) bool {
		a, b := found[i], found[j]
		if a.tier != b.tier {
			return a.tier < b.tier
		}
		if a.d != b.d {
			return a.d < b.d
		}
		return a.name < b.name
	})
	out := make([]string, len(found))
	for i, f := range found {
		out[i] = f.name
	}
	return out
}

// editDistance is the Levenshtein distance between a and b, by byte.
func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
