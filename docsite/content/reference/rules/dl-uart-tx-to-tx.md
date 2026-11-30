---
title: "dl/uart-tx-to-tx"
description: "A UART pin shares its net with the same direction on another IC and with no pin of the other direction."
---

### Remedy

Check both parts' datasheets for which side each pin names. If both name their own direction, cross the wires so TX meets RX. If one part names its pins from the host's side, the wiring is right and the finding can be waived.

### What it means

Picture a microcontroller and a GPS module sharing a UART. The MCU's `UART0_TXD` pin and the GPS
module's `TXD` pin sit on one net, and nothing named RX is on it. Both parts drive that net, and
neither listens. The link never carries a byte.

![an MCU's TXD and a GPS module's TXD on one net are flagged; the MCU's TXD on the GPS module's RXD is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/uart-tx-to-tx.svg)

The rule reads each IC pin's name. A pin is a TX pin when `TX` stands alone in its name, with an
optional `D` and digit, so `UART0_TXD`, `TX` and `TX1` count and `TXEN` does not. RX works the same
way. Then it looks at each net. A TX pin fails when its net carries a TX pin of a second IC and no RX
pin. An RX pin fails when its net carries an RX pin of a second IC and no TX pin.

    net A: U1.UART0_TXD  U2.TXD              -> both fail (TX to TX)
    net B: U1.UART0_RXD  U2.RXD              -> both fail (RX to RX)
    net C: U1.UART0_TXD  U2.RXD              -> both pass

### Why engineers want it

TX to TX is a common bring-up mistake on a UART. On I2C or SPI a part puts its clock
pin on the clock net, so `bus-lines-swapped` compares names that should match. A UART crosses by
design, so the comparison runs the other way, and a symbol whose pins look right on their own still
gets wired straight through.

### How it is written

It is a datalog rule (`query.RuleFromQuery`). The `uart` clauses read the direction out of the pin
name with `str.match`, and `icuart` keeps the pins on parts of class `ic`.

    bad(?ref, ?pin, ?net, ?f, ?r2) :- icuart(?ref, ?pin, ?net, ?f), icuart(?r2, _, ?net, ?f), ?r2 != ?ref, ?f = "TX", not hasf(?net, "RX"), not fenced(?net);

### Where it says nothing

- A UART pin alone on its net has nothing to compare with. The rule leaves it out of its considered
  set rather than passing it. A pin whose partner sits behind a series resistor or a level shifter
  is alone on its own net, so it is left out too.
- A net with a connector, test connector or test point on it is left out. A connector pin named `TX`
  often names the signal on the cable, not the direction at the pin.
- Two TX pins beside an RX pin are left out. The pair may fight, or one part may name its pin from
  the host's side, and the netlist cannot say which. The RX pin there passes, since a TX pin drives
  it. The same holds for two RX pins beside a TX pin.
- A name that carries both directions, such as `TX/RX`, is left out.
- A name ending in a differential-pair suffix, such as `UPHY_TX4_P` or `RX1-`, is a serial lane and
  is left out.
- A part whose pins are named by number, such as an EDIF netlist, has no `pin.name`, so nothing
  qualifies.
- RS-232 and RS-485 transceivers name their pins `T1IN`, `R1OUT`, `DI` and `RO`, so they never count
  as TX or RX.
- Some parts name their pins from the host's side. A USB-UART bridge's `TXD` can mean "connect to
  the host's TXD", and the rule then fails a correct net. Waive the finding when the datasheet says
  so.
