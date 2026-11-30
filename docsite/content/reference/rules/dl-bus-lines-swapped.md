---
title: "dl/bus-lines-swapped"
description: "A pin named for one line of an I2C or SPI bus sits on the net the other parts use for the other line."
---

### Remedy

Check the part's pinout in its datasheet. If the symbol is right, swap the two wires at the part. If the symbol is wrong, fix the pin names in the symbol.

### What it means

Picture an I2C bus with eight parts on it. Seven of them put their `SCL` pin on one net and their
`SDA` pin on the other. The eighth part has its `SDA` pin on the first net and its `SCL` pin on the
second. The symbol can be right and the wiring wrong, or the other way round, and either way that
part never answers.

![a part whose SDA pin sits on the net two other parts use for SCL is flagged; the same part with SCL on SCL is fine]({{.Site.PathPrefix}}/static/images/catalog/rules/bus-lines-swapped.svg)

The rule reads each pin's name. A pin named `SCL` or `SDA` is an I2C line, and a pin named `MOSI` or
`MISO` is an SPI line. `COPI`, `CIPO`, `SIMO` and `SOMI` count as the SPI names too. The token has to
stand alone in the name, so `I2C1_SCL` and `SCL/OUT2` are clock pins and `SCLK` is not. Then it
counts the parts on each net by the line their pin names. A pin fails when its net carries the other
line of its bus from at least as many parts as its own line.

    net SCL: U1.SCL  U2.SCL  U3.SDA   -> U3.SDA fails (2 parts say SCL, 1 says SDA)
    net SDA: U1.SDA  U2.SDA  U3.SCL   -> U3.SCL fails
    net SCL: U1.SCL  U2.SDA           -> both fail (one part each, the netlist cannot pick)

### Why engineers want it

Jetson AGX Thor's open baseboard has this mistake. U54 is an AT24CS01 EEPROM on the system I2C bus.
Its SDA pin, pin 5, sits on `/I2C_{SYS}.SCL`, and its SCL pin, pin 6, sits on `/I2C_{SYS}.SDA`.
Microchip's SOIC-8 pinout puts SDA on pin 5, so the symbol is right and the wiring is swapped. ERC
cannot see it, because both pins are bidirectional and both nets are driven.

### How it is written

It is a datalog rule (`query.RuleFromQuery`). The `line` clauses read the bus line out of the pin
name with `str.match`. A name that carries both lines of one bus, such as `SCL/SDA`, is left out.

    parts(?n, ?b, ?f, ?c) :- line(_, _, ?n, ?b, ?f), ?c = count(?r) : { line(?r, _, ?n, ?b, ?f) };
    bad(?ref, ?pin, ?net, ?f, ?g, ?k, ?c) :- line(?ref, ?pin, ?net, ?b, ?f), parts(?net, ?b, ?g, ?k), ?g != ?f, parts(?net, ?b, ?f, ?c), ?k >= ?c;

### Where it says nothing

- A pin alone on its bus net has nothing to compare with. The rule leaves it out of its considered
  set rather than passing it.
- A part whose pins are named by number, such as an EDIF netlist, has no `pin.name`, so nothing
  qualifies.
- A UART is left out. Its TX and RX lines cross by design, so a TX pin beside an RX pin is correct.
  `uart-tx-to-tx` checks UARTs the other way round.
- A connector pin named for the net, such as `I2C_SYS`, names no line and is not counted.
