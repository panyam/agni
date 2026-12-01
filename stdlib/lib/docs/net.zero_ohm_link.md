## net.zero_ohm_link

### What it is

`net.zero_ohm_link(component)` yields one row per fitted resistor whose value is zero ohms.

### For hardware engineers

A 0 Ohm resistor is a jumper. The netlist gives each side its own net, while the circuit has one node, so a question about a line has to follow it across.

### For software engineers

A `resistor` that is not a `thermistor`, not `component.dnp`, and whose `component.value` reads 0 in `Ω` through `num.unit` and `num.value`.

### Datalog

The zero-ohm links on a board:

```
net.zero_ohm_link(?r) => ?r
```
