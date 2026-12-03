// Package boardlayer names a board's copper layers in the contract's KiCad-style vocabulary, so every
// board reader renames its source's layers the same way and the renderer and board rules read every
// format alike.
package boardlayer

import (
	"strconv"
	"strings"
)

// CopperName names copper layer i of n, top to bottom: the first is F.Cu, the last B.Cu, and the
// inner ones In1.Cu upward. A one-layer board's only layer is F.Cu.
func CopperName(i, n int) string {
	switch {
	case i == 0:
		return "F.Cu"
	case i == n-1:
		return "B.Cu"
	}
	return "In" + strconv.Itoa(i) + ".Cu"
}

// The documentation kinds a board's drawing layers can take besides silkscreen, fab and courtyard
// (agni issue 2079). An assembly drawing, a drill drawing with its legend, and any other document
// layer, such as dimensions, notes or a drawing sheet, each take one. A viewer opens a board with
// these rows hidden.
const (
	KindAssembly     = "assembly"
	KindDrillDrawing = "drill-drawing"
	KindDocument     = "document"
)

// docSuffixes ends a documentation layer's name, one per kind, the way .Fab ends a fab layer's.
var docSuffixes = []struct{ suffix, kind string }{
	{".Assy", KindAssembly},
	{".DrillDwg", KindDrillDrawing},
	{".Doc", KindDocument},
}

// DocName names a documentation layer of kind in the contract's vocabulary. The name keeps the
// source's own layer name, so two assembly layers stay two rows. A front layer starts F. and a back
// one B., as F.Fab does, and a layer of neither side has no prefix. The kind's suffix ends the name:
// .Assy, .DrillDwg or .Doc. So "ASSY_TOP" on the front is "F.ASSY_TOP.Assy". A kind DocName does not
// know names the layer a document.
func DocName(kind, side, source string) string {
	suffix := ".Doc"
	for _, d := range docSuffixes {
		if d.kind == kind {
			suffix = d.suffix
		}
	}
	prefix := ""
	switch side {
	case "front":
		prefix = "F."
	case "back":
		prefix = "B."
	}
	return prefix + source + suffix
}

// DocKind is the documentation kind a layer name carries, from its suffix, or "" for a layer that is
// no documentation layer.
func DocKind(layer string) string {
	for _, d := range docSuffixes {
		if strings.HasSuffix(layer, d.suffix) {
			return d.kind
		}
	}
	return ""
}

// IsDocKind reports whether kind is one of the documentation kinds.
func IsDocKind(kind string) bool {
	return kind == KindAssembly || kind == KindDrillDrawing || kind == KindDocument
}

// DocKindOf guesses the kind of a documentation layer from the name its source gives it. A format
// whose file types a layer no closer than "document" calls this. A name with ASSY or ASSEMBLY in it
// is an assembly drawing. A name with DRILL or NCLEGEND in it is a drill drawing, as Allegro names
// its drill legends NCLEGEND-1-6. Any other name is a document.
func DocKindOf(source string) string {
	up := strings.ToUpper(source)
	switch {
	case strings.Contains(up, "ASSY") || strings.Contains(up, "ASSEMBLY"):
		return KindAssembly
	case strings.Contains(up, "DRILL") || strings.Contains(up, "NCLEGEND"):
		return KindDrillDrawing
	}
	return KindDocument
}

// DocSide reads a documentation layer's side off its source name. The side is "front" when a word of
// the name is TOP or FRONT, "back" when one is BOT, BOTTOM or BACK, and "" otherwise. Words split at anything
// but a letter or a digit, so ASSY_TOP is front and DESKTOP is neither.
func DocSide(source string) string {
	words := strings.FieldsFunc(strings.ToUpper(source), func(r rune) bool {
		return (r < 'A' || r > 'Z') && (r < '0' || r > '9')
	})
	for _, w := range words {
		switch w {
		case "TOP", "FRONT":
			return "front"
		case "BOT", "BOTTOM", "BACK":
			return "back"
		}
	}
	return ""
}
