package classify

import (
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func volts(kind ir.PropertySourceKind, producer string, n float64, lohi ...float64) *ir.Property {
	p := &ir.Property{Key: PropVolts, Value: num(n), Num: &n, Unit: "V", Source: &ir.PropertySource{Kind: kind, Producer: producer}}
	if len(lohi) == 2 {
		p.Min, p.Max = &lohi[0], &lohi[1]
	}
	return p
}

// PMIC_IO_1V8 on rev 2b. The name says 1.8 V and U3's datasheet says 2.94 to 3.06 V. effective takes
// the derived claim, max takes the top of its range, and min takes the name's point (agni 2418). A
// claim that does not count is never read.
func TestReadingsNameTheClaimTheyUse(t *testing.T) {
	name := volts(ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME, "assign:voltage", 1.8)
	ds := volts(ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET, "datasheet:SYN-LDO-3V0", 3.0, 2.94, 3.06)
	beaten := volts(ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME, "assign:rail-volts", 0.5)
	beaten.OverriddenBy = "assign:feedback"
	props := []*ir.Property{name, beaten, ds}
	for _, c := range []struct {
		how   Reading
		value float64
		claim *ir.Property
	}{
		{ReadEffective, 3.0, ds},
		{ReadMax, 3.06, ds},
		{ReadMin, 1.8, name},
	} {
		got, ok := ReadProperty(props, PropVolts, c.how)
		if !ok || got.Value != c.value || got.Claim != c.claim {
			t.Errorf("%s = %v from %s, want %v from %s", c.how, got.Value, got.Claim.GetSource().GetProducer(), c.value, c.claim.GetSource().GetProducer())
		}
	}
	if _, ok := ReadProperty([]*ir.Property{beaten}, PropVolts, ReadMax); ok {
		t.Error("a beaten claim was read")
	}
}

// Without a derived claim, effective falls back to the name.
func TestEffectiveFallsBackToTheName(t *testing.T) {
	name := volts(ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME, "assign:voltage", 1.8)
	if got, ok := ReadProperty([]*ir.Property{name}, PropVolts, ReadEffective); !ok || got.Claim != name {
		t.Errorf("effective = %+v, want the name's claim", got)
	}
}
