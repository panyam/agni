package derive

import (
	"strings"
	"testing"

	derivepb "github.com/panyam/agni/datasheet/gen/go/agni/v1/derive"
)

func gapsOfKind(m *derivepb.RunManifest, kind string) []*derivepb.Gap {
	var out []*derivepb.Gap
	for _, g := range m.GetGaps() {
		if g.GetKind() == kind {
			out = append(out, g)
		}
	}
	return out
}

// Imagine derive leaves a document's title empty and records nothing. A reader cannot tell that
// refusal from a success. The gap records the refusal, so an empty field is acceptable rather than
// just lost information.
func TestUnidentifiedDocumentIsGappedWithItsEvidence(t *testing.T) {
	d := loadDocFixture(t, "bss138-raw-docir.textproto")
	recipes, patches := loadArtifacts(t)

	spec, manifest, err := Run(d, recipes, patches, Identity{MPN: "BSS138", Manufacturer: "onsemi"})
	if err != nil {
		t.Fatal(err)
	}
	if spec.GetDocs()[0].GetTitle() != "" {
		t.Errorf("derive asserted a document identity it cannot read: %q", spec.GetDocs()[0].GetTitle())
	}

	gaps := gapsOfKind(manifest, "unidentified-document")
	if len(gaps) != 1 {
		t.Fatalf("want exactly one unidentified-document gap, got %d", len(gaps))
	}
	detail := gaps[0].GetDetail()
	// The prose matters because a reader decides from what the cover page says, without reopening it.
	if !strings.Contains(detail, "Opening prose:") {
		t.Errorf("gap carries no evidence to decide from: %q", detail)
	}
	// The gap names the doc-IR title as the part, so the next reader does not make the assignment
	// again.
	if !strings.Contains(detail, "BSS138") {
		t.Errorf("gap should name the doc-IR's own title as the part rather than the document: %q", detail)
	}
}

// The evidence has to be real page-one prose, not a placeholder, or the gap is a flag with extra
// words. This is the positive control on identityEvidence. A document whose first page carries text
// must produce some of it.
func TestIdentityEvidenceCarriesRealPageOneText(t *testing.T) {
	d := loadDocFixture(t, "bss138-raw-docir.textproto")

	var want string
	for _, pg := range d.GetPages() {
		if pg.GetNumber() != 1 {
			continue
		}
		for _, tb := range pg.GetTextBlocks() {
			if strings.TrimSpace(tb.GetText()) != "" {
				want = strings.TrimSpace(tb.GetText())
				break
			}
		}
		break
	}
	if want == "" {
		t.Skip("fixture has no page-one text, so this control proves nothing")
	}
	if got := identityEvidence(d); !strings.Contains(got, want) {
		t.Errorf("evidence %q does not contain the document's first text block %q", got, want)
	}
}

// A document the corpus listing identifies is cited by its literature number and revision, and the
// run records no unidentified-document gap (agni issue 290).
func TestAListedDocumentIsCitedByItsRevision(t *testing.T) {
	d := loadDocFixture(t, "bss138-raw-docir.textproto")
	recipes, patches := loadArtifacts(t)
	spec, manifest, err := Run(d, recipes, patches, Identity{MPN: "BSS138", Manufacturer: "onsemi", Title: "BSS138/D, revised August 2021: N-Channel Logic Level Enhancement Mode FET"})
	if err != nil {
		t.Fatal(err)
	}
	if got := spec.GetDocs()[0].GetTitle(); got != "BSS138/D, revised August 2021: N-Channel Logic Level Enhancement Mode FET" {
		t.Errorf("SourceDoc.title = %q, want the listing's number and revision", got)
	}
	if gaps := gapsOfKind(manifest, "unidentified-document"); len(gaps) != 0 {
		t.Errorf("a listed document still gapped as unidentified: %v", gaps)
	}
}
