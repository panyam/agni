package param

import (
	"testing"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// A listed datasheet's citation names its literature number and revision before its title, and a
// row naming neither gives none, so the citation says its revision is unrecorded (agni issue 290).
func TestADocumentTitleNamesTheRevision(t *testing.T) {
	for _, c := range []struct {
		row  *parampb.Datasheet
		want string
	}{
		{&parampb.Datasheet{DocNumber: "74589", Revised: "27-Aug-2018", Title: "SiC431 microBUCK"}, "74589, revised 27-Aug-2018: SiC431 microBUCK"},
		{&parampb.Datasheet{Published: "11-Apr-2024", Title: "SPECIFICATION (Reference Sheet) CL05B104KB5NNNC"}, "published 11-Apr-2024: SPECIFICATION (Reference Sheet) CL05B104KB5NNNC"},
		{&parampb.Datasheet{DocNumber: "SNOS412Q"}, "SNOS412Q"},
		{&parampb.Datasheet{Title: "LM1117"}, ""},
		{nil, ""},
	} {
		if got := DocumentTitle(c.row); got != c.want {
			t.Errorf("DocumentTitle(%v) = %q, want %q", c.row, got, c.want)
		}
	}
}
