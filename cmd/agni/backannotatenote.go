package main

import (
	rpt "github.com/panyam/agni/core/report"
	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
)

// backAnnotatedNote is the stderr line for a schematic whose back-annotation renamed parts, in
// rpt.BackAnnotatedNote's wording, which the viewer's strip shares (agni issue 1230). The line is
// empty when nothing was renamed.
func backAnnotatedNote(file string, g *geom.SchematicGeometry) string {
	note := rpt.BackAnnotatedNote(file, g.GetBackAnnotated())
	if note == "" {
		return ""
	}
	return "note: " + note + "\n"
}
