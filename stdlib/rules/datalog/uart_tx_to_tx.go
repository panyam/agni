package datalog

import (
	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/stdlib/relations"
)

// uartLines names each IC pin by the UART direction its pin name says, and marks the nets the rule
// stays out of. A name matches when TX or RX stands alone in it, with an optional D and digit, so
// "UART0_TXD" and "TX1" are TX while "TXEN" is not. A name that carries both, such as "TX/RX", is left
// out. A name ending in a differential-pair suffix, such as "UPHY_TX4_P" or "RX1-", is a serial lane
// rather than a UART, so it is left out too. A net with a connector or test point on it is fenced,
// since a connector pin named TX often names the signal on the cable rather than a direction. So is a
// net with a pin its datasheet places on another bus, such as a CAN transceiver's TXD, which the
// controller's TX drives (agni 2417).
const uartLines = `
		uart(?r, ?p, ?n, "TX") :- pin.name(?r, ?p, ?nm), str.match(?nm, "(?i)(^|[^a-z0-9])txd?[0-9]?([^a-z0-9]|$)"), not str.match(?nm, "(?i)(^|[^a-z0-9])rxd?[0-9]?([^a-z0-9]|$)"), not str.match(?nm, "(?i)([+-]\\}?$|_[pn][0-9]*$)"), pin.net(?r, ?p, ?n);
		uart(?r, ?p, ?n, "RX") :- pin.name(?r, ?p, ?nm), str.match(?nm, "(?i)(^|[^a-z0-9])rxd?[0-9]?([^a-z0-9]|$)"), not str.match(?nm, "(?i)(^|[^a-z0-9])txd?[0-9]?([^a-z0-9]|$)"), not str.match(?nm, "(?i)([+-]\\}?$|_[pn][0-9]*$)"), pin.net(?r, ?p, ?n);
		icuart(?r, ?p, ?n, ?f) :- uart(?r, ?p, ?n, ?f), component.class(?r, "ic");
		fenced(?n) :- pin.net(?r, _, ?n), component.class(?r, "connector");
		fenced(?n) :- pin.net(?r, _, ?n), component.class(?r, "test_connector");
		fenced(?n) :- pin.net(?r, _, ?n), component.class(?r, "test_point");
		fenced(?n) :- pin.net(?r, ?p, ?n), pin.property(?r, ?p, "interface", ?i, "datasheet", _), ?i != "UART";
		hasf(?n, ?f) :- uart(_, _, ?n, ?f);`

// uartTxToTx flags a UART pin whose net joins the same direction on a second IC with nothing of the
// other direction there (agni issue 1948). A TX pin drives, so two TX pins on one net fight, and an
// RX pin listens, so two RX pins on one net hear nothing. The right wiring crosses TX to RX, which
// is why bus-lines-swapped leaves UARTs out.
//
// It is a warning, because it reads direction from pin names. Some parts name their pins from the
// host's side, so a bridge's TXD can mean "connect to the host's TXD".
var uartTxToTxQ = query.FindingQuery{
	Rule: check.Rule{
		Name:     "uart-tx-to-tx",
		Severity: "warning",
		Summary:  "A UART pin shares its net with the same direction on another IC and with no pin of the other direction.",
		Impact:   "Two TX pins on one net drive against each other, and two RX pins on one net wait for data nobody sends. The link stays silent at bring-up, and the two drivers can fight for as long as both are powered.",
		Remedy:   "Check both parts' datasheets for which side each pin names. If both name their own direction, cross the wires so TX meets RX. If one part names its pins from the host's side, the wiring is right and the finding can be waived.",
		Reads:    []string{relations.RelPinName, relations.RelPinNet, relations.RelComponentClass, relations.RelPinProperty},
		Tags: map[string]string{
			check.KeyCategory:     check.CategoryConnectivity,
			check.KeyTier:         "R",
			check.KeyDistribution: check.DistOpen,
		},
		Detail: ruleDoc("uart-tx-to-tx"),
	},
	Query: query.MustParse(uartLines + `
		bad(?ref, ?pin, ?net, ?f, ?r2) :- icuart(?ref, ?pin, ?net, ?f), icuart(?r2, _, ?net, ?f), ?r2 != ?ref, ?f = "TX", not hasf(?net, "RX"), not fenced(?net);
		bad(?ref, ?pin, ?net, ?f, ?r2) :- icuart(?ref, ?pin, ?net, ?f), icuart(?r2, _, ?net, ?f), ?r2 != ?ref, ?f = "RX", not hasf(?net, "TX"), not fenced(?net);
		bad(?ref, ?pin, ?net, ?f, ?r2) => ?ref, ?pin, ?net, ?f, ?r2`),
	// The considered set is every IC UART pin whose net carries a UART pin of another part and no
	// connector or test point. A pin alone on its net, or with its partner behind a resistor or a
	// buffer, has nothing to compare with, so it is left out rather than passed. Two TX pins beside an
	// RX pin are left out too. The pair may fight, or one part may name its pin from the host's side,
	// and the netlist cannot say which. The RX pin there still passes, since a TX pin drives it.
	Domain: &query.Domain{
		Query: query.MustParse(uartLines + `
		mixed(?n, ?f) :- icuart(?a, _, ?n, ?f), icuart(?b, _, ?n, ?f), ?a != ?b, hasf(?n, ?g), ?g != ?f;
		scope(?ref, ?pin, ?net, ?f) :- icuart(?ref, ?pin, ?net, ?f), uart(?r2, _, ?net, _), ?r2 != ?ref, not fenced(?net), not mixed(?net, ?f);
		scope(?ref, ?pin, ?net, ?f) => ?ref, ?pin, ?net, ?f`),
		Witness: "pin {pin} is a UART {f} pin, and net {net} carries the other direction or no second {f} pin",
	},
	Kind:        check.KindPin,
	SubjectVar:  "ref",
	PinVar:      "pin",
	Message:     "pin {pin} is a UART {f} pin, and net {net} joins it to {r2}'s {f} pin with no pin of the other direction, so the two parts look wired {f} to {f}",
	ContextVars: []query.ContextVar{{Var: "net", Kind: check.KindNet, Role: "net"}},
}

var uartTxToTx = query.MustRuleFromQuery(uartTxToTxQ)
