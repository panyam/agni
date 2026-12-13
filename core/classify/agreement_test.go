package classify

import (
	"testing"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// PMIC_IO_1V8 on rev 2b. Its name and its intent say 1.8 V, and its LDO's datasheet says 2.94 to
// 3.06 V. Both disagree with the datasheet, and the declared claim leads the pair. A domain key is
// not compared, and one kind of claim is no comparison (agni 2420).
func TestAgreeNamesTheDeclarationAgainstTheDatasheet(t *testing.T) {
	const (
		nameK     = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME
		declaredK = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED
		dsK       = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET
	)
	name := volts(nameK, "assign:voltage", 1.8)
	decl := volts(declaredK, "intent:io_rail", 1.8)
	ds := volts(dsK, "datasheet:SYN-LDO-3V0", 3.0, 2.94, 3.06)
	beaten := volts(nameK, "assign:rail-volts", 0.5)
	beaten.OverriddenBy = "assign:feedback"
	ag, ok := Agree([]*ir.Property{name, beaten, decl, ds}, PropVolts)
	if !ok || ag.Agrees() || ag.A != decl || ag.B != ds || ag.Kinds != 3 || len(ag.Claims) != 3 {
		t.Fatalf("Agree = %+v, %v; want the intent against the datasheet, 3 claims of 3 kinds", ag, ok)
	}
	three := volts(nameK, "assign:voltage", 3.0)
	if ag, ok := Agree([]*ir.Property{three, ds}, PropVolts); !ok || !ag.Agrees() {
		t.Errorf("3.0 V against 2.94 to 3.06 V: Agree = %+v, %v; want agreement", ag, ok)
	}
	if _, ok := Agree([]*ir.Property{name, beaten}, PropVolts); ok {
		t.Error("one counting kind made a comparison")
	}
	dom := &ir.Property{Key: PropDomain, Value: "PMIC", Source: &ir.PropertySource{Kind: nameK}}
	dom2 := &ir.Property{Key: PropDomain, Value: "core", Source: &ir.PropertySource{Kind: declaredK}}
	if _, ok := Agree([]*ir.Property{dom, dom2}, PropDomain); ok {
		t.Error("a domain key was compared before the key schema says how")
	}
}
