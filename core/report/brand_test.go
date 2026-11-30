package report

import (
	"bytes"
	"strings"
	"testing"
)

// A report rendered for a deployment names its server in place of agni, and one rendered for no one
// is agni's own (agni issue 1986).
func TestTheReportNamesTheProductThatRanIt(t *testing.T) {
	for _, tc := range []struct{ product, want string }{{"Acme EDA", "Acme EDA check — d.kicad_sch"}, {"", "agni check — d.kicad_sch"}} {
		var b bytes.Buffer
		if err := HTML(&b, Report{Product: tc.product, Design: "d.kicad_sch"}); err != nil {
			t.Fatal(err)
		}
		if page := b.String(); !strings.Contains(page, "<title>"+tc.want+"</title>") || !strings.Contains(page, "<h1>"+tc.want+"</h1>") {
			t.Errorf("product %q: the page lacks %q in its title and heading", tc.product, tc.want)
		}
	}
}
