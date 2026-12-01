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

// TestAPourOnASupplyNameIsARailTheBoardStates reads boards whose supplies are pours on signal layers
// rather than planes, and holds the nets a pour marks to the ones whose names read as supplies (agni
// issues 1996 and 2012). foxbms's slave board pours its cell-feedback and fused-cell sense nets on
// inner layers too, jetson pours its bucks' switch nodes, and reform pours a 30V_GATE gate-drive
// node, so a reader that took every pour as a rail would mark those. A board with a long list holds
// the nets in want and the nets in not, and the rest hold want exactly. The count guard holds the
// pours read, so an empty read cannot pass.
func TestAPourOnASupplyNameIsARailTheBoardStates(t *testing.T) {
	roles := func(rails []string, grounds ...string) map[string]string {
		m := map[string]string{}
		for _, n := range rails {
			m[n] = "rail"
		}
		for _, n := range grounds {
			m[n] = "ground"
		}
		return m
	}
	boards := "../../tools/samples/boards"
	for _, tc := range []struct {
		file      string
		want      map[string]string
		not       []string
		minPoured int
	}{
		{"../../tools/samples/altium/osp-carrier-v8/OSP_Carrier_V8.PcbDoc",
			roles([]string{"+3V3_A", "+3V3_D", "+3V3_F", "+3V7", "+3V7_BATT"}, "AGND", "GND"), nil, 7},
		{filepath.Join(altiumBoards, "hw-master", "master.PcbDoc"),
			roles([]string{"+3.3V_0", "+3.3V_1", "SUPPLY_EXT_0", "SUPPLY_EXT_2"}, "GND_0", "GND_1", "GND_EXT_0", "GND_EXT_2"), nil, 10},
		{filepath.Join(altiumBoards, "hw-extension", "extension.PcbDoc"),
			roles([]string{"+3.3V_0", "CAN_TRANS_1_EXT_SUPPLY", "CONTACTOR_FEEDBACK_SUPPLY_EXT", "ISO_GPIO_SUPPLY", "SUPPLY_EXT_0", "SUPPLY_EXT_2"},
				"GND_0", "GND_EXT_0", "GND_EXT_1", "GND_EXT_2", "GND_EXT_3"), nil, 30},
		{filepath.Join(altiumBoards, "hw-slave-12-ltc6811-1", "slave.PcbDoc"),
			roles([]string{"+5.0V_VREG_0", "+5.0V_VREG_1", "VIN_0", "VIN_1"}), nil, 40},
		{filepath.Join(allegroBoards, "beaglebone-ai", "BeagleBone-AI.brd"),
			roles([]string{"1V8_PHY_HDMI", "1V8_PHY_SATA", "1V8_PLL", "3V3_USB", "TYPEC_VBUS", "VDD_CAPE_5V", "VDD_TYPE C", "VTT"}), nil, 19},
		{"../../tools/samples/odb/allegro/pc069/pc069c_toplevel_25.odb.tgz",
			roles([]string{"AVDD", "CVCC", "FMC_I2C_VCC", "P1V8", "UNNAMED_11_CON20PSFP_I175_VCCR", "UNNAMED_11_CON20PSFP_I175_VCCT"}), nil, 100},
		{"../../tools/samples/odb/allegro/opencellular-breakout/opencellular-breakout.odb.tgz",
			roles([]string{"PWR_IN_12V"}), nil, 5},
		{filepath.Join(boards, "jetson-agx-thor-baseboard", "jetson-agx-thor-baseboard.kicad_pcb"),
			roles([]string{"+1V8", "+5V", "/DCDC/12V_OUT", "/USB Hub/USBC3_VBUS", "SYS_VIN_HV"}, "GND"),
			[]string{"/DCDC/12V_SW", "/DCDC/1V8_SW", "/Power/USBPD1_HV", "/SFP/SH"}, 40},
		{filepath.Join(boards, "mnt-reform-motherboard30", "reform2-motherboard30.kicad_pcb"),
			roles([]string{"+1V2", "+1V5", "VIN"}, "GND"), []string{"30V_GATE", "BAT1FUSED", "Net-(U2-SW1)"}, 10},
	} {
		d, err := (&Loader{}).ReadDesign(tc.file)
		if err != nil {
			t.Fatalf("%s: %v; run `make samples-oracle`", filepath.Base(tc.file), err)
		}
		got, poured, pouredName := map[string]string{}, 0, map[string]bool{}
		for _, n := range d.GetNets() {
			if n.GetAttributes()[netgraph.AttrPourNet] != "true" {
				continue
			}
			poured++
			pouredName[n.GetName()] = true
			if r := n.GetAttributes()[classify.AttrDeclaredRole]; r != "" {
				got[n.GetName()] = r
			}
		}
		if poured < tc.minPoured {
			t.Errorf("%s: %d poured nets, want at least %d", filepath.Base(tc.file), poured, tc.minPoured)
		}
		if tc.not == nil && len(got) != len(tc.want) {
			t.Errorf("%s: pours declared %d nets %v, want %d %v", filepath.Base(tc.file), len(got), got, len(tc.want), tc.want)
			continue
		}
		for name, role := range tc.want {
			if got[name] != role {
				t.Errorf("%s: %s declared_role = %q, want %q", filepath.Base(tc.file), name, got[name], role)
			}
		}
		for _, name := range tc.not {
			if !pouredName[name] {
				t.Errorf("%s: %s owns no pour, so it controls nothing here", filepath.Base(tc.file), name)
			}
			if got[name] != "" {
				t.Errorf("%s: %s is poured and declared %q, want no declared role", filepath.Base(tc.file), name, got[name])
			}
		}
	}
}
