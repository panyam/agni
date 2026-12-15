package bom

import (
	"errors"
	"slices"
	"strings"
	"testing"

	configpb "github.com/panyam/agni/gen/go/agni/v1/config"
)

var mapping = &configpb.BomMapping{RefDesColumn: "Ref Des", MpnColumn: "Manufacturer PN", ManufacturerColumn: "Manufacturer", QuantityColumn: "Qty"}

func TestReadMapsColumnsAndKeepsTheRest(t *testing.T) {
	const src = "\uFEFFRef Des,Qty,Manufacturer PN,Manufacturer,DNP\n" +
		"\"C1, C2;C3\",3,GRM188R71C104KA01D,Murata,\n" +
		",,,Subtotal,\n" +
		"U1,1,TPS62130RGTR,TI,yes\n"
	lines, err := Read(strings.NewReader(src), "bom.csv", mapping)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) != 2 {
		t.Fatalf("read %d lines, want 2 (the subtotal row has no designator)", len(lines))
	}
	if got := lines[0].GetRefDes(); !slices.Equal(got, []string{"C1", "C2", "C3"}) {
		t.Errorf("C line designators %v", got)
	}
	if l := lines[0]; l.GetMpn() != "GRM188R71C104KA01D" || l.GetManufacturer() != "Murata" || l.GetQuantity() != 3 {
		t.Errorf("C line = %v", l)
	}
	if got := lines[1].GetAttributes()["DNP"]; got != "yes" {
		t.Errorf("U1's DNP attribute %q, want yes", got)
	}
	if got := lines[1].GetProv().GetSpan().GetLine(); got != 4 {
		t.Errorf("U1's line %d, want 4", got)
	}
}

func TestReadRefusesAMissingDesignatorColumn(t *testing.T) {
	if _, err := Read(strings.NewReader("Part,Qty\nR1,1\n"), "bom.csv", mapping); !errors.Is(err, ErrNoRefDesColumn) {
		t.Errorf("a file with no Ref Des column read with %v, want ErrNoRefDesColumn", err)
	}
	if _, err := Read(strings.NewReader("Ref Des\nR1\n"), "bom.csv", &configpb.BomMapping{}); !errors.Is(err, ErrNoRefDesColumn) {
		t.Errorf("a mapping with no ref_des_column read with %v, want ErrNoRefDesColumn", err)
	}
	if _, err := Read(strings.NewReader("Ref Des,Qty\nR1,1\n"), "bom.csv", mapping); err == nil || !strings.Contains(err.Error(), "Manufacturer PN") {
		t.Errorf("a missing part number column read with %v, want an error naming it", err)
	}
}

func TestReadSplitsTabsAndExpandsRangesOnlyWhenAsked(t *testing.T) {
	m := &configpb.BomMapping{RefDesColumn: "Designator"}
	lines, err := Read(strings.NewReader("Designator\tNote\nR1-R3 R7\tpull-ups\n"), "bom.tsv", m)
	if err != nil {
		t.Fatal(err)
	}
	if got := lines[0].GetRefDes(); !slices.Equal(got, []string{"R1-R3", "R7"}) {
		t.Errorf("without expand_ranges, designators %v", got)
	}
	m.ExpandRanges = true
	lines, err = Read(strings.NewReader("Designator\tNote\nR1-R3 R7 J2-K4\tpull-ups\n"), "bom.tsv", m)
	if err != nil {
		t.Fatal(err)
	}
	if got := lines[0].GetRefDes(); !slices.Equal(got, []string{"R1", "R2", "R3", "R7", "J2-K4"}) {
		t.Errorf("with expand_ranges, designators %v", got)
	}
}

// A team's own part number reads into its own field, which an approved parts list keys on, and is not
// kept again as an attribute (agni issue 2503).
func TestReadKeepsTheTeamPartNumber(t *testing.T) {
	m := &configpb.BomMapping{RefDesColumn: "Ref", MpnColumn: "MPN", PartNumberColumn: "Internal PN"}
	lines, err := Read(strings.NewReader("Ref,MPN,Internal PN\nC1,GRM155R61H104KE14D,CAP-100N-0402\nC2,,CAP-100N-0402\n"), "bom.csv", m)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range lines {
		if l.GetPartNumber() != "CAP-100N-0402" || l.GetAttributes()["Internal PN"] != "" {
			t.Errorf("line %v; want part_number CAP-100N-0402 and no attribute", l)
		}
	}
	if _, err := Read(strings.NewReader("Ref,MPN\nC1,X\n"), "bom.csv", m); err == nil || !strings.Contains(err.Error(), "part_number") {
		t.Errorf("a missing part number column = %v; want it named", err)
	}
}
