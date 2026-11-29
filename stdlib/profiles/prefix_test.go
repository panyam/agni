package profiles

import (
	"strings"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// pcieLike is a completeness profile whose signals share generic serdes suffixes (_TXP/_RXP/...).
// When a prefix is set, it tells its nets apart from a foreign serdes of the same suffix.
func pcieLike(prefix string) Profile {
	return Profile{Name: "PCIeTest", Signals: []Signal{
		{Name: "PETP", Prefix: prefix, Suffix: "_TXP", Anchor: true},
		{Name: "PETN", Prefix: prefix, Suffix: "_TXN"},
		{Name: "PERP", Prefix: prefix, Suffix: "_RXP"},
		{Name: "PERN", Prefix: prefix, Suffix: "_RXN"},
		{Name: "PERST", Prefix: prefix, Suffix: "_RSTn"},
	}, Requirements: []Requirement{{Type: "signal-missing"}}}
}

// foreignSerdesOnly is a design with NO PCIe, only a UWB serdes that shares the _TXP/_TXN suffixes.
// A suffix-only profile over-matches it (anchors on FIRA_SERDES_TXP and reports the PCIe signals it
// lacks); a prefix keeps the profile off it entirely (WS3-057).
func foreignSerdesOnly() *ir.Design {
	return &ir.Design{Nets: []*ir.Net{
		net("FIRA_SERDES_TXP", "U9.1"),
		net("FIRA_SERDES_TXN", "U9.2"),
	}}
}

func TestSignalPrefixDiscriminatesForeignAnchor(t *testing.T) {
	d := check.NewModel(foreignSerdesOnly())
	// Suffix-only, the _TXP anchor anchors on the foreign serdes and reports PCIe's other signals
	// "missing", the false positive. (This guards that the prefix fixes it, not the design.)
	if fs := check.RunBackground(d, Compile(pcieLike(""))); len(fs) == 0 {
		t.Fatal("suffix-only profile: expected an over-match false positive on the foreign serdes, got none")
	}
	// Prefixed, the anchor requires the PCIE_ prefix too, so no PCIE_ nets means the profile is not
	// in use and reports nothing on the unrelated serdes.
	if fs := check.RunBackground(d, Compile(pcieLike("PCIE_"))); len(fs) != 0 {
		t.Fatalf("prefixed profile: want 0 findings on a design with no PCIe, got %d: %+v", len(fs), fs)
	}
}

// KiCad names a net with its sheet path, so a PCIE_TXP label reads /PCIE_TXP on the root sheet and
// /host/PCIE_TXP on a sheet called host. A prefix tests the name after the last slash, so both match.
// A sheet called PCIE_X does not lend its name to the nets drawn on it (agni issue 1951).
func TestSignalPrefixMatchesUnderASheetPath(t *testing.T) {
	pcie := Profile{Name: "PCIe", Signals: []Signal{
		{Name: "TX", Prefix: "PCIE_", Suffix: "_TX"},
		{Name: "RX", Prefix: "PCIE_", Suffix: "_RX"},
	}}
	if !InUse(check.NewModel(&ir.Design{Nets: nets("/PCIE_TX", "/host/PCIE_RX")}), pcie) {
		t.Error("InUse: /PCIE_TX and /host/PCIE_RX are PCIe's nets under a sheet path")
	}
	if InUse(check.NewModel(&ir.Design{Nets: nets("/PCIE_X/LIN_TX", "/PCIE_X/CAN_RX")}), pcie) {
		t.Error("InUse: a sheet named PCIE_X does not make its nets PCIe's")
	}
	// The datalog twin. The anchor sits under a sheet path and PERST is absent, so signal-missing
	// fires on the anchor and names PERST.
	d := &ir.Design{Nets: []*ir.Net{
		net("/PCIE_TXP", "U1.1"), net("/host/PCIE_TXN", "U1.2"),
		net("/host/PCIE_RXP", "U1.3"), net("/PCIE_RXN", "U1.4"),
		net("/PCIE_X/FIRA_RSTn", "U9.1"),
	}}
	var got []string
	for _, f := range check.RunBackground(check.NewModel(d), Compile(pcieLike("PCIE_"))) {
		got = append(got, check.EntityRef(f.Subject)+" "+f.Message)
	}
	if len(got) != 1 || !strings.HasPrefix(got[0], "/PCIE_TXP ") || !strings.Contains(got[0], "PERST") {
		t.Errorf("want one signal-missing on /PCIE_TXP naming PERST, got %v", got)
	}
}
