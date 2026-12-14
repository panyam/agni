package classify

import (
	"fmt"
	"strconv"

	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// Reading names how a rule reads one value from several claims about a key (agni 2418). A rule
// states its reading, so the reading shows in the rule and in its findings.
type Reading string

const (
	// ReadEffective takes the first claim present, derived from a datasheet, then declared, then
	// from the name. It suits identity keys such as domain and role, and a nominal value.
	ReadEffective Reading = "effective"
	// ReadMax takes the highest value across every claim and its range. Absolute-maximum and
	// derating rules read it.
	ReadMax Reading = "max"
	// ReadMin takes the lowest. Brown-out and minimum-supply rules read it.
	ReadMin Reading = "min"
)

// Readings lists the readings in the order a relation lists them.
var Readings = []Reading{ReadEffective, ReadMax, ReadMin}

// Read is the value a reading gives and the claim it came from.
type Read struct {
	// Value is the number the reading gives, for a numeric key. For ReadMax and ReadMin it is the
	// end of the claim's range, so it can differ from the claim's own point.
	Value float64
	// Text is the value as text: the claim's value for ReadEffective, and Value written out
	// otherwise.
	Text string
	// Claim is the claim the reading used.
	Claim *ir.Property
}

// Counts reports whether a claim counts: no override beat it and it is in no unresolved overlap.
func Counts(p *ir.Property) bool {
	return p.GetOverriddenBy() == "" && p.GetConflictsWith() == ""
}

// ClaimRange is a numeric claim's range, its min and max, or its point at both ends when it states
// no range. ok is false for a claim that is not a number.
func ClaimRange(p *ir.Property) (lo, hi float64, ok bool) {
	if p.Num == nil && p.Min == nil && p.Max == nil {
		return 0, 0, false
	}
	lo, hi = p.GetNum(), p.GetNum()
	if p.Min != nil {
		lo = p.GetMin()
	}
	if p.Max != nil {
		hi = p.GetMax()
	}
	if p.Num == nil && p.Min == nil {
		lo = hi
	}
	if p.Num == nil && p.Max == nil {
		hi = lo
	}
	return lo, hi, true
}

// RangeText writes a range as "2.94 to 3.06 V", or a point as "1.8 V". Volts are the only numeric
// key with a unit today (agni 2413 brings typed keys).
func RangeText(lo, hi *float64) string {
	switch {
	case lo == nil && hi == nil:
		return "no value"
	case lo == nil:
		return num(*hi) + " V"
	case hi == nil || *lo == *hi:
		return num(*lo) + " V"
	}
	return num(*lo) + " to " + num(*hi) + " V"
}

func num(f float64) string { return strconv.FormatFloat(f, 'g', -1, 64) }

// kindRank orders claim kinds for ReadEffective: derived from a datasheet, then declared, then the
// name.
func kindRank(k ir.PropertySourceKind) int {
	switch k {
	case ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET:
		return 0
	case ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED:
		return 1
	}
	return 2
}

// ReadProperty reads one key from a list of claims, counting only those that count. ok is false
// when no claim counts, and for ReadMax or ReadMin when no counting claim is a number.
func ReadProperty(props []*ir.Property, key string, how Reading) (Read, bool) {
	var best *ir.Property
	var bestV float64
	for _, p := range props {
		if p.GetKey() != key || !Counts(p) {
			continue
		}
		switch how {
		case ReadEffective:
			if best == nil || kindRank(p.GetSource().GetKind()) < kindRank(best.GetSource().GetKind()) {
				best = p
			}
		case ReadMax, ReadMin:
			lo, hi, ok := readingRange(p)
			if !ok {
				continue
			}
			v := hi
			if how == ReadMin {
				v = lo
			}
			if best == nil || (how == ReadMax && v > bestV) || (how == ReadMin && v < bestV) {
				best, bestV = p, v
			}
		}
	}
	if best == nil {
		return Read{}, false
	}
	if how == ReadEffective {
		return Read{Value: best.GetNum(), Text: best.GetValue(), Claim: best}, true
	}
	return Read{Value: bestV, Text: num(bestV), Claim: best}, true
}

// readingRange is the range a max or min reading takes from a claim. A name's claim gives its point:
// its range is the key's tolerance, a default guess rather than a measured band, so a rule reading
// volts.max, such as supply-exceeds-abs-max, judges the voltage the name states. Agreement compares
// the whole range (agni 2413).
func readingRange(p *ir.Property) (lo, hi float64, ok bool) {
	if ClaimKind(p) == ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME && p.Num != nil {
		return p.GetNum(), p.GetNum(), true
	}
	return ClaimRange(p)
}

// DescribeReading is DescribeClaim for a claim a max or min reading took: a name's claim says its
// point, as the reading used it, and any other claim says its range.
func DescribeReading(p *ir.Property) string {
	if ClaimKind(p) == ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME && p.Num != nil {
		return fmt.Sprintf("the name says %s V (%s)", num(p.GetNum()), p.GetSource().GetProducer())
	}
	return DescribeClaim(p)
}

// DescribeClaim says where a claim came from, for a finding: "the name says 1.8 V
// (assign:rail-volts)" or "the datasheet says 2.94 to 3.06 V (datasheet:SYN-LDO-3V0)". A
// datasheet claim adds its rule, which names the part, the pin and the page.
func DescribeClaim(p *ir.Property) string {
	value := p.GetValue()
	if lo, hi, ok := ClaimRange(p); ok {
		value = RangeText(&lo, &hi)
	}
	src := p.GetSource()
	switch src.GetKind() {
	case ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET:
		return fmt.Sprintf("the datasheet says %s (%s: %s)", value, src.GetProducer(), src.GetRule())
	case ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED:
		return fmt.Sprintf("the design declares %s (%s)", value, src.GetProducer())
	}
	return fmt.Sprintf("the name says %s (%s)", value, src.GetProducer())
}

// NetClaims is a net's claims: its stamped properties, or its name's claims as properties for a net
// built without the ingestion pass.
func (v *RoleVocab) NetClaims(n *ir.Net) []*ir.Property {
	if ps := n.GetProperties(); len(ps) > 0 {
		return ps
	}
	var out []*ir.Property
	for _, c := range v.NetNameClaims(n.GetName()) {
		out = append(out, claimProperty(c, &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME}))
	}
	return out
}
