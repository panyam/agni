# CAN transceiver project

One synthetic board, a microcontroller talking to two CAN buses through U1, a dual CAN transceiver
(agni issue 2417). Every name and part number here is invented.

`params/syn-can-dual.textproto` is U1's pin table, seeded by hand from a synthetic datasheet. Each
pin states its function, and the bus pins state an interface, a signal and a channel. TXD1, RXD1,
CANH1 and CANL1 are channel 1, and TXD2 to CANL2 channel 2, so each channel's logic pins pair with
its cable pins. With the params loaded, every placed pin carries those as datasheet claims, producer
`datasheet:SYN-CAN-DUAL`, each citing the table's page.

`project.yaml` overrides one pin. The board drives STB from U2's GPIO3 rather than from a CAN
controller, so a pin assignment sets STB's interface to GPIO for this project:

```yaml
- name: stb-gpio
  applies_to: pin
  pin: {part: SYN-CAN-DUAL, pin: STB}
  sets: {interface: GPIO}
```

The override is a declared claim against the datasheet's, and `pin-claims-agree` reports it at info
severity, naming both.

Try it from the repo root after `make agni`.

```
bin/agni check examples/can-transceiver-project/boards/rev-1
bin/agni query examples/can-transceiver-project/boards/rev-1 'pin.property("U1", ?p, "channel", ?ch, "datasheet", _), pin.property("U1", ?p, "signal", ?s, "datasheet", _) => ?ch, ?s, ?p'
```

The query reads the board folder, so the project's `params/` load. Without them, U1's pins carry no
datasheet claims.

The board's other findings are real for a board this small: no decoupling on +5V, no ESD protection
on the cable nets, and nothing driving +5V but a connector.
