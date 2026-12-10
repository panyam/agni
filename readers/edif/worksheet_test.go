package edif

import (
	"strings"
	"testing"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// A schematic OrCAD Capture wrote draws OrCAD's frame, and one from any other tool KiCad's default
// (agni issue 1389). Capture's cap2edif names itself in the status's program, author or data
// origin, as Clay R6's export does.
func TestAnEDIFDrawsItsWritersFrame(t *testing.T) {
	bothReads(t, func(t *testing.T, readSchematic schematicRead) {
		doc := func(status string) string {
			return `(edif d (edifVersion 2 0 0) (edifLevel 0) (keywordMap (keywordLevel 0))
	  (status (written (timeStamp 2016 2 9 7 34 44) ` + status + `))
	  (design d (cellRef c (libraryRef l))))`
		}
		for _, c := range []struct {
			name, status string
			want         geom.WorksheetStyle
		}{
			{"cap2edif", `(program "cap2edif" (version "SPB 16.60")) (author "Capture") (dataOrigin "OrCAD Capture" (version "SPB 16.60"))`, geom.WorksheetStyle_WORKSHEET_STYLE_ORCAD},
			{"data origin alone", `(program "writer") (dataOrigin "OrCAD Capture")`, geom.WorksheetStyle_WORKSHEET_STYLE_ORCAD},
			{"Altium", `(program "Altium Designer - EDIF For PCB")`, geom.WorksheetStyle_WORKSHEET_STYLE_UNSPECIFIED},
			{"no writer", `(author "someone")`, geom.WorksheetStyle_WORKSHEET_STYLE_UNSPECIFIED},
		} {
			g, err := readSchematic(strings.NewReader(doc(c.status)), "x.edn")
			if err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			if got := g.GetWorksheet(); got != c.want {
				t.Errorf("%s: frame %v, want %v", c.name, got, c.want)
			}
		}
	})
}
