package report

import (
	"fmt"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// backAnnotatedShown is how many relabelled placements BackAnnotatedNote names before counting the
// rest.
const backAnnotatedShown = 5

// BackAnnotatedNote is the sentence for a schematic whose back-annotation renamed parts, naming
// subject as the thing that back-annotates (agni issues 1230, 154). The page draws those parts under
// another designator, and every read names a part by the back-annotated one, so a reader comparing
// the drawing with an answer needs to know which labels were replaced. It is "" when nothing was
// renamed. The CLI's stderr note and the viewer's strip both use it, so they say it in one wording.
func BackAnnotatedNote(subject string, ba []*geom.BackAnnotatedPlacement) string {
	if len(ba) == 0 {
		return ""
	}
	var named []string
	for _, p := range ba[:min(len(ba), backAnnotatedShown)] {
		if p.GetDrawnRefDes() == "" {
			named = append(named, p.GetRefDes()+" has no designator drawn")
		} else {
			named = append(named, p.GetDrawnRefDes()+" is "+p.GetRefDes())
		}
	}
	if more := len(ba) - len(named); more > 0 {
		named = append(named, fmt.Sprintf("%d more", more))
	}
	return fmt.Sprintf("%s back-annotates %d placement(s) under a designator its page does not draw, and they are read by the back-annotated one (%s).",
		subject, len(ba), strings.Join(named, ", "))
}
