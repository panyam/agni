package pack

import (
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
)

// canModule is the CAN module from paths-and-profiles.md: a line, its nodes, a clamp edge class and
// the module's asserts.
func canModule() Checks {
	return Checks{
		EdgeClasses: map[string]*configpb.EdgeClass{
			"tvs":    {Part: &configpb.PartFilter{Class: []string{"tvs"}}},
			"series": {Part: &configpb.PartFilter{Class: []string{"resistor", "inductor", "ferrite", "fuse", "net_tie"}}, ThroughRails: true},
		},
		GroupKinds: map[string]*configpb.GroupKind{
			"can-line": {Key: "bus", Role: "signal", Roles: []string{"CANH", "CANL", "terminator", "connector", "clamp"}},
			"can-node": {Key: "controller", Role: "signal", Roles: []string{"TXD", "RXD", "controller", "transceiver"},
				Links: &configpb.GroupLink{Attaches: "can-line", Through: "transceiver"}},
		},
		Asserts: []*configpb.Assert{
			{Name: "line-roles", Template: "roles-present", Params: &configpb.AssertParams{Kind: "can-line", Roles: []string{"CANH", "CANL"}}},
			{Name: "terminated", Template: "terminated", Params: &configpb.AssertParams{Kind: "can-line", High: "CANH", Low: "CANL"}},
			{Name: "protected", Template: "esd-protected", Params: &configpb.AssertParams{Kind: "can-line", Clamp: "tvs"}},
			{Name: "host", Template: "host-present", Params: &configpb.AssertParams{Kind: "can-node", Host: "controller"}},
			{Name: "dangling", Template: "not-dangling", Params: &configpb.AssertParams{Kind: "can-node"}},
			{Name: "attached", Template: "attached", Params: &configpb.AssertParams{Kind: "can-node", To: "can-line", Count: 1}},
		},
	}
}

func TestTheCANModuleLoads(t *testing.T) {
	if err := canModule().Validate(); err != nil {
		t.Fatal(err)
	}
}

// Each broken part fails by name, and a reference resolves only within the pack (agni 2491).
func TestABrokenPartFailsByName(t *testing.T) {
	for _, c := range []struct {
		why    string
		mutate func(*Checks)
		want   string
	}{
		{"link to an undeclared kind", func(c *Checks) { c.GroupKinds["can-node"].Links.Attaches = "lin-line" }, `group kind can-node attaches to "lin-line", which this pack does not declare`},
		{"link through a missing role", func(c *Checks) { c.GroupKinds["can-node"].Links.Through = "phy" }, `links through "phy", which is not one of its roles`},
		{"kind with no key", func(c *Checks) { c.GroupKinds["can-line"].Key = "" }, "group kind can-line needs a key"},
		{"unknown template", func(c *Checks) { c.Asserts[0].Template = "roles-everywhere" }, `assert line-roles: template "roles-everywhere" is not a shipped template`},
		{"undeclared kind", func(c *Checks) { c.Asserts[0].Params.Kind = "lin-line" }, `assert line-roles: kind "lin-line" is not a group kind`},
		{"missing parameter", func(c *Checks) { c.Asserts[1].Params.Low = "" }, "assert terminated: terminated needs low"},
		{"misplaced parameter", func(c *Checks) { c.Asserts[4].Params.Host = "controller" }, "assert dangling: not-dangling takes no host"},
		{"role not in the kind", func(c *Checks) { c.Asserts[0].Params.Roles = []string{"CANH", "TXD"} }, `assert line-roles: role "TXD" is not one of can-line's roles`},
		{"clamp not an edge class", func(c *Checks) { c.Asserts[2].Params.Clamp = "zener" }, `assert protected: clamp "zener" is not an edge class`},
		{"assert named twice", func(c *Checks) { c.Asserts[1].Name = "line-roles" }, "assert line-roles is named twice"},
		{"unknown part class", func(c *Checks) { c.EdgeClasses["tvs"].Part.Class = []string{"varistor"} }, `edge class tvs: part class "varistor" is not a component class`},
	} {
		m := canModule()
		for k, v := range m.GroupKinds {
			m.GroupKinds[k] = proto.Clone(v).(*configpb.GroupKind)
		}
		c.mutate(&m)
		err := m.Validate()
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error %v, want %q", c.why, err, c.want)
		}
	}
}
