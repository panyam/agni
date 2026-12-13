package datalog

import (
	"context"
	"testing"

	"github.com/panyam/agni/core/check"
	ir "github.com/panyam/agni/gen/go/agni/v1/ir"
)

func uartOutcomes(t *testing.T, d *ir.Design) map[string]check.Outcome {
	t.Helper()
	got := map[string]check.Outcome{}
	for _, v := range uartTxToTx.Eval(context.Background(), check.NewModel(d)) {
		got[check.EntityRef(v.Subjects[0])] = v.Outcome
	}
	return got
}

func wantOutcomes(t *testing.T, got, want map[string]check.Outcome) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got %d verdicts %v, want %d %v", len(got), got, len(want), want)
	}
	for ref, o := range want {
		if got[ref] != o {
			t.Errorf("%s: got %v, want %v (all %v)", ref, got[ref], o, got)
		}
	}
}

// An MCU and a GPS module wired TX to TX and RX to RX: all four pins fail.
func TestUartTxToTx_FailsStraightThrough(t *testing.T) {
	d := busDesign(
		[]*ir.PartType{busPart("MCU", "UART0_TXD", "UART0_RXD"), busPart("GPS", "TXD", "RXD")},
		map[string]string{"U1": "MCU", "U2": "GPS"},
		map[string][]string{"A": {"U1.1", "U2.1"}, "B": {"U1.2", "U2.2"}},
	)
	wantOutcomes(t, uartOutcomes(t, d), map[string]check.Outcome{
		"U1.1": check.Fail, "U2.1": check.Fail, "U1.2": check.Fail, "U2.2": check.Fail,
	})
}

// The same parts wired TX to RX: all four pins pass.
func TestUartTxToTx_PassesCrossed(t *testing.T) {
	d := busDesign(
		[]*ir.PartType{busPart("MCU", "UART0_TXD", "UART0_RXD"), busPart("GPS", "TXD", "RXD")},
		map[string]string{"U1": "MCU", "U2": "GPS"},
		map[string][]string{"A": {"U1.1", "U2.2"}, "B": {"U1.2", "U2.1"}},
	)
	wantOutcomes(t, uartOutcomes(t, d), map[string]check.Outcome{
		"U1.1": check.Pass, "U2.2": check.Pass, "U1.2": check.Pass, "U2.1": check.Pass,
	})
}

// Each of these nets leaves the rule with nothing to judge, so no pin gets a verdict.
func TestUartTxToTx_LeavesOut(t *testing.T) {
	cases := map[string]*ir.Design{
		"a lone pin": busDesign(
			[]*ir.PartType{busPart("MCU", "TXD")},
			map[string]string{"U1": "MCU"},
			map[string][]string{"A": {"U1.1"}},
		),
		"a net with a header on it": busDesign(
			[]*ir.PartType{busPart("MCU", "TXD"), busPart("GPS", "TXD"), busPart("HDR", "TX")},
			map[string]string{"U1": "MCU", "U2": "GPS", "J1": "HDR"},
			map[string][]string{"A": {"U1.1", "U2.1", "J1.1"}},
		),
		"a differential pair": busDesign(
			[]*ir.PartType{busPart("PHY", "TX_P"), busPart("SOC", "PCIE_TX_P")},
			map[string]string{"U1": "PHY", "U2": "SOC"},
			map[string][]string{"A": {"U1.1", "U2.1"}},
		),
		"a name with both directions": busDesign(
			[]*ir.PartType{busPart("MCU", "TX/RX"), busPart("GPS", "TX/RX")},
			map[string]string{"U1": "MCU", "U2": "GPS"},
			map[string][]string{"A": {"U1.1", "U2.1"}},
		),
	}
	for name, d := range cases {
		if got := uartOutcomes(t, d); len(got) != 0 {
			t.Errorf("%s: want no verdicts, got %v", name, got)
		}
	}
}

// Two TX pins beside an RX pin: the RX pin passes, and the TX pins are left out, since the netlist
// cannot say whether they fight or one part names its pin from the host's side.
func TestUartTxToTx_TwoTxBesideAnRxLeavesTheTxPinsOut(t *testing.T) {
	d := busDesign(
		[]*ir.PartType{busPart("MCU", "TXD"), busPart("BRIDGE", "TXD"), busPart("GPS", "RXD")},
		map[string]string{"U1": "MCU", "U2": "BRIDGE", "U3": "GPS"},
		map[string][]string{"A": {"U1.1", "U2.1", "U3.1"}},
	)
	wantOutcomes(t, uartOutcomes(t, d), map[string]check.Outcome{"U3.1": check.Pass})
}

func TestUartTxToTx_Registered(t *testing.T) {
	for _, r := range check.DefaultCatalog().Rules() {
		if r.Name == "dl/uart-tx-to-tx" {
			return
		}
	}
	t.Fatal(`rule "dl/uart-tx-to-tx" not in DefaultCatalog`)
}

// An MCU's CAN controller feeds a CAN transceiver, TX to TXD and RX to RXD, which is right for CAN.
// The transceiver's pin table puts TXD and RXD on interface CAN, so neither net is a UART line and no
// pin gets a verdict (agni 2417).
func TestUartTxToTx_LeavesOutANetADatasheetPutsOnAnotherBus(t *testing.T) {
	d := busDesign(
		[]*ir.PartType{busPart("MCU", "CAN1_TX", "CAN1_RX"), busPart("XCVR", "TXD", "RXD")},
		map[string]string{"U1": "MCU", "U2": "XCVR"},
		map[string][]string{"A": {"U1.1", "U2.1"}, "B": {"U1.2", "U2.2"}},
	)
	for _, c := range d.Components {
		if c.RefDes != "U2" {
			continue
		}
		for _, des := range []string{"1", "2"} {
			c.PinProperties = append(c.PinProperties, &ir.PinProperties{Designator: des, Properties: []*ir.Property{{Key: "interface", Value: "CAN",
				Source: &ir.PropertySource{Kind: ir.PropertySourceKind_PROPERTY_SOURCE_KIND_DATASHEET, Producer: "datasheet:SYN-CAN"}}}})
		}
	}
	wantOutcomes(t, uartOutcomes(t, d), map[string]check.Outcome{})
}
