package check

import (
	"context"
	"fmt"
	"slices"

	"github.com/panyam/agni/core/ident"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

// A circuit shape is a pattern a rule recognises and cannot settle from the netlist, so the rule
// steps down with the shape's reason (build/circuit-shapes.md). These are defined in Datalog,
// in stdlib/lib/net.dl, and read here through DerivedRows (agni issue 1956). A project can call
// the same members from its own queries.

// Library members the shapes read.
const (
	MemberConnectorsUnfitted = "net.connectors_unfitted"
	MemberUnfittedStrapPair  = "net.unfitted_strap_pair"
	MemberNothingToProtect   = "net.nothing_to_protect"
	// MemberPullUpInternalConnector and MemberPullUpLonePart are PullUpOffBoard's two shapes.
	MemberPullUpInternalConnector = "net.pullup_internal_connector"
	MemberPullUpLonePart          = "net.pullup_lone_part"
)

// NothingToProtect reports whether a discharge into n can reach no part that it could damage (agni
// issue 1913). It reads net.nothing_to_protect, which walks up to two crossings out across fitted
// two-terminal passives, capacitors included, since a series AC-coupling capacitor passes a fast
// edge. The walk stops at a rail or a bus-like net. Every fitted part it meets must be a passive, a
// TVS or Zener clamp, or the one connector the walk allows. A USB-C shell tied to ground through a
// capacitor and a resistor is one case, and a connector pin strapped to a rail by one resistor is
// another. An IC, an LED, a part with no class and a second connector all count as damageable. It
// returns ErrNoDerivedReader's error when no query engine is installed.
func NothingToProtect(ctx context.Context, m Model, n *ir.Net) (bool, error) {
	if n == nil {
		return false, nil
	}
	by, err := derivedByFirst(ctx, m, MemberNothingToProtect)
	if err != nil {
		return false, fmt.Errorf("reading %s: %w", MemberNothingToProtect, err)
	}
	return len(by[n.GetName()]) > 0, nil
}

// UnfittedConnectors returns the exposed connectors on n, sorted, when every one of them is marked
// do-not-populate, and nil when any is fitted or the net has none (agni issue 1912). A board can
// carry a socket footprint it never fits, as Glasgow's J6 to J9 are, while the IC behind the socket
// is fitted. The assembled board has no way in through an unfitted socket, so an ESD rule leaves
// the net unjudged. It reads net.connectors_unfitted, and returns ErrNoDerivedReader's error when
// no query engine is installed.
func UnfittedConnectors(ctx context.Context, m Model, n *ir.Net) ([]string, error) {
	by, err := derivedByFirst(ctx, m, MemberConnectorsUnfitted)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", MemberConnectorsUnfitted, err)
	}
	var refs []string
	for _, r := range by[n.GetName()] {
		if len(r) > 1 && !slices.Contains(refs, r[1]) {
			refs = append(refs, r[1])
		}
	}
	slices.SortFunc(refs, ident.CompareNatural)
	return refs, nil
}

// UnfittedStrapPair returns why an input left floating by its unfitted resistors cannot be judged
// from the netlist, or "" when it can (agni issue 1916). The case is a strap with both positions
// drawn. One unfitted resistor runs from the net to a supply rail, and a second runs to ground. The
// designer drew both and fitted neither, so floating is one of the strap's positions. A four-level
// input such as a TUSB1046 EQ pin reads a floating pin as its own level, and only the part's
// datasheet says whether that level is valid. An input with one unfitted pull and nothing on the
// other side is not this case, and still floats (agni issue 1082). It reads net.unfitted_strap_pair
// and names the first pair in natural ref-des order.
func UnfittedStrapPair(ctx context.Context, m Model, n *ir.Net) (string, error) {
	by, err := derivedByFirst(ctx, m, MemberUnfittedStrapPair)
	if err != nil {
		return "", fmt.Errorf("reading %s: %w", MemberUnfittedStrapPair, err)
	}
	rows := slices.Clone(by[n.GetName()])
	if len(rows) == 0 {
		return "", nil
	}
	slices.SortFunc(rows, func(a, b []string) int {
		if c := ident.CompareNatural(a[1], b[1]); c != 0 {
			return c
		}
		return ident.CompareNatural(a[2], b[2])
	})
	up, down := rows[0][1], rows[0][2]
	return fmt.Sprintf("unfitted %s pulls the net up and unfitted %s pulls it down, so floating is a strap position the designer chose, and only the part's datasheet says whether the input accepts it", up, down), nil
}
