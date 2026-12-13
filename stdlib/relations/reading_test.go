package relations

import (
	"slices"
	"testing"

	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/classify"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// net.reading reads rev 2b's PMIC_IO_1V8: effective and max from U3's datasheet range, min from the
// name, and role's effective reading with no number (agni 2418).
func TestNetReadingNamesTheClaimItUses(t *testing.T) {
	name, typ, lo, hi := 1.8, 3.0, 2.94, 3.06
	d := &ir.Design{Nets: []*ir.Net{{Name: "PMIC_IO_1V8", Prov: &ir.Provenance{SourceFile: "t"}, Properties: []*ir.Property{
		{Key: classify.PropRole, Value: "rail", Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME, Producer: "assign:rail"}},
		{Key: classify.PropVolts, Value: "1.8", Num: &name, Unit: "V", Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME, Producer: "assign:voltage"}},
		{Key: classify.PropVolts, Value: "3", Num: &typ, Min: &lo, Max: &hi, Unit: "V", Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET, Producer: "datasheet:SYN-LDO-3V0"}},
	}}}}
	var got []string
	for _, r := range factsByRelation(mustFacts(check.NewModel(d)))[RelNetReading] {
		num := "-"
		if r.Num != nil {
			num = r.Value
		}
		got = append(got, r.Object+" "+r.Qualifier+" "+r.Value+" "+num+" "+r.Tag)
	}
	slices.Sort(got)
	want := []string{
		"role effective rail - assign:rail",
		"volts effective 3 3 datasheet:SYN-LDO-3V0",
		"volts max 3.06 3.06 datasheet:SYN-LDO-3V0",
		"volts min 1.8 1.8 assign:voltage",
	}
	if !slices.Equal(got, want) {
		t.Errorf("net.reading rows = %q, want %q", got, want)
	}
}
