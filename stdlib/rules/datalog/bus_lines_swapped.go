package datalog

import (
	"github.com/panyam/agni/core/check"
	"github.com/panyam/agni/core/query"
	"github.com/panyam/agni/stdlib/relations"
)

// busLines names each pin by the bus line its pin name says it drives. A name matches a line when
// the line's token stands alone in it, so "I2C1_SCL" and "SCL/OUT2" are SCL while "SCLK" is not. A
// name that carries both lines of one bus, such as "SCL/SDA", says nothing about which one is wired,
// so it is left out. The finding query and its considered set both start from these clauses.
const busLines = `
		line(?r, ?p, ?n, "i2c", "SCL")  :- pin.name(?r, ?p, ?nm), str.match(?nm, "(?i)(^|[^a-z0-9])scl[0-9]?([^a-z0-9]|$)"), not str.match(?nm, "(?i)(^|[^a-z0-9])sda[0-9]?([^a-z0-9]|$)"), pin.net(?r, ?p, ?n);
		line(?r, ?p, ?n, "i2c", "SDA")  :- pin.name(?r, ?p, ?nm), str.match(?nm, "(?i)(^|[^a-z0-9])sda[0-9]?([^a-z0-9]|$)"), not str.match(?nm, "(?i)(^|[^a-z0-9])scl[0-9]?([^a-z0-9]|$)"), pin.net(?r, ?p, ?n);
		line(?r, ?p, ?n, "spi", "MOSI") :- pin.name(?r, ?p, ?nm), str.match(?nm, "(?i)(^|[^a-z0-9])(mosi|copi|simo)[0-9]?([^a-z0-9]|$)"), not str.match(?nm, "(?i)(^|[^a-z0-9])(miso|cipo|somi)[0-9]?([^a-z0-9]|$)"), pin.net(?r, ?p, ?n);
		line(?r, ?p, ?n, "spi", "MISO") :- pin.name(?r, ?p, ?nm), str.match(?nm, "(?i)(^|[^a-z0-9])(miso|cipo|somi)[0-9]?([^a-z0-9]|$)"), not str.match(?nm, "(?i)(^|[^a-z0-9])(mosi|copi|simo)[0-9]?([^a-z0-9]|$)"), pin.net(?r, ?p, ?n);`

// busLinesSwapped flags a pin whose name says one line of a bus while its net mostly carries the
// other line (agni issue 1935). On Jetson, U54's SDA pin sits on the SCL net beside seven parts
// whose SCL pin is there. The rule counts parts, not pins, on each side of a net and fails a pin when
// the other line has at least as many parts as its own. A net with one part on each side fails both
// pins, since the netlist cannot say which part is wired wrong.
//
// It is a warning rather than an error, because it infers the mistake from pin names, as
// power-pin-mistyped does.
//
// A UART is left out. Its TX and RX cross by design, so a TX pin beside an RX pin is the correct
// wiring and the comparison would run the other way. uartTxToTx runs it that way (agni issue 1948).
var busLinesSwappedQ = query.FindingQuery{
	Rule: check.Rule{
		Name:     "bus-lines-swapped",
		Severity: "warning",
		Summary:  "A pin named for one line of an I2C or SPI bus sits on the net the other parts use for the other line.",
		Impact:   "A part with its clock and data lines swapped never answers on the bus. I2C sees a missing device, and SPI reads all ones or all zeros. The symbol and the wiring both look plausible on their own, so the mistake survives review until bring-up.",
		Remedy:   "Check the part's pinout in its datasheet. If the symbol is right, swap the two wires at the part. If the symbol is wrong, fix the pin names in the symbol.",
		Reads:    []string{relations.RelPinName, relations.RelPinNet},
		Tags: map[string]string{
			check.KeyCategory:     check.CategoryConnectivity,
			check.KeyTier:         "R",
			check.KeyDistribution: check.DistOpen,
		},
		Detail: ruleDoc("bus-lines-swapped"),
	},
	Query: query.MustParse(busLines + `
		parts(?n, ?b, ?f, ?c) :- line(_, _, ?n, ?b, ?f), ?c = count(?r) : { line(?r, _, ?n, ?b, ?f) };
		bad(?ref, ?pin, ?net, ?f, ?g, ?k, ?c) :- line(?ref, ?pin, ?net, ?b, ?f), parts(?net, ?b, ?g, ?k), ?g != ?f, parts(?net, ?b, ?f, ?c), ?k >= ?c;
		bad(?ref, ?pin, ?net, ?f, ?g, ?k, ?c) => ?ref, ?pin, ?net, ?f, ?g, ?k, ?c`),
	// The considered set is every bus-line pin whose net carries another pin of the same bus. A pin
	// alone on its bus net has nothing to be compared with, so it is left out rather than passed.
	Domain: &query.Domain{
		Query: query.MustParse(busLines + `
		scope(?ref, ?pin, ?net, ?f) :- line(?ref, ?pin, ?net, ?b, ?f), line(?r2, _, ?net, ?b, _), ?r2 != ?ref;
		scope(?ref, ?pin, ?net, ?f) :- line(?ref, ?pin, ?net, ?b, ?f), line(?ref, ?p2, ?net, ?b, _), ?p2 != ?pin;
		scope(?ref, ?pin, ?net, ?f) => ?ref, ?pin, ?net, ?f`),
		Witness: "pin {pin} names the {f} line, and more parts on net {net} put their {f} pin there than the bus's other line",
	},
	Kind:        check.KindPin,
	SubjectVar:  "ref",
	PinVar:      "pin",
	Message:     "pin {pin} names the {f} line, but net {net} carries the {g} pin of {k} part(s) against the {f} pin of {c}, so this part looks wired with its bus lines swapped",
	ContextVars: []query.ContextVar{{Var: "net", Kind: check.KindNet, Role: "net"}},
}

var busLinesSwapped = query.MustRuleFromQuery(busLinesSwappedQ)
