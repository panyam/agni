package formats

import (
	"path/filepath"
	"testing"

	"github.com/panyam/agni/core/classify"
	"github.com/panyam/agni/internal/netgraph"
)

// TestABoardsPlaneNetsAreRailsItStates reads each public Allegro board, and each Allegro-written ODB++
// job, and holds the nets that own plane copper to the planes the board draws (agni issue 1991). Each
// such net is a declared rail, or a declared ground when its name reads as ground. A via's pad on a
// plane layer belongs to the via's net, so a reader that marked every net with copper on a plane
// layer would mark dozens of signals here.
func TestABoardsPlaneNetsAreRailsItStates(t *testing.T) {
	rails := func(names ...string) map[string]string {
		m := map[string]string{}
		for _, n := range names {
			m[n] = "rail"
		}
		return m
	}
	bbai := rails("1V8_PLLA", "3V3_SD", "MII0D_2.5V", "USB_VBUS", "VDD_1V8", "VDD_3V3", "VDD_5V", "VDD_CORE",
		"VDD_DDR", "VDD_DSPEVE", "VDD_EMMC", "VDD_GPU", "VDD_IVA", "VDD_MPU")
	bbai["GND"], bbai["GND_EARTH"] = "ground", "ground"
	pc069 := rails("P3V3")
	pc069["GND"] = "ground"
	for file, want := range map[string]map[string]string{
		filepath.Join(allegroBoards, "beaglebone-ai", "BeagleBone-AI.brd"):                    bbai,
		"../../tools/samples/odb/allegro/pc069/pc069c_toplevel_25.odb.tgz":                    pc069,
		"../../tools/samples/odb/allegro/opencellular-breakout/opencellular-breakout.odb.tgz": {"GND": "ground"},
		"../../tools/samples/odb/allegro/zaius-lv-card/zaius-lv-card.odb.tgz":                 {},
	} {
		d, err := (&Loader{}).ReadDesign(file)
		if err != nil {
			t.Fatalf("%s: %v; run `make samples-oracle`", filepath.Base(file), err)
		}
		if len(d.GetNets()) < 30 {
			t.Fatalf("%s read %d nets, too few for a real board", filepath.Base(file), len(d.GetNets()))
		}
		got := map[string]string{}
		for _, n := range d.GetNets() {
			if n.GetAttributes()[netgraph.AttrPlaneNet] == "true" {
				got[n.GetName()] = n.GetAttributes()[classify.AttrDeclaredRole]
			}
		}
		if len(got) != len(want) {
			t.Errorf("%s: %d plane nets %v, want %d %v", filepath.Base(file), len(got), got, len(want), want)
			continue
		}
		for name, role := range want {
			if got[name] != role {
				t.Errorf("%s: %s declared_role = %q, want %q", filepath.Base(file), name, got[name], role)
			}
		}
	}
}
