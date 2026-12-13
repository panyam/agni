package classify

import (
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// Agreement compares the counting claims of different kinds about one key on one entity: the name,
// a declaration and a datasheet (agni 2418, 2420). volts-agreement reports it as a verdict, and
// PropertyService.ExplainEntity returns it beside the claims, so the two cannot differ.
type Agreement struct {
	Key string
	// Claims are the counting claims compared, in the order the entity holds them.
	Claims []*ir.Property
	// Kinds counts the claim kinds among Claims. Two or more make a comparison.
	Kinds int
	// A and B are the first pair of claims of different kinds that disagree, with A stated first.
	// Both are nil when every such pair agrees.
	A, B *ir.Property
}

// Agrees reports whether every pair of claims of different kinds agrees.
func (a Agreement) Agrees() bool { return a.A == nil }

// ComparedKeys are the keys Agree compares. Volts compare as ranges, and two claims agree when the
// ranges overlap. A text key such as domain is left out until the key schema says how its values
// compare (agni 2413): the name's PMIC and a declaration's core are two vocabularies, not a
// disagreement.
var ComparedKeys = []string{PropVolts}

// Agree compares the counting claims about key among props. ok is false when key is not one of
// ComparedKeys, or when fewer than two kinds of claim state it.
func Agree(props []*ir.Property, key string) (a Agreement, ok bool) {
	if key != PropVolts {
		return Agreement{}, false
	}
	a.Key = key
	kinds := map[ir.PropertySourceKind]bool{}
	for _, p := range props {
		if p.GetKey() != key || !Counts(p) {
			continue
		}
		if _, _, num := ClaimRange(p); !num {
			continue
		}
		a.Claims = append(a.Claims, p)
		kinds[ClaimKind(p)] = true
	}
	a.Kinds = len(kinds)
	if a.Kinds < 2 {
		return Agreement{}, false
	}
	a.A, a.B = disagreeingPair(a.Claims)
	return a, true
}

// ClaimKind is a claim's kind, with an unstated kind read as a name claim, as RoleSource's contract
// says.
func ClaimKind(p *ir.Property) ir.PropertySourceKind {
	if k := p.GetSource().GetKind(); k != ir.PropertySourceKind_PROPERTY_SOURCE_KIND_UNSPECIFIED {
		return k
	}
	return ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME
}

// disagreeingPair returns two claims of different kinds whose ranges do not overlap, or nil when
// every such pair agrees. It tries the kinds in an order, declared against the datasheet, then the
// name against the datasheet, then declared against the name, so a finding leads with what the
// design meant and ends with what the circuit does (agni 2416).
func disagreeingPair(claims []*ir.Property) (*ir.Property, *ir.Property) {
	const (
		declared  = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DECLARED
		datasheet = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET
		name      = ir.PropertySourceKind_PROPERTY_SOURCE_KIND_NAME
	)
	for _, kinds := range [][2]ir.PropertySourceKind{{declared, datasheet}, {name, datasheet}, {declared, name}} {
		for _, x := range claims {
			if ClaimKind(x) != kinds[0] {
				continue
			}
			for _, y := range claims {
				if ClaimKind(y) != kinds[1] {
					continue
				}
				xl, xh, _ := ClaimRange(x)
				yl, yh, _ := ClaimRange(y)
				if xl > yh || yl > xh {
					return x, y
				}
			}
		}
	}
	return nil, nil
}
