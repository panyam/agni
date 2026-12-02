package stackup

import (
	"math"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

func f(v float64) *float64 { return &v }
func n(v int64) *int64     { return &v }

// A four-layer stack in nanometres: F.Cu over 0.1 mm of er 4.2, In1.Cu between 0.1 mm of er 4.2
// and 1.2 mm of er 4.6, In2.Cu with no epsilon_r under it, and B.Cu under a dielectric with no
// thickness.
func fourLayers() *geom.Stackup {
	return &geom.Stackup{Layers: []*geom.StackLayer{
		{Name: "F.Mask", Kind: "mask"},
		{Name: "F.Cu", Kind: "copper", Layer: "F.Cu", Thickness: n(35_000)},
		{Name: "dielectric 1", Kind: "dielectric", Thickness: n(100_000), EpsilonR: f(4.2)},
		{Name: "In1.Cu", Kind: "copper", Layer: "In1.Cu", Thickness: n(35_000)},
		{Name: "dielectric 2", Kind: "dielectric", Thickness: n(1_200_000), EpsilonR: f(4.6)},
		{Name: "In2.Cu", Kind: "copper", Layer: "In2.Cu", Thickness: n(35_000)},
		{Name: "dielectric 3", Kind: "dielectric", Thickness: n(100_000)},
		{Name: "B.Cu", Kind: "copper", Layer: "B.Cu", Thickness: n(35_000)},
		{Name: "B.Mask", Kind: "mask"},
	}}
}

// A delay comes from the stack's dielectric constants, as a stripline between two dielectrics and a
// microstrip on an outer layer, and is blank where a value it needs is missing (agni issue 2028).
func TestDelayEstimatesEachLayerFromItsDielectrics(t *testing.T) {
	st := fourLayers()
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 1e-6 {
			t.Errorf("%s = %.6f ps/mm, want %.6f", name, got, want)
		}
	}
	// In1.Cu: the mean of 4.2 and 4.6 is 4.4.
	in1, ok := Delay(st, 1, "In1.Cu", 200_000)
	if !ok {
		t.Fatal("In1.Cu has both dielectrics' constants, so its delay is known")
	}
	near("In1.Cu", in1, PsPerMm*math.Sqrt(4.4))
	// F.Cu: a 0.2 mm track over 0.1 mm of er 4.2.
	fcu, ok := Delay(st, 1, "F.Cu", 200_000)
	if !ok {
		t.Fatal("F.Cu has its dielectric's constant and thickness, so its delay is known")
	}
	near("F.Cu", fcu, PsPerMm*math.Sqrt(5.2/2+3.2/2/math.Sqrt(1+12*0.5)))
	if !(fcu < in1) {
		t.Errorf("F.Cu's microstrip delay %.3f should be under In1.Cu's stripline %.3f, since part of its field is in air", fcu, in1)
	}
	for _, layer := range []string{"In2.Cu", "B.Cu", "Edge"} {
		if _, ok := Delay(st, 1, layer, 200_000); ok {
			t.Errorf("%s has a delay, want none", layer)
		}
	}
}
