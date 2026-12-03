package odb

import (
	"math"
	"regexp"
	"strconv"
	"strings"

	geom "github.com/panyam/agni/gen/go/agni/v1/geom"
	"github.com/panyam/agni/internal/geomath"
)

// symbolShape holds what a pad or line symbol says about the copper it draws. That is its bounding
// size in nanometres and the pad-shape word the geom contract uses. The words are KiCad's, so the
// renderer and the board rules read every producer alike.
type symbolShape struct {
	w, h  int64
	shape string
	// chamfer is a chamfered rectangle's cut, in the symbol's own frame before the feature turns it
	// (agni 2095). It is nil for every other symbol.
	chamfer *geom.Chamfer
}

var symbolPattern = regexp.MustCompile(`^([a-z_]+?)([0-9.]+)(?:x([0-9.]+))?(?:x([0-9.]+))?(?:x(r|c)([0-9.]+))?(?:x([0-9]+))?`)

// odbCorners names the spec's corner digits. It numbers them counter-clockwise from the top right.
var odbCorners = map[rune]string{'1': "top_right", '2': "top_left", '3': "bottom_left", '4': "bottom_right"}

// chamferOf reads a chamfered rectangle's cut of size c on a w by h symbol, and its corner digits.
// An empty digit list cuts all four corners.
func chamferOf(w, h, c float64, digits string) *geom.Chamfer {
	if c <= 0 || w <= 0 || h <= 0 {
		return nil
	}
	set := map[string]bool{}
	for _, d := range digits {
		set[odbCorners[d]] = true
	}
	if digits == "" {
		for _, n := range geomath.ChamferCorners {
			set[n] = true
		}
	}
	ch := &geom.Chamfer{Ratio: c / math.Min(w, h), Corners: geomath.SortChamferCorners(set)}
	if len(ch.Corners) == 0 {
		return nil
	}
	return ch
}

// parseSymbol reads one of the spec's standard symbol names (`r250`, `rect600x700xr150`,
// `oval1000x500`, ...). A job defines a user-defined symbol under symbols/. Such a symbol has no
// size here and keeps its name as the shape word.
func parseSymbol(ref symbolRef) symbolShape {
	name := strings.ToLower(ref.name)
	m := symbolPattern.FindStringSubmatch(name)
	if m == nil {
		return symbolShape{shape: ref.name}
	}
	dim := func(s string) int64 {
		if s == "" {
			return 0
		}
		v, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return 0
		}
		return int64(math.Round(v * ref.nm))
	}
	a, b := dim(m[2]), dim(m[3])
	if b == 0 {
		b = a
	}
	switch m[1] {
	case "r":
		return symbolShape{w: a, h: a, shape: "circle"}
	case "s":
		return symbolShape{w: a, h: a, shape: "rect"}
	case "rect":
		switch {
		case m[5] == "r" || strings.Contains(name, "xr"):
			return symbolShape{w: a, h: b, shape: "roundrect"}
		case m[5] == "c" || strings.Contains(name, "xc"):
			fw, _ := strconv.ParseFloat(m[2], 64)
			fh, err := strconv.ParseFloat(m[3], 64)
			if err != nil {
				fh = fw
			}
			fc, _ := strconv.ParseFloat(m[6], 64)
			return symbolShape{w: a, h: b, shape: "chamfered_rect", chamfer: chamferOf(fw, fh, fc, m[7])}
		}
		return symbolShape{w: a, h: b, shape: "rect"}
	case "oval", "oval_h", "el":
		return symbolShape{w: a, h: b, shape: "oval"}
	case "di":
		return symbolShape{w: a, h: b, shape: "diamond"}
	case "oct", "hex_l", "hex_s", "tri":
		return symbolShape{w: a, h: b, shape: "custom"}
	case "donut_r", "donut_s", "donut_rc", "donut_o", "thr", "ths", "s_ths", "s_tho", "sr_ths", "rc_ths", "rc_tho":
		return symbolShape{w: a, h: a, shape: "circle"}
	}
	return symbolShape{shape: ref.name}
}

// mirrored is the symbol as a feature that mirrors it draws it, with its cut corners swapped left
// and right.
func (s symbolShape) mirrored(mirror bool) symbolShape {
	if mirror {
		s.chamfer = geomath.MirrorChamfer(s.chamfer)
	}
	return s
}

// hole returns a drill symbol's diameter. For a slot it returns the narrow width, the size of the bit
// that cuts it.
func (s symbolShape) hole() int64 {
	if s.w > 0 && s.h > 0 && s.h < s.w {
		return s.h
	}
	return s.w
}

// drill reads a drill hit's symbol, turned rot degrees clockwise as the file writes it, into a hole
// (agni 2068). An oval symbol with unequal sides is a slot: its diameter is the narrow width, and its
// DrillSlot holds the long side and the angle of its axis on the board, counter-clockwise. Any other
// symbol is a round hole and returns no slot. A mirrored hit (orient 9) turns its symbol clockwise
// and then mirrors it in x, which leaves the axis at axis + rot, as a mirrored pad's angle is +rot
// (agni 2105).
func (s symbolShape) drill(rot float64, mirror bool) (int64, *geom.DrillSlot) {
	if s.shape != "oval" || s.w <= 0 || s.h <= 0 || s.w == s.h {
		return s.hole(), nil
	}
	axis, long := 0.0, s.w
	if s.h > s.w {
		axis, long = 90, s.h
	}
	if mirror {
		return s.hole(), &geom.DrillSlot{Length: long, RotationDeg: normDeg(axis + rot)}
	}
	return s.hole(), &geom.DrillSlot{Length: long, RotationDeg: normDeg(axis - rot)}
}

// width returns a line symbol's stroke width, which is a round or square symbol's size.
func (s symbolShape) width() int64 {
	if s.w > s.h {
		return s.w
	}
	return s.h
}
