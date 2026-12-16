package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// build/circuit-shapes.md documents each Go helper a built-in rule steps down on (agni issue 1957).
// The docsite is its own module and cannot import core/check, so the shapes are listed here by hand.
// The test fails when a listed shape has no section on the page, when the page drops the Spec name a
// twin reads it by or the library member that defines it, or when the helper, that name or the
// member is renamed or deleted in the engine's source.

type circuitShape struct {
	helper string // the Go function, as the page names it
	source string // the file defining it, relative to the repo root
	spec   string // the Spec fact or registered function a twin reads, "" when none does
	member string // the stdlib/lib member the helper reads, "" for a shape still written in Go
}

var circuitShapes = []circuitShape{
	{helper: "check.UnfittedConnectors", source: "core/check/shapes.go", spec: "net.connectors_unfitted", member: "net.connectors_unfitted"},
	{helper: "check.NothingToProtect", source: "core/check/shapes.go", spec: "net.nothing_to_protect", member: "net.nothing_to_protect"},
	{helper: "check.PullUpOffBoard", source: "core/check/pullup_scope.go", spec: "pullup_off_board", member: "net.pullup_internal_connector"},
	{helper: "notASupply", source: "stdlib/rules/builtin/supply.go", spec: "not_a_supply"},
	{helper: "moduleFedOnly", source: "stdlib/rules/builtin/rule_bulk_cap.go", spec: "module_fed_only"},
	{helper: "check.UnfittedStrapPair", source: "core/check/shapes.go", member: "net.unfitted_strap_pair"},
}

const circuitShapesPage = "content/build/circuit-shapes.md"

// shapeSection is one "## " section of the page.
type shapeSection struct {
	heading, body string
}

// shapeSections splits the page into its "## " sections, in page order. A shape's home is the first
// section that names it, since a later section such as the Datalog one can name it in passing.
func shapeSections(page string) []shapeSection {
	var out []shapeSection
	for _, line := range strings.Split(page, "\n") {
		if h, ok := strings.CutPrefix(line, "## "); ok {
			out = append(out, shapeSection{heading: h})
			continue
		}
		if len(out) > 0 {
			out[len(out)-1].body += line + "\n"
		}
	}
	return out
}

func TestEveryCircuitShapeHasASection(t *testing.T) {
	sections := shapeSections(read(t, circuitShapesPage))
	if len(sections) < len(circuitShapes) {
		t.Fatalf("%s has %d sections, fewer than the %d shapes listed here", circuitShapesPage, len(sections), len(circuitShapes))
	}
	for _, s := range circuitShapes {
		name := "`" + s.helper + "`"
		var home *shapeSection
		for i := range sections {
			if strings.Contains(sections[i].body, name) {
				home = &sections[i]
				break
			}
		}
		if home == nil {
			t.Errorf("no section of %s names %s", circuitShapesPage, name)
			continue
		}
		if s.spec != "" && !strings.Contains(home.body, "`"+s.spec+"`") {
			t.Errorf("section %q names %s but not the Spec name %q its twin reads", home.heading, name, s.spec)
		}

		src := read(t, filepath.Join("..", s.source))
		fn := s.helper[strings.LastIndex(s.helper, ".")+1:]
		if !strings.Contains(src, "func "+fn+"(") {
			t.Errorf("%s defines no func %s, so the page names a helper the engine lacks", s.source, fn)
		}
		if s.member != "" {
			if !strings.Contains(home.body, "`"+s.member+"`") {
				t.Errorf("section %q names %s but not the library member %q that defines it", home.heading, name, s.member)
			}
			module, leaf, _ := strings.Cut(s.member, ".")
			if dl := read(t, filepath.Join("..", "stdlib", "lib", module+".dl")); !strings.Contains(dl, "\n"+leaf+"(") {
				t.Errorf("stdlib/lib/%s.dl defines no %s, so the page names a member the library lacks", module, leaf)
			}
		}
		if s.spec != "" && !specNameInSource(t, s.spec) {
			t.Errorf("no Go file under core/check or stdlib/rules/builtin registers %q", s.spec)
		}
	}
}

// specNameInSource reports whether a Spec fact or function name appears quoted in the engine source.
func specNameInSource(t *testing.T, name string) bool {
	t.Helper()
	for _, dir := range []string{"../core/check", "../stdlib/rules/builtin"} {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		for _, e := range entries {
			if !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
				continue
			}
			if strings.Contains(read(t, filepath.Join(dir, e.Name())), `"`+name+`"`) {
				return true
			}
		}
	}
	return false
}
