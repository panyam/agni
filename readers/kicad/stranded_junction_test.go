package kicad

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

// strandedSch places U1 from a library the read cannot find. Its pin sat on a junction where two
// wires of SIG meet, so the lost pin leaves the dot joining two wire ends. FAR has the same stranded
// dot well away from U1, and an unresolved symbol nowhere near it, so it is drawing noise.
const strandedSch = `(kicad_sch (version 20231120) (generator "eeschema")
  (lib_symbols)
  (symbol (lib_id "Lost:PART") (at 50.8 50.8 0) (unit 1)
    (property "Reference" "U1" (at 45.72 41.91 0) (effects (font (size 1.27 1.27))))
    (property "Value" "PART" (at 45.72 44.45 0) (effects (font (size 1.27 1.27))))
    (pin "1" (uuid 11111111-1111-1111-1111-111111111111))
  )
  (junction (at 40.64 53.34) (diameter 0) (color 0 0 0 0))
  (wire (pts (xy 33.02 53.34) (xy 40.64 53.34)))
  (wire (pts (xy 40.64 53.34) (xy 40.64 60.96)))
  (label "SIG" (at 33.02 53.34 0) (effects (font (size 1.27 1.27))))
  (label "SIG" (at 40.64 60.96 0) (effects (font (size 1.27 1.27))))
  (junction (at 152.4 152.4) (diameter 0) (color 0 0 0 0))
  (wire (pts (xy 144.78 152.4) (xy 152.4 152.4)))
  (wire (pts (xy 152.4 152.4) (xy 152.4 160.02)))
  (label "FAR" (at 144.78 152.4 0) (effects (font (size 1.27 1.27))))
  (label "FAR" (at 152.4 160.02 0) (effects (font (size 1.27 1.27))))
)`

// TestALostPinOnAJunctionJoinsNetsMissingPins holds the reader to naming a net whose only trace of a
// lost pin is a junction dot left joining two wire ends inside the lost placement's box (agni issue
// 1978). The same dot far from any lost placement names nothing.
func TestALostPinOnAJunctionJoinsNetsMissingPins(t *testing.T) {
	notFound := func(string) ([]byte, error) { return nil, os.ErrNotExist }
	d, err := ReadSchematicWithSymbols(bytes.NewReader([]byte(strandedSch)), "stranded.kicad_sch", notFound)
	if err != nil {
		t.Fatal(err)
	}
	if n := len(d.GetInputDiagnostics().GetUnresolvedSymbols()); n != 1 {
		t.Fatalf("%d unresolved symbols, want 1 (Lost:PART)", n)
	}
	got := d.GetInputDiagnostics().GetNetsMissingPins()
	if !slices.Contains(got, "/SIG") {
		t.Errorf("nets_missing_pins = %v, want /SIG, whose junction U1's lost pin sat on", got)
	}
	if slices.Contains(got, "/FAR") {
		t.Errorf("nets_missing_pins = %v, want no /FAR, whose stray dot is far from any lost placement", got)
	}
}
