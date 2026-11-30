package builtin

import (
	"context"
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// ledFixture wires three LEDs and a zener-shaped diode. LED1 is reversed (anode on GND,
// cathode on a rail) and fires. LED2 is forward and is silent. LED3 has unnamed pins and
// is silent (RoleUnknown, never guess). D1 is reversed, but it is a diode, not an LED, so
// it is silent.
func ledFixture() *ir.Design {
	led := &ir.PartType{Name: "LED", Pins: []*ir.Pin{
		{Designator: "1", Name: "A", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
		{Designator: "2", Name: "K", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
	}}
	bare := &ir.PartType{Name: "LEDBARE", Pins: []*ir.Pin{
		{Designator: "1", Name: "~", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
		{Designator: "2", Name: "~", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
	}}
	zener := &ir.PartType{Name: "ZENER", Pins: []*ir.Pin{ // no "led" token, so the D prefix stays a diode
		{Designator: "1", Name: "A", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
		{Designator: "2", Name: "K", Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE},
	}}
	comp := func(ref, part string) *ir.Component {
		return &ir.Component{RefDes: ref, Prov: &ir.Provenance{SourceFile: "t"},
			Sections: []*ir.ComponentSection{{PartRef: part, LibraryRef: "lib"}}}
	}
	d := &ir.Design{
		Libraries: []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{led, bare, zener}}},
		Components: []*ir.Component{
			comp("LED1", "LED"), comp("LED2", "LED"), comp("LED3", "LEDBARE"), comp("D1", "ZENER"),
		},
		Nets: []*ir.Net{
			tnet("GND", "LED1.1", "LED2.2", "LED3.1", "D1.1"),
			tnet("+3V3", "LED1.2", "LED2.1", "LED3.2", "D1.2"),
		},
	}
	return d
}

func TestLedPolarity(t *testing.T) {
	m := check.NewModel(ledFixture())
	fs := ledPolarity.Findings(context.Background(), m)
	if len(fs) != 1 || check.EntityRef(fs[0].Subject) != "LED1" || fs[0].Subject.Kind != check.KindComponent {
		t.Fatalf("findings = %+v, want exactly LED1", fs)
	}
}

// An LED whose pins carry no recognizable names has no anode or cathode to compare, so it is not
// considered rather than passed (#769). A forward LED still passes.
func TestLedPolarityUnknownRolesNotConsidered(t *testing.T) {
	v := ruleVerdictOn(ledPolarity, ledFixture(), "LED3")
	if v == nil || v.Outcome != check.NotConsidered {
		t.Fatalf("LED3 with unnamed pins: verdict %+v, want not-considered", v)
	}
	if !strings.Contains(v.Reason, "anode") || !strings.Contains(v.Reason, "cathode") {
		t.Errorf("reason %q does not say which roles were unread", v.Reason)
	}
	if got := verdictOn(t, ledPolarity, ledFixture(), "LED2"); got != string(check.Pass) {
		t.Errorf("forward LED2 = %q, want pass", got)
	}
	if got := verdictOn(t, ledPolarity, ledFixture(), "LED1"); got != string(check.Fail) {
		t.Errorf("reversed LED1 = %q, want fail", got)
	}
}

// TestPinNetConflict checks that the tripwire fires on a genuinely multi-claimed pin. It is silent
// when the multi-claim is the mechanical symptom of a ref-des collision. That root cause belongs to
// duplicate-ref-des, a lesson from the sheetnav fixture.
func TestPinNetConflict(t *testing.T) {
	d := &ir.Design{
		Components: []*ir.Component{{RefDes: "U1", Prov: &ir.Provenance{SourceFile: "t"}}},
		Nets: []*ir.Net{
			tnet("NET_A", "U1.3"),
			tnet("NET_B", "U1.3", "U1.4"),
		},
	}
	fs := pinNetConflict.Findings(context.Background(), check.NewModel(d))
	if len(fs) != 1 || fs[0].Subject.Ref != "U1" || fs[0].Subject.Pin != "3" || fs[0].Subject.Kind != check.KindPin {
		t.Fatalf("findings = %+v, want one KindPin finding on U1 pin 3", fs)
	}
	if fs[0].Message != "pin appears in more than one net (NET_A, NET_B); a pin belongs to exactly one" {
		t.Errorf("message = %q", fs[0].Message)
	}

	d.InputDiagnostics = &ir.InputDiagnostics{RefDesCollisions: []*ir.RefDesCollision{{RefDes: "U1"}}}
	if fs := pinNetConflict.Findings(context.Background(), check.NewModel(d)); len(fs) != 0 {
		t.Errorf("collided ref-des still fired pin-net-conflict: %+v", fs)
	}
}

func TestPinRoleAndNetOnModel(t *testing.T) {
	m := check.NewModel(ledFixture())
	if r := m.PinRole("LED1", "1"); r != check.RoleAnode {
		t.Errorf("LED1.1 role = %s, want anode", r)
	}
	if r := m.PinRole("D1", "2"); r != check.RoleCathode {
		t.Errorf("D1.2 role = %s, want cathode (diode family)", r)
	}
	if n := m.PinNetName("LED1", "2"); n != "+3V3" {
		t.Errorf("LED1.2 net = %q, want +3V3", n)
	}
	if n := m.PinNetName("LED1", "9"); n != "" {
		t.Errorf("unknown pin net = %q, want empty", n)
	}
}

// TestPinNetConflictSkipsPlaceholderRefDes covers placeholder designators. "A pin belongs to
// exactly one net" is a claim about a PIN, and (R?, 1) does not name one. On a real export 176
// un-annotated resistors shared that key. The index saw one pin on 129 nets, and the rule reported
// 81 findings about a netlist that is fine. Suppressing them does not hide a defect. The rule
// declines to assert uniqueness over a non-identity, and the un-annotated parts are reported on
// their own terms instead.
func TestPinNetConflictSkipsPlaceholderRefDes(t *testing.T) {
	for _, ref := range []string{"R?", "C?", "REF**", "C?1845"} {
		t.Run(ref, func(t *testing.T) {
			d := &ir.Design{
				Components: []*ir.Component{{RefDes: ref, Prov: &ir.Provenance{SourceFile: "t"}}},
				Nets:       []*ir.Net{tnet("NET_A", ref+".1"), tnet("NET_B", ref+".1")},
			}
			if fs := pinNetConflict.Findings(context.Background(), check.NewModel(d)); len(fs) != 0 {
				t.Errorf("placeholder %q reported %d conflicts, want none: %+v", ref, len(fs), fs)
			}
		})
	}
}

// TestPinNetConflictStillFiresOnRealRefDes is the guard for the suppression above. A genuine pin on
// two nets is still malformed input, and narrowing the rule must not silence it. A designator that
// merely CONTAINS a digit run or letters is a real identity.
func TestPinNetConflictStillFiresOnRealRefDes(t *testing.T) {
	for _, ref := range []string{"R1845", "C1665", "U120"} {
		t.Run(ref, func(t *testing.T) {
			d := &ir.Design{
				Components: []*ir.Component{{RefDes: ref, Prov: &ir.Provenance{SourceFile: "t"}}},
				Nets:       []*ir.Net{tnet("NET_A", ref+".1"), tnet("NET_B", ref+".1")},
			}
			if fs := pinNetConflict.Findings(context.Background(), check.NewModel(d)); len(fs) != 1 {
				t.Errorf("real ref-des %q reported %d conflicts, want 1: %+v", ref, len(fs), fs)
			}
		})
	}
}

// An RGB LED names a cathode per channel (RK, GK, BK) on a common-anode part, or an anode per channel
// (RA, GA, BA) on a common-cathode one. Each reads by its roles rather than as not-considered, and a
// reversed channel fails the part (agni issue 1960).
func TestLedPolarityReadsAnRGBLEDByChannel(t *testing.T) {
	pin := func(des, name string) *ir.Pin {
		return &ir.Pin{Designator: des, Name: name, Direction: ir.PinDirection_PIN_DIRECTION_PASSIVE}
	}
	anodeCommon := &ir.PartType{Name: "LED_RGB_CA", Pins: []*ir.Pin{pin("1", "A"), pin("2", "RK"), pin("3", "GK"), pin("4", "BK")}}
	cathodeCommon := &ir.PartType{Name: "LED_RGB_CC", Pins: []*ir.Pin{pin("1", "RA"), pin("2", "GA"), pin("3", "BA"), pin("4", "K")}}
	comp := func(ref, part string) *ir.Component {
		return &ir.Component{RefDes: ref, Prov: &ir.Provenance{SourceFile: "t"},
			Sections: []*ir.ComponentSection{{PartRef: part, LibraryRef: "lib"}}}
	}
	d := &ir.Design{
		Libraries:  []*ir.PartLibrary{{Name: "lib", Parts: []*ir.PartType{anodeCommon, cathodeCommon}}},
		Components: []*ir.Component{comp("LED5", "LED_RGB_CA"), comp("LED6", "LED_RGB_CA"), comp("LED7", "LED_RGB_CC")},
		Nets: []*ir.Net{
			tnet("+3V3", "LED5.1", "LED6.3"),
			tnet("GND", "LED6.1", "LED7.4"),
			tnet("R_DRV", "LED5.2", "LED6.2", "LED7.1"),
			tnet("G_DRV", "LED5.3", "LED7.2"),
			tnet("B_DRV", "LED5.4", "LED6.4", "LED7.3"),
		},
	}
	for ref, want := range map[string]check.Outcome{"LED5": check.Pass, "LED6": check.Fail, "LED7": check.Pass} {
		v := ruleVerdictOn(ledPolarity, d, ref)
		if v == nil || v.Outcome != want {
			t.Errorf("%s: verdict %+v, want %s", ref, v, want)
		}
	}
}
