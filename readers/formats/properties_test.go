package formats

import (
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// propertyCorpus lists every design file under the examples and the fetched sample boards that a
// reader claims as a netlist.
func propertyCorpus(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, root := range []string{"../../examples", "../../tools/samples/boards"} {
		_ = filepath.WalkDir(root, func(path string, e fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			if e.IsDir() && (e.Name() == "node_modules" || e.Name() == "testdata") {
				return filepath.SkipDir
			}
			if !e.IsDir() && HasNetlist(path) {
				out = append(out, path)
			}
			return nil
		})
	}
	return out
}

// allProperties lists every property list in a design: each net's, each component's and each pin's.
func allProperties(d *ir.Design) [][]*ir.Property {
	var out [][]*ir.Property
	for _, n := range d.GetNets() {
		out = append(out, n.GetProperties())
	}
	for _, c := range d.GetComponents() {
		out = append(out, c.GetProperties())
		for _, pp := range c.GetPinProperties() {
			out = append(out, pp.GetProperties())
		}
	}
	return out
}

func propsOf(ps []*ir.Property, key string) []*ir.Property {
	var out []*ir.Property
	for _, p := range ps {
		if p.GetKey() == key {
			out = append(out, p)
		}
	}
	return out
}

// TestPropertiesReadAsTheModelDoes checks that the stamped properties give the answers check.Model
// gives today, on every board of the example and sample corpus (agni 2411). A net's "role" set is its
// role set, its "volts" is the voltage the name-voltage relations report, a pin's "role" is
// Model.PinRole and a component's "class" set is Model.Classes. Every property names a source.
func TestPropertiesReadAsTheModelDoes(t *testing.T) {
	var designs, nets, roles, volts, internalSkipped, overriddenRoles, pinRoles, classes int
	producers := map[string]int{}
	for _, path := range propertyCorpus(t) {
		d, err := (&Loader{}).ReadDesign(path)
		if err != nil {
			continue
		}
		designs++
		m := check.NewModel(d)
		for _, ps := range allProperties(d) {
			for _, p := range ps {
				if p.GetSource().GetProducer() == "" {
					t.Errorf("%s: property %s=%s from %q names no producer", path, p.GetKey(), p.GetValue(), p.GetSource().GetRule())
				}
				producers[strings.SplitN(p.GetSource().GetProducer(), ":", 2)[0]]++
			}
		}
		for _, n := range d.GetNets() {
			nets++
			// A role can have several claims, a declared one and a name's, and each is kept. The
			// claims that count give the role set, each role once. A beaten claim stays, marked.
			var got []string
			for _, p := range propsOf(n.GetProperties(), classify.PropRole) {
				if p.GetSource().GetKind() == ir.PropertySourceKind_PROPERTY_SOURCE_KIND_UNSPECIFIED {
					t.Errorf("%s: net %s role %s has no source kind", path, n.GetName(), p.GetValue())
				}
				if p.GetOverriddenBy() != "" {
					overriddenRoles++
					continue
				}
				if !slices.Contains(got, p.GetValue()) {
					got = append(got, p.GetValue())
				}
			}
			if want := classify.RoleTokens(n); !slices.Equal(got, want) {
				t.Errorf("%s: net %s role properties %v, want %v", path, n.GetName(), got, want)
			}
			roles += len(got)

			want, ok := m.NominalVoltage(n.GetName())
			var vs []*ir.Property
			beaten := false
			for _, p := range propsOf(n.GetProperties(), classify.PropVolts) {
				if p.GetOverriddenBy() != "" {
					beaten = true
					continue
				}
				vs = append(vs, p)
			}
			if ok && m.IsRegulatorInternalNet(n) {
				ok = false
				if !beaten {
					t.Errorf("%s: net %s is a regulator internal whose name reads %g, and has no overridden volts claim", path, n.GetName(), want)
				}
				internalSkipped++
			}
			switch {
			case !ok && len(vs) != 0:
				t.Errorf("%s: net %s has volts %s, want none", path, n.GetName(), vs[0].GetValue())
			case ok && len(vs) != 1:
				t.Errorf("%s: net %s has %d volts properties, want one of %g", path, n.GetName(), len(vs), want)
			case ok:
				v := vs[0]
				if v.GetNum() != want || v.GetValue() != strconv.FormatFloat(want, 'g', -1, 64) || v.GetUnit() != "V" {
					t.Errorf("%s: net %s volts %q (%g %s), want %g V", path, n.GetName(), v.GetValue(), v.GetNum(), v.GetUnit(), want)
				}
				if v.GetSource().GetRule() == "" || v.GetSource().GetOriginHash() == "" {
					t.Errorf("%s: net %s volts source %v names no pattern or lexicon hash", path, n.GetName(), v.GetSource())
				}
				volts++
			}
		}

		pins := map[string]string{}
		for _, c := range d.GetComponents() {
			for _, pp := range c.GetPinProperties() {
				for _, p := range propsOf(pp.GetProperties(), classify.PropRole) {
					pins[c.GetRefDes()+"\x00"+pp.GetDesignator()] = p.GetValue()
				}
			}
			var got []string
			for _, p := range propsOf(c.GetProperties(), classify.PropClass) {
				got = append(got, p.GetValue())
			}
			var want []string
			for _, cl := range m.Classes(c.GetRefDes()) {
				want = append(want, string(cl))
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s: component %s class properties %v, want %v", path, c.GetRefDes(), got, want)
			}
			classes += len(got)
		}
		for _, p := range m.Pins() {
			key := p.Component.RefDes + "\x00" + p.Designator
			want := m.PinRole(p.Component.RefDes, p.Designator)
			got, stamped := pins[key]
			switch {
			case want == check.RoleUnknown && stamped:
				t.Errorf("%s: pin %s.%s has role %s, want none", path, p.Component.RefDes, p.Designator, got)
			case want != check.RoleUnknown && got != string(want):
				t.Errorf("%s: pin %s.%s role %q, want %q", path, p.Component.RefDes, p.Designator, got, want)
			case stamped:
				pinRoles++
			}
			delete(pins, key)
		}
		for key, role := range pins {
			t.Errorf("%s: pin %q has role %s but the model lists no such pin", path, key, role)
		}
	}
	// Count guards. A corpus that failed to read, or a pass that stamped nothing, must not pass.
	// internalSkipped is the positive control for the regulator-internal rule: some net such as
	// 12V_FB reads a voltage off its name and still gets no volts.
	t.Logf("designs %d, nets %d, roles %d, volts %d, internals skipped %d, overridden roles %d, pin roles %d, classes %d",
		designs, nets, roles, volts, internalSkipped, overriddenRoles, pinRoles, classes)
	t.Logf("producers by prefix %v", producers)
	if producers["assign"] < 1000 || producers["vocab"] < 1000 || producers["format"] < 1 || producers["infer"] < 1 {
		t.Errorf("producers by prefix %v, want assignments, vocabularies, a format declaration and a supply-pin inference among them", producers)
	}
	if designs < 10 || nets < 1000 || roles < 100 || volts < 50 || internalSkipped < 1 || overriddenRoles < 1 || pinRoles < 200 || classes < 200 {
		t.Fatalf("corpus too small to trust: designs %d, nets %d, roles %d, volts %d, internals skipped %d, pin roles %d, classes %d",
			designs, nets, roles, volts, internalSkipped, pinRoles, classes)
	}
}
