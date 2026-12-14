package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/panyam/agni/gen/go/agni/v1/webapi"
)

// --makers notes each pair and offers a manufacturer entry for each pair whose datasheets name one
// maker. With two, which one the design meant is a person's call, so it offers none (agni issue 2551).
func TestLexiconMakersNotesEachPairAndOffersTheEntry(t *testing.T) {
	var b bytes.Buffer
	writeMakerMisses(&b, []*webapi.MakerMiss{
		{Mpn: "AC1234-X", PartMaker: "Acme Semi", DatasheetMakers: []string{"Acme Semiconductor"}, RefDes: []string{"U2", "U10"}},
		{Mpn: "AC77", PartMaker: "Acme Semi", DatasheetMakers: []string{"Acme Semiconductor"}, RefDes: []string{"U5"}},
		{Mpn: "2N7002", PartMaker: "Nxp", DatasheetMakers: []string{"Diodes Incorporated", "onsemi"}, RefDes: []string{"Q1"}},
	})
	out := b.String()
	if n := strings.Count(out, "note: "); n != 3 {
		t.Errorf("%d notes in\n%s\nwant one per pair, 3", n, out)
	}
	for _, want := range []string{
		`note: 2 part(s) (U2, U10) name maker "Acme Semi" for AC1234-X; the datasheets have it only from Acme Semiconductor`,
		`    "Acme Semiconductor": { keys: ["Acme Semi"] }`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("--makers printed\n%s\nwant a line %q", out, want)
		}
	}
	if strings.Count(out, `"Acme Semi"]`) != 1 || strings.Contains(out, `"onsemi":`) || strings.Contains(out, `"Diodes Incorporated":`) {
		t.Errorf("--makers printed\n%s\nwant one entry for Acme Semiconductor and none for the 2N7002's two makers", out)
	}

	b.Reset()
	writeMakerMisses(&b, nil)
	if strings.Contains(b.String(), "note:") || strings.Contains(b.String(), "lexicon:") {
		t.Errorf("with no misses --makers printed\n%s\nwant no note and no entry", b.String())
	}
}
