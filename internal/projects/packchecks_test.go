package projects

import (
	"strings"
	"testing"
)

// A project declares edge classes, group kinds and asserts, and a broken one fails to load naming
// the part (agni 2491).
func TestAProjectDeclaresGroupKinds(t *testing.T) {
	doc := `name: gw
edge_classes:
  tvs: {part: {class: [tvs]}}
group_kinds:
  can-line: {key: bus, role: signal, roles: [CANH, CANL, clamp]}
  can-node: {key: controller, role: signal, roles: [TXD, RXD, transceiver], links: {attaches: can-line, through: transceiver}}
asserts:
  - {name: protected, template: esd-protected, params: {kind: can-line, clamp: tvs}}
`
	_, p, _, err := ParseProject(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	cfg := p.GetConfig()
	if cfg.GetGroupKinds()["can-node"].GetLinks().GetAttaches() != "can-line" || cfg.GetEdgeClasses()["tvs"] == nil || cfg.GetAsserts()[0].GetParams().GetClamp() != "tvs" {
		t.Errorf("config = %v, want the two kinds, the edge class and the assert", cfg)
	}
	broken := strings.Replace(doc, "attaches: can-line", "attaches: lin-line", 1)
	if _, _, _, err := ParseProject(strings.NewReader(broken)); err == nil || !strings.Contains(err.Error(), `group kind can-node attaches to "lin-line"`) {
		t.Errorf("a link to an undeclared kind = %v, want an error naming both", err)
	}
	typo := strings.Replace(doc, "roles: [CANH", "rolez: [CANH", 1)
	if _, _, _, err := ParseProject(strings.NewReader(typo)); err == nil || !strings.Contains(err.Error(), "rolez") {
		t.Errorf("a misspelled field = %v, want an error naming it", err)
	}
}
