package ipc2581

import (
	"bytes"
	"regexp"
	"slices"
	"testing"
)

// TestBomPopulateFalseMarksThePartDNP holds the reader to joining a BOM's populate="false" onto the
// part as dnp=yes, and to declaring dnp only when the file has a BOM (agni issue 1970). board.xml
// marks R1 and R2 populate="TRUE", so the test flips R2 and, for the last case, drops the BOM.
func TestBomPopulateFalseMarksThePartDNP(t *testing.T) {
	src := readFixture(t, "board.xml")
	flipped := bytes.Replace(src, []byte(`<RefDes name="R2" populate="TRUE"/>`), []byte(`<RefDes name="R2" populate="FALSE"/>`), 1)
	if bytes.Equal(flipped, src) {
		t.Fatal("board.xml no longer marks R2 populate=TRUE; update the test")
	}
	noBom := regexp.MustCompile(`(?s)<Bom .*?</Bom>`).ReplaceAll(src, nil)
	if bytes.Equal(noBom, src) {
		t.Fatal("board.xml has no Bom to drop; update the test")
	}

	cases := []struct {
		name     string
		src      []byte
		supplied bool
		dnp      map[string]string // ref_des -> dnp attribute wanted on the part and its section
	}{
		{"all populated", src, true, map[string]string{"R1": "", "R2": ""}},
		{"R2 not populated", flipped, true, map[string]string{"R1": "", "R2": "yes"}},
		{"no BOM", noBom, false, map[string]string{"R1": "", "R2": ""}},
	}
	for _, tc := range cases {
		d, err := Read(bytes.NewReader(tc.src), "board.xml")
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := slices.Contains(d.GetInputDiagnostics().GetSupplied(), "dnp"); got != tc.supplied {
			t.Errorf("%s: supplies dnp = %v, want %v (supplied %v)", tc.name, got, tc.supplied, d.GetInputDiagnostics().GetSupplied())
		}
		seen := 0
		for _, c := range d.GetComponents() {
			want, ok := tc.dnp[c.GetRefDes()]
			if !ok {
				continue
			}
			seen++
			if got := c.GetAttributes()["dnp"]; got != want {
				t.Errorf("%s: %s dnp = %q, want %q", tc.name, c.GetRefDes(), got, want)
			}
			for _, s := range c.GetSections() {
				if got := s.GetAttributes()["dnp"]; got != want {
					t.Errorf("%s: %s section dnp = %q, want %q", tc.name, c.GetRefDes(), got, want)
				}
			}
		}
		if seen != len(tc.dnp) {
			t.Errorf("%s: found %d of %d parts", tc.name, seen, len(tc.dnp))
		}
	}
}
