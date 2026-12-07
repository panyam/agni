package geomath

import "math"

// CapHeightEm is a capital letter's height as a fraction of the em in agni's drawing fonts, Arial
// and its stand-ins (Arial's capitals are 1467 of 2048 units). A geom text height is the glyph
// height, as KiCad states it, so a renderer draws the em at height / CapHeightEm. A reader whose
// source states an em, such as a point size or a Windows font height, multiplies by it
// (agni issues 1366 and 1389).
const CapHeightEm = 0.716

// GlyphOfEm is the glyph height of text whose em is em, for a reader whose source states an em.
func GlyphOfEm(em float64) int64 {
	return int64(math.Round(em * CapHeightEm))
}

// EmOfGlyph is the em that draws a glyph h tall, for a renderer.
func EmOfGlyph(h int64) int64 {
	return int64(math.Round(float64(h) / CapHeightEm))
}
