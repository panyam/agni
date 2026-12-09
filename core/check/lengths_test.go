package check

import (
	"context"
	"math"
	"reflect"
	"testing"

	"github.com/panyam/agni/core/stackup"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// lengthsFixture is a signal from J1 through series R1 and AC-coupling C1 to U1, with a pull-down R5
// to GND on U1's side and a fork at J2's net, which reaches two resistors to two signal nets. Its
// board routes D_CONN 10 mm on F.Cu with one via, D_MID 2 mm on F.Cu, D_CHIP 5 mm on In1.Cu, and
// REF 15 mm on F.Cu.
func lengthsFixture() (*ir.Design, *geom.BoardGeometry) {
	comp := func(ref string) *ir.Component {
		return &ir.Component{RefDes: ref, Prov: &ir.Provenance{SourceFile: "t"}}
	}
	d := &ir.Design{
		Components: []*ir.Component{comp("J1"), comp("R1"), comp("C1"), comp("U1"), comp("R5"),
			comp("J2"), comp("R6"), comp("R7"), comp("D1"), comp("R8"), comp("R9"), comp("R10")},
		Nets: []*ir.Net{
			tnet("D_CONN", "J1.1", "R1.1"),
			tnet("D_MID", "R1.2", "C1.1"),
			tnet("D_CHIP", "C1.2", "U1.1", "R5.1"),
			tnet("GND", "R5.2", "J1.2"),
			tnet("REF", "J1.3", "U1.2"),
			tnet("FORK", "J2.1", "R6.1", "R7.1"),
			tnet("FORK_A", "R6.2", "U1.3"),
			tnet("FORK_B", "R7.2", "U1.4"),
			tnet("LED_A", "D1.1", "R8.1"),
			tnet("LOAD_IN", "U1.5", "R9.1"),
			tnet("LOAD", "R9.2", "R10.1", "U1.6"),
			tnet("PAST_LOAD", "R10.2", "U1.7"),
		},
	}
	// A supply the netlist drives without naming it a rail, as the cut's FTDI_3V3 is.
	supply := tnet("LOCAL_SUPPLY", "R8.2", "U1.8")
	supply.Attributes = map[string]string{"power_driven": "true"}
	d.Nets = append(d.Nets, supply)
	mm := func(x, y float64) *geom.Point { return &geom.Point{X: int64(x * 1e6), Y: int64(y * 1e6)} }
	seg := func(x1, x2 float64, layer string) *geom.TrackSegment {
		return &geom.TrackSegment{A: mm(x1, 0), B: mm(x2, 0), Width: 200_000, Layer: layer}
	}
	bg := &geom.BoardGeometry{UnitNm: 1, Nets: []*geom.NetCopper{
		{Net: "D_CONN", Segments: []*geom.TrackSegment{seg(0, 4, "F.Cu"), seg(4, 10, "F.Cu")},
			Vias: []*geom.Via{{At: mm(4, 0), Size: 400_000, Drill: 200_000}}},
		{Net: "D_MID", Segments: []*geom.TrackSegment{seg(10, 12, "F.Cu")}},
		{Net: "D_CHIP", Segments: []*geom.TrackSegment{seg(12, 17, "In1.Cu")}},
		{Net: "REF", Segments: []*geom.TrackSegment{seg(0, 15, "F.Cu")}},
	}}
	return d, bg
}

// A lengths row follows its net through series parts in both directions, never into a ground, and
// states its skew against the reference net (agni issue 2028).
func TestNetLengthsFollowTheSignalThroughSeriesParts(t *testing.T) {
	d, bg := lengthsFixture()
	m := NewModel(d, WithBoard(bg))
	rows := mustNetLengths(t, m, nil, []string{"D_MID", "REF", "FORK", "NOPE", "LED_A", "LOAD_IN"}, "REF")
	if len(rows) != 6 {
		t.Fatalf("rows = %d, want 6, one per named net", len(rows))
	}
	mid, ref, fork, nope, led, load := rows[0], rows[1], rows[2], rows[3], rows[4], rows[5]
	if want := []string{"LED_A"}; !reflect.DeepEqual(led.Chain, want) {
		t.Errorf("LED_A chain = %v, want %v: R8 leads to a driven supply", led.Chain, want)
	}
	if want := []string{"LOAD_IN", "LOAD"}; !reflect.DeepEqual(load.Chain, want) {
		t.Errorf("LOAD_IN chain = %v, want %v: U1 also sits on LOAD, so the chain ends there", load.Chain, want)
	}
	if want := []string{"D_CONN", "D_MID", "D_CHIP"}; !reflect.DeepEqual(mid.Chain, want) {
		t.Errorf("D_MID chain = %v, want %v", mid.Chain, want)
	}
	if want := []string{"R1", "C1"}; !reflect.DeepEqual(mid.Through, want) {
		t.Errorf("D_MID through = %v, want %v", mid.Through, want)
	}
	if mid.Length != 2 || mid.Vias != 0 || mid.ChainLength != 17 || mid.ChainVias != 1 {
		t.Errorf("D_MID length %v vias %d chain %v chain vias %d, want 2, 0, 17 and 1",
			mid.Length, mid.Vias, mid.ChainLength, mid.ChainVias)
	}
	if mid.Skew == nil || *mid.Skew != 2 || ref.Skew == nil || *ref.Skew != 0 {
		t.Errorf("skews D_MID %v REF %v, want 2 and 0 against REF's 15 mm", mid.Skew, ref.Skew)
	}
	if want := []string{"FORK"}; !reflect.DeepEqual(fork.Chain, want) {
		t.Errorf("FORK chain = %v, want %v: two resistors lead on, so the table cannot say which", fork.Chain, want)
	}
	if nope.Length != 0 || len(nope.Chain) != 1 {
		t.Errorf("a net the design lacks = %+v, want a zero row", nope)
	}
	if mid.DelayPs != nil {
		t.Errorf("D_MID delay = %v with no stack, want none", *mid.DelayPs)
	}
}

// The chain's delay adds each layer's estimate and is blank when one layer it routes on is unknown.
func TestNetLengthsDelayNeedsEveryLayer(t *testing.T) {
	d, bg := lengthsFixture()
	m := NewModel(d, WithBoard(bg))
	er := func(v float64) *float64 { return &v }
	th := func(v int64) *int64 { return &v }
	st := &geom.Stackup{Layers: []*geom.StackLayer{
		{Name: "F.Cu", Kind: "copper", Layer: "F.Cu"},
		{Name: "d1", Kind: "dielectric", Thickness: th(100_000), EpsilonR: er(4.2)},
		{Name: "In1.Cu", Kind: "copper", Layer: "In1.Cu"},
		{Name: "d2", Kind: "dielectric", Thickness: th(1_000_000), EpsilonR: er(4.6)},
		{Name: "B.Cu", Kind: "copper", Layer: "B.Cu"},
	}}
	row := mustNetLengths(t, m, st, []string{"D_MID"}, "")[0]
	f, _ := stackup.Delay(st, 1, "F.Cu", 200_000)
	in1, _ := stackup.Delay(st, 1, "In1.Cu", 200_000)
	want := 12*f + 5*in1
	if row.DelayPs == nil || math.Abs(*row.DelayPs-want) > 1e-6 {
		t.Errorf("D_MID chain delay = %v, want %.3f ps (12 mm on F.Cu and 5 mm on In1.Cu)", row.DelayPs, want)
	}
	if row.Skew != nil {
		t.Errorf("skew = %v with no reference, want none", *row.Skew)
	}
	st.Layers[3].EpsilonR = nil
	if row := mustNetLengths(t, m, st, []string{"D_MID"}, "")[0]; row.DelayPs != nil {
		t.Errorf("delay = %v with In1.Cu's lower dielectric unknown, want blank", *row.DelayPs)
	}
}

// A via's barrel adds from the stack, in its own fields, and leaves the centre-to-centre length as it
// was. A stack with a gap in the via's span leaves the barrel unknown rather than short (agni issue
// 2061).
func TestNetLengthsAddTheViaBarrelFromTheStack(t *testing.T) {
	d, bg := lengthsFixture()
	bg.Nets[0].Vias[0].LayerFrom, bg.Nets[0].Vias[0].LayerTo = "F.Cu", "In1.Cu"
	m := NewModel(d, WithBoard(bg))
	th := func(v int64) *int64 { return &v }
	st := &geom.Stackup{Layers: []*geom.StackLayer{
		{Name: "F.Mask", Kind: "mask", Thickness: th(10_000)},
		{Name: "F.Cu", Kind: "copper", Layer: "F.Cu", Thickness: th(35_000)},
		{Name: "d1", Kind: "dielectric", Thickness: th(100_000)},
		{Name: "In1.Cu", Kind: "copper", Layer: "In1.Cu", Thickness: th(35_000)},
		{Name: "d2", Kind: "dielectric", Thickness: th(1_000_000)},
		{Name: "B.Cu", Kind: "copper", Layer: "B.Cu", Thickness: th(35_000)},
	}}
	rows := mustNetLengths(t, m, st, []string{"D_CONN", "D_MID"}, "")
	conn, mid := rows[0], rows[1]
	// Half of F.Cu, all of d1 and half of In1.Cu: 17.5 + 100 + 17.5 um.
	const want = 0.135
	if conn.Barrel == nil || math.Abs(*conn.Barrel-want) > 1e-9 {
		t.Errorf("D_CONN barrel = %v, want %v mm from F.Cu to In1.Cu", conn.Barrel, want)
	}
	if mid.Barrel == nil || *mid.Barrel != 0 {
		t.Errorf("D_MID barrel = %v, want 0 for a net with no via", mid.Barrel)
	}
	if mid.ChainBarrel == nil || math.Abs(*mid.ChainBarrel-want) > 1e-9 {
		t.Errorf("D_MID chain barrel = %v, want %v mm from D_CONN's via", mid.ChainBarrel, want)
	}
	if conn.Length != 10 || mid.ChainLength != 17 {
		t.Errorf("lengths %v and %v, want 10 and 17 with the barrel kept out of them", conn.Length, mid.ChainLength)
	}
	st.Layers[2].Thickness = nil
	if row := mustNetLengths(t, m, st, []string{"D_CONN"}, "")[0]; row.Barrel != nil || row.ChainBarrel != nil {
		t.Errorf("barrel %v chain barrel %v with d1's thickness unknown, want both unknown", row.Barrel, row.ChainBarrel)
	}
	if row := mustNetLengths(t, m, nil, []string{"D_MID"}, "")[0]; row.ChainBarrel != nil || row.Barrel == nil || *row.Barrel != 0 {
		t.Errorf("with no stack, D_MID barrel %v chain barrel %v, want 0 and unknown", row.Barrel, row.ChainBarrel)
	}
}

// A chain passes a node that a test point also sits on, so a pair with a probe pad between its
// series resistor and its capacitor reads as one chain. Any other third part still ends it (agni
// issue 2061).
func TestNetLengthsChainPassesATestPoint(t *testing.T) {
	comp := func(ref string) *ir.Component {
		return &ir.Component{RefDes: ref, Prov: &ir.Provenance{SourceFile: "t"}}
	}
	d := &ir.Design{
		Components: []*ir.Component{comp("J1"), comp("R1"), comp("TP1"), comp("C1"), comp("U1"),
			comp("J2"), comp("R2"), comp("TP2"), comp("C2")},
		Nets: []*ir.Net{
			tnet("A_CONN", "J1.1", "R1.1"),
			tnet("A_MID", "R1.2", "TP1.1", "C1.1"),
			tnet("A_CHIP", "C1.2", "U1.1"),
			tnet("B_CONN", "J2.1", "R2.1", "TP2.1"),
			tnet("B_MID", "R2.2", "C2.1"),
			tnet("B_CHIP", "C2.2", "U1.2"),
		},
	}
	m := NewModel(d)
	if !m.HasClass("TP1", ClassTestPoint) {
		t.Fatalf("TP1 is not classed a test point, so this test proves nothing")
	}
	rows := mustNetLengths(t, m, nil, []string{"A_CONN", "A_MID", "B_MID"}, "")
	if want := []string{"A_CONN", "A_MID", "A_CHIP"}; !reflect.DeepEqual(rows[0].Chain, want) {
		t.Errorf("A_CONN chain = %v, want %v through TP1's node", rows[0].Chain, want)
	}
	if want := []string{"R1", "C1"}; !reflect.DeepEqual(rows[1].Through, want) {
		t.Errorf("A_MID through = %v, want %v: TP1 sits on the node and carries nothing through", rows[1].Through, want)
	}
	if want := []string{"B_CONN", "B_MID", "B_CHIP"}; !reflect.DeepEqual(rows[2].Chain, want) {
		t.Errorf("B_MID chain = %v, want %v with a test point at the chain's end", rows[2].Chain, want)
	}
}

// DiffPartner reads a declared pair first, then a name the convention completes, from either half
// (agni issue 2061).
func TestDiffPartnerReadsTheDeclaredPairThenTheConvention(t *testing.T) {
	d := &ir.Design{
		Nets: []*ir.Net{tnet("USB_P", "J1.1"), tnet("USB_N", "J1.2"), tnet("CLK_A", "J1.3"), tnet("CLK_B", "J1.4"),
			tnet("LONE_P", "J1.5"), tnet("SDA", "J1.6")},
		NetGroups: []*ir.NetGroup{{Name: "CLK", Kind: ir.NetGroupKind_NET_GROUP_KIND_DIFF_PAIR, Nets: []string{"CLK_A", "CLK_B"}}},
	}
	m := NewModel(d)
	for net, want := range map[string]string{"USB_P": "USB_N", "USB_N": "USB_P", "CLK_A": "CLK_B", "CLK_B": "CLK_A", "LONE_P": "", "SDA": ""} {
		got, ok := DiffPartner(m, net)
		if got != want || ok != (want != "") {
			t.Errorf("DiffPartner(%s) = %q, %v, want %q", net, got, ok, want)
		}
	}
}

// mustNetLengths is NetLengths for a test whose board reads cannot fail.
func mustNetLengths(t *testing.T, m Model, st *geom.Stackup, nets []string, ref string) []NetLength {
	t.Helper()
	rows, err := NetLengths(context.Background(), m, st, nets, ref)
	if err != nil {
		t.Fatal(err)
	}
	return rows
}
