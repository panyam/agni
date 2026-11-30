package param

import (
	"math"

	"google.golang.org/protobuf/proto"

	parampb "github.com/panyam/agni/gen/go/agni/v1/param"
)

// Unit conversion for seeded datasheet parameters (agni issue 148).
//
// A PartSpec stores every row AS PRINTED, so a fixture can be checked against its datasheet page by
// eye, while the design side's ir.Quantity is normalized to its SI base unit. An extractor reads
// through InBaseUnit and gets a converted copy, so nothing that displays a parameter sees a rewritten
// number and nothing that COMPARES one sees a prefixed unit. An extractor that gates on the printed
// unit string instead drops every prefixed row, and its rule passes over an empty list.
//
// THE SCALE LIVES HERE AND NOWHERE ELSE. No rule contains a number.
//
// This table is not core/classify's. That one parses value text by IEC 60062's RKM code. The RKM
// code reads M as MEGA and ignores case, so it would invert three orders of magnitude on a printed
// unit symbol.
// TestUnitVocabulariesAgree in core/check holds the two base-unit vocabularies to each other. See
// docsite/content/architecture/datasheet-layer.md#comparison-semantics.

// UnitOhm is the canonical ohm symbol, GREEK CAPITAL LETTER OMEGA (U+03A9), and a converted
// parameter uses it. ir.Quantity documents the same symbol as canonical, so a rule comparing a
// design-side resistance against a datasheet-side one compares two identical strings. Declared here
// rather than imported from core/classify because the datasheet tier imports nothing from core (C17).
const UnitOhm = "Ω" // Ω

// ohmSign is the deprecated OHM SIGN codepoint (U+2126), visually identical to U+03A9. Unicode
// normalizes it away, but a transcribed spec holds the raw bytes and nothing here normalizes first.
const ohmSign = "Ω" // Ω (deprecated codepoint)

// prefixableUnits maps each spelling that a datasheet may print for a base unit to its canonical
// symbol. An SI multiplier may be attached to these units, so the flat lookup is their cross product
// with siPrefixes.
//
// ir.Quantity names five bases (Ω F H A V), and a shipped extractor reads those today. W, s and Hz
// are here so the first timing or power row converts rather than being dropped.
var prefixableUnits = map[string]string{
	"V":     "V",
	"A":     "A",
	"F":     "F",
	"H":     "H",
	"W":     "W",
	"s":     "s",
	"Hz":    "Hz",
	UnitOhm: UnitOhm, ohmSign: UnitOhm,
	"Ohm": UnitOhm, "ohm": UnitOhm, "Ohms": UnitOhm, "ohms": UnitOhm,
}

// unprefixedUnits are the units that carry NO multiplier, so no prefixed form of them is recognized.
// Temperature matters most. A datasheet states a junction limit in degrees Celsius and never in
// millidegrees, so admitting "mC" would only ever match a typo and scale it by a thousand.
var unprefixedUnits = map[string]string{
	"C": "C", "°C": "C", "degC": "C", "℃": "C", // °C, ℃ (DEGREE CELSIUS, U+2103)
}

// bitUnits are the spellings of an information size, which reduces to bits. They take the SI
// multipliers kilo and up, and kilo also as uppercase K, the JEDEC spelling a memory datasheet prints.
// K is kelvin elsewhere, but no temperature is written "Kb". A sub-bit size means nothing, so milli and
// below are refused.
//
// THE SI MULTIPLIER IS DECIMAL. A flash part sold as "128 Mb" holds 2^27 bits, but it reduces to 1.28e8
// here, the SI reading. A threshold written from the same printed number compares equal. Only an IEC
// binary prefix (Ki, Mi, Gi, Ti) scales by a power of two.
var bitUnits = []string{"b", "bit", "bits"}

// byteUnits are the spellings of a byte, eight bits (agni issue 1960). They take the same multipliers
// as bitUnits.
var byteUnits = []string{"B", "byte", "bytes"}

// bitPrefixes are the decimal multipliers bitUnits and byteUnits accept.
var bitPrefixes = map[string]int{"k": 3, "K": 3, "M": 6, "G": 9, "T": 12}

// binaryPrefixes are the IEC 80000-13 multipliers, each a power of 1024 (agni issue 1960).
var binaryPrefixes = map[string]float64{"Ki": 1 << 10, "Mi": 1 << 20, "Gi": 1 << 30, "Ti": 1 << 40}

// ratioUnits are dimensionless ratios. They reduce to a bare number with no base unit, the way a count
// has none, so 50 ppm compares as 5e-05.
var ratioUnits = map[string]int{"ppm": -6, "%": -2}

// siPrefixes maps a multiplier symbol to its power of ten.
//
// CASE IS NORMATIVE AND THERE IS NO FALLBACK. SI writes milli lowercase and mega uppercase, so mΩ and
// MΩ differ by nine orders of magnitude. A case-insensitive lookup or a retry in the other case would
// guess, and a wrong guess yields a confidently wrong number rather than a skip. The lookup refuses
// any spelling that the table does not hold.
//
// Designs and datasheets write micro with two codepoints, MICRO SIGN (U+00B5) and GREEK SMALL LETTER
// MU (U+03BC), and the table holds both. There is no ASCII "u", since a datasheet does not print one.
//
// Kilo is lowercase k only. Uppercase K is kelvin, and a table that accepted it as kilo would read a
// temperature row as a thousand of something.
var siPrefixes = map[string]int{
	"p": -12,
	"n": -9,
	"µ": -6, "μ": -6, // µ, μ
	"m": -3,
	"k": 3,
	"M": 6,
	"G": 9,
	"T": 12,
}

// unitScales is the flat spelling -> (base, exponent) lookup, built once from the tables above.
// Flattening at init rather than parsing a prefix at call time keeps the vocabulary CLOSED. Every
// string that this package accepts is a key, and a test can enumerate the keys. No unforeseen
// spelling resolves by accident.
var unitScales = func() map[string]unitScale {
	out := make(map[string]unitScale, len(prefixableUnits)*(len(siPrefixes)+1)+len(unprefixedUnits)+
		(len(bitUnits)+len(byteUnits))*(len(bitPrefixes)+len(binaryPrefixes)+1)+len(ratioUnits))
	for spelling, base := range prefixableUnits {
		out[spelling] = unitScale{base, Scale{}}
		for prefix, exp := range siPrefixes {
			out[prefix+spelling] = unitScale{base, Scale{Exp: exp}}
		}
	}
	for spelling, base := range unprefixedUnits {
		out[spelling] = unitScale{base, Scale{}}
	}
	for bits, spellings := range map[float64][]string{1: bitUnits, 8: byteUnits} {
		for _, spelling := range spellings {
			out[spelling] = unitScale{"bit", Scale{Mul: bits}}
			for prefix, exp := range bitPrefixes {
				out[prefix+spelling] = unitScale{"bit", Scale{Exp: exp, Mul: bits}}
			}
			for prefix, mul := range binaryPrefixes {
				out[prefix+spelling] = unitScale{"bit", Scale{Mul: bits * mul}}
			}
		}
	}
	for spelling, exp := range ratioUnits {
		out[spelling] = unitScale{"", Scale{Exp: exp}}
	}
	return out
}()

// unitScale is a printed unit's canonical base symbol and the scale between them.
type unitScale struct {
	base string
	Scale
}

// Scale is the factor from a printed unit to its base unit, a power of ten times an exact multiplier.
// A byte is eight bits and a binary prefix is a power of two, and no power of ten states either, so
// those spellings carry Mul (agni issue 1960). A zero Mul means one, so the zero Scale is the
// identity.
type Scale struct {
	Exp int
	Mul float64
}

// Apply converts v from the printed unit to the base unit. It multiplies by Mul first, which is
// exact for a power of two, then scales by ten through scalePow10.
func (s Scale) Apply(v float64) float64 {
	if s.Mul != 0 && s.Mul != 1 {
		v *= s.Mul
	}
	if s.Exp == 0 {
		return v
	}
	return scalePow10(v, s.Exp)
}

// Identity reports whether s leaves a value unchanged.
func (s Scale) Identity() bool { return s.Exp == 0 && (s.Mul == 0 || s.Mul == 1) }

// BaseUnit reports the SI base unit a printed unit symbol reduces to, and the scale from the printed
// unit to that base ("mV" -> "V", 10^-3; "kΩ" -> "Ω", 10^3; "V" -> "V", identity; "KiB" -> "bit",
// 8192).
//
// ok is false for a unit that this layer does not recognize, INCLUDING the empty one.
// check.ComponentValueIn takes the same position on a bare component value. A caller must treat false
// as "not comparable" and skip, never as "assume base".
func BaseUnit(unit string) (base string, scale Scale, ok bool) {
	s, hit := unitScales[unit]
	if !hit {
		return "", Scale{}, false
	}
	return s.base, s.Scale, true
}

// InBaseUnit returns p expressed in the SI base unit of whatever unit it was printed in, so a caller
// may compare its bounds against a number of any other provenance. ok is false when p is nil or its
// unit is not one BaseUnit recognizes, and a caller must then skip the row rather than compare it.
//
// The RETURNED ROW IS ALWAYS IN THE BASE UNIT, so an extractor that filters on the returned Unit
// cannot admit a prefixed row.
//
// p is returned UNCHANGED, same pointer, when it is already in the canonical base spelling. That is
// the common case, so the ordinary path allocates nothing and a resolver storing the returned row
// keeps pointer identity with the spec. Otherwise the result is a deep copy with Unit and every
// present bound rewritten. p itself is never mutated, because the spec is shared across every rule in
// a run and a citation and the params panel must keep showing the printed row.
//
// Conditions are NOT converted. A condition's unit qualifies the row rather than carrying its value,
// and nothing compares against one.
func InBaseUnit(p *parampb.Parameter) (*parampb.Parameter, bool) {
	if p == nil {
		return nil, false
	}
	base, scale, ok := BaseUnit(p.GetUnit())
	if !ok {
		return nil, false
	}
	if scale.Identity() && base == p.GetUnit() {
		return p, true
	}
	q := proto.Clone(p).(*parampb.Parameter)
	q.Unit = base
	if v := q.GetValue(); v != nil {
		v.Min, v.Typ, v.Max = scaleBound(v.Min, scale), scaleBound(v.Typ, scale), scaleBound(v.Max, scale)
	}
	return q, true
}

// scaleBound applies the scale to one optional bound. An absent bound is a real state (a row
// stating only a max), so it is returned absent rather than as a scaled zero.
func scaleBound(v *float64, scale Scale) *float64 {
	if v == nil || scale.Identity() {
		return v
	}
	s := scale.Apply(*v)
	return &s
}

// scalePow10 multiplies v by ten to the exp. On the negative branch it DIVIDES rather than
// multiplying by a negative power, as core/classify's value parser also does. A positive power of ten
// is exact in a double and a negative one is not, so 50 / 1e3 and 50 * 1e-3 give different doubles.
// Dividing makes a row transcribed as 50 mV and the same row as 0.05 V compare EQUAL.
func scalePow10(v float64, exp int) float64 {
	if exp > 0 {
		return v * math.Pow10(exp)
	}
	return v / math.Pow10(-exp)
}

// UnconvertedUnit reports the printed unit of a row that has a number InBaseUnit cannot convert, so
// the number never reaches a comparison (agni issue 1686). bad is false for a row that converts and
// for a row with no bound at all, since that row had no number to lose. The unit may be "", meaning
// the row printed none.
//
// It lives here so that naming the unit to a reviewer does not read a raw Parameter.Unit outside
// this package (C24).
func UnconvertedUnit(p *parampb.Parameter) (unit string, bad bool) {
	v := p.GetValue()
	if v == nil || (v.Min == nil && v.Typ == nil && v.Max == nil) {
		return "", false
	}
	if _, ok := InBaseUnit(p); ok {
		return "", false
	}
	return p.GetUnit(), true
}
